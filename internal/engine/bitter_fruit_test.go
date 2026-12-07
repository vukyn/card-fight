package engine

import (
	"slices"
	"testing"
)

// EFX-090: while a continuous spell with opp_heal_to_damage stands in a player's zone, every heal
// of the other player becomes damage of what the heal would really gain, dealt by that spell.

// bitterFruit is Bitter Fruit's data: 5 turns, the opponent's heals turned into damage.
func bitterFruit() Card {
	return Card{
		ID: "bitter_fruit", Name: "Bitter Fruit", Type: CardTypeSpell, Spell: SpellContinuous,
		Text:       "Tồn tại 5 lượt.",
		Continuous: ContinuousStats{Turns: 5, OppHealToDamage: true},
	}
}

// putFruit stands a resolved Bitter Fruit in p's zone z.
func putFruit(g *Game, p PlayerID, z int) {
	g.spells[p][z] = &SpellSlot{Card: bitterFruit(), EquipTo: -1, TurnsLeft: 5}
}

func healSource() Card { return Card{ID: "forest_rain", Name: "Forest Rain"} }

// checkConverted asserts that one heal of p became damage `amount` from Bitter Fruit: one damage
// event naming p and the spell, no heal event.
func checkConverted(t *testing.T, evs []Event, p PlayerID, amount int) {
	t.Helper()
	if heals := eventsOf(evs, EvHeal); len(heals) != 0 {
		t.Fatalf("heal events %+v, want none", heals)
	}
	dmg := eventsOf(evs, EvDamage)
	if len(dmg) != 1 || dmg[0].Player != p || dmg[0].Amount != amount || dmg[0].Card == nil || dmg[0].Card.ID != "bitter_fruit" {
		t.Fatalf("damage events %+v, want one of %d to seat %d from bitter_fruit", dmg, amount, p)
	}
}

func TestBitterFruitTurnsHealIntoDamage(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	g.hp[1] = g.rules.StartHP - 2
	start := len(g.log)
	api := effectAPI{g: g, hook: hookCast, owner: 1, slot: -1, trigger: TriggerCast, card: healSource()}
	// A heal of 4 with 2 missing would gain 2: seat 1 takes 2 instead, and the heal gains nothing.
	if got := api.Heal(4); got != 0 || g.hp[1] != g.rules.StartHP-4 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("Heal returned %d, hp %v; want 0 and seat 1 down 2 more", got, g.hp)
	}
	checkConverted(t, g.log[start:], 1, 2)
}

func TestBitterFruitFullHPDoesNothing(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	start := len(g.log)
	if got := healAPI(g, 1).Heal(4); got != 0 || g.hp[1] != g.rules.StartHP {
		t.Fatalf("Heal returned %d, hp %d; want nothing at full HP", got, g.hp[1])
	}
	if evs := g.log[start:]; len(eventsOf(evs, EvDamage)) != 0 || len(eventsOf(evs, EvHeal)) != 0 {
		t.Fatalf("events at full HP: %+v", evs)
	}
}

func TestBitterFruitOwnHealsUnchanged(t *testing.T) {
	g := setup(t)
	putFruit(g, 1, 0)
	g.hp[1] = 20
	start := len(g.log)
	if got := healAPI(g, 1).Heal(4); got != 4 || g.hp[1] != 24 {
		t.Fatalf("own heal under own Bitter Fruit: %d, hp %d", got, g.hp[1])
	}
	if len(eventsOf(g.log[start:], EvDamage)) != 0 || len(eventsOf(g.log[start:], EvHeal)) != 1 {
		t.Fatalf("events %+v, want one heal and no damage", g.log[start:])
	}
}

func TestBitterFruitIncludesHealBonus(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	g.envs[1] = healForest() // the healed seat's Ancient Forest adds 1 to what the heal would gain
	g.hp[1] = 20
	start := len(g.log)
	if got := healAPI(g, 1).Heal(2); got != 0 || g.hp[1] != 17 {
		t.Fatalf("Heal returned %d, hp %d; want 0 and 3 lost", got, g.hp[1])
	}
	checkConverted(t, g.log[start:], 1, 3)
}

func TestBitterFruitDamageWardStopsIt(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	g.setWard(1, WardDamage)
	g.hp[1] = 20
	start := len(g.log)
	if got := healAPI(g, 1).Heal(4); got != 0 || g.hp[1] != 20 {
		t.Fatalf("warded: Heal returned %d, hp %d; want 0 and no change", got, g.hp[1])
	}
	evs := g.log[start:]
	wards := eventsOf(evs, EvWard)
	if len(wards) != 1 || wards[0].Player != 1 || wards[0].Amount != 4 || wards[0].Detail != wardDetailDamage ||
		len(eventsOf(evs, EvDamage)) != 0 || len(eventsOf(evs, EvHeal)) != 0 {
		t.Fatalf("events %+v, want one damage ward of 4 and nothing else", evs)
	}
}

func TestBitterFruitLethalEndsTheGame(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	g.hp[1] = 3
	if got := healAPI(g, 1).Heal(4); got != 0 || g.hp[1] != 0 || !g.over || g.winner != 0 {
		t.Fatalf("Heal %d, hp %d, over %v winner %d; want seat 0 to win", got, g.hp[1], g.over, g.winner)
	}
}

func TestBitterFruitNoHealTrigger(t *testing.T) {
	f := &healTriggerFake{}
	g := healTriggerGame(t, f, healOnUnit("A", false))
	putFruit(g, agent, 0)
	start := len(g.log)
	if got := healAPI(g, human).Heal(3); got != 0 || g.hp[human] != 7 {
		t.Fatalf("Heal %d, hp %d; want the heal turned into 3 damage", got, g.hp[human])
	}
	g.resolveQueued()
	if len(f.calls) != 0 || len(typesOf(g.log[start:], EvEffect)) != 0 {
		t.Fatalf("on_heal fired for a converted heal: %v", f.calls)
	}
}

func TestBitterFruitTwoCopiesConvertOnce(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	putFruit(g, 0, 1)
	g.hp[1] = 20
	start := len(g.log)
	healAPI(g, 1).Heal(4)
	if g.hp[1] != 16 {
		t.Fatalf("hp %d, want 16 (one conversion)", g.hp[1])
	}
	checkConverted(t, g.log[start:], 1, 4)
}

func TestBitterFruitPendingGrantsNothing(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	g.spells[0][0].Pending = true
	g.hp[1] = 20
	if got := healAPI(g, 1).Heal(4); got != 4 || g.hp[1] != 24 {
		t.Fatalf("pending Bitter Fruit converted: %d, hp %d", got, g.hp[1])
	}
}

func TestBitterFruitDestroyedLiftsAtOnce(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	g.destroySpellZone(0, 0)
	g.hp[1] = 20
	if got := healAPI(g, 1).Heal(4); got != 4 || g.hp[1] != 24 {
		t.Fatalf("after the destroy: Heal %d, hp %d; want a normal heal", got, g.hp[1])
	}
}

func TestBitterFruitExpiresThroughTheCast(t *testing.T) {
	g := setup(t)
	g.hands[0] = append(g.hands[0], bitterFruit())
	evs := mustApply(t, g, 0, "cast:"+itoa(len(g.hands[0])-1))
	casts := eventsOf(evs, EvCast)
	if len(casts) != 1 {
		t.Fatalf("cast events %+v", casts)
	}
	z := atoiZone(t, casts[0].Zone)
	if s := g.spells[0][z]; s == nil || s.Pending || s.TurnsLeft != 5 {
		t.Fatalf("zone %+v after the cast", s)
	}
	g.hp[1] = 20
	if got := healAPI(g, 1).Heal(2); got != 0 || g.hp[1] != 18 {
		t.Fatalf("cast Bitter Fruit: Heal %d, hp %d; want 2 lost", got, g.hp[1])
	}
	// Its last End phase sends it to the graveyard; heals are normal again.
	g.spells[0][z].TurnsLeft = 1
	evs = mustApply(t, g, 0, "end_turn")
	if d := eventsOf(evs, EvDestroy); len(d) != 1 || d[0].Detail != "expired" || g.spells[0][z] != nil {
		t.Fatalf("destroy events %+v, zone %+v", d, g.spells[0][z])
	}
	if !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "bitter_fruit" }) {
		t.Fatal("not in the graveyard")
	}
	if got := healAPI(g, 1).Heal(2); got != 2 || g.hp[1] != 20 {
		t.Fatalf("expired: Heal %d, hp %d; want a normal heal", got, g.hp[1])
	}
}

// Every effect heal converts: the healed seat's own Heal from any hook, and HealOpponent cast by
// the spell's owner (Borrowed Luck).
func TestBitterFruitEveryHealSourceConverts(t *testing.T) {
	for _, c := range []struct {
		name string
		heal func(g *Game) int
	}{
		{"spell cast", func(g *Game) int {
			return effectAPI{g: g, hook: hookCast, owner: 1, slot: -1, trigger: TriggerCast, card: healSource()}.Heal(2)
		}},
		{"monster summoned", func(g *Game) int {
			return effectAPI{g: g, hook: hookSummoned, owner: 1, slot: 0, trigger: TriggerSummoned, card: Card{ID: "cleric"}}.Heal(2)
		}},
		{"turn end", func(g *Game) int {
			return effectAPI{g: g, hook: hookTurnEnd, owner: 1, slot: 0, trigger: "turn_end", card: Card{ID: "cleric"}}.Heal(2)
		}},
		{"destroyed", func(g *Game) int { return healAPI(g, 1).Heal(2) }},
		{"opponent heal from the spell's owner", func(g *Game) int {
			return effectAPI{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast, card: Card{ID: "borrowed_luck"}}.HealOpponent(2)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setup(t)
			putFruit(g, 0, 0)
			g.hp[1] = 20
			start := len(g.log)
			if got := c.heal(g); got != 0 || g.hp[1] != 18 || g.hp[0] != g.rules.StartHP {
				t.Fatalf("returned %d, hp %v; want seat 1 down 2", got, g.hp)
			}
			checkConverted(t, g.log[start:], 1, 2)
		})
	}
}
