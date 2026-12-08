package engine

import (
	"slices"
	"testing"
)

// EFX-089: while a continuous spell with opp_effect_damage_bonus stands in a player's zone, every
// effect damage the other player takes is followed by that much more, dealt by the spell as an
// event of its own. Battle damage, HP costs and a warded hit get nothing; the extra never loops.

// nightmareRoom is Nightmare Room's data: 5 turns, 1 more on each effect damage to the opponent.
func nightmareRoom() Card {
	return Card{
		ID: "nightmare_room", Name: "Nightmare Room", Type: CardTypeSpell, Spell: SpellContinuous,
		Text:       "Tồn tại 5 lượt.",
		Continuous: ContinuousStats{Turns: 5, OppEffectDamageBonus: 1},
	}
}

// putRoom stands a resolved Nightmare Room in p's zone z.
func putRoom(g *Game, p PlayerID, z int) {
	g.spells[p][z] = &SpellSlot{Card: nightmareRoom(), EquipTo: -1, TurnsLeft: 5}
}

func burnSource() Card { return Card{ID: "fireball", Name: "Fireball"} }

// burnAPI is an instant spell's on_cast of seat p, the hook Fireball deals damage from.
func burnAPI(g *Game, p PlayerID) effectAPI {
	return effectAPI{g: g, hook: hookCast, owner: p, slot: -1, trigger: TriggerCast, card: burnSource()}
}

// roomDamage lists the damage events as "player:amount:card" for compact comparison.
func roomDamage(evs []Event) []string {
	var out []string
	for _, e := range eventsOf(evs, EvDamage) {
		id := ""
		if e.Card != nil {
			id = e.Card.ID
		}
		out = append(out, itoaSigned(int(e.Player))+":"+itoaSigned(e.Amount)+":"+id)
	}
	return out
}

func TestNightmareRoomAddsOneToEffectDamage(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	start := len(g.log)
	// Fireball's 3 lands, then the Room's 1 as its own event; ctx.damage reports the total (v68).
	if got := burnAPI(g, 0).Damage(3); got != 4 || g.hp[1] != g.rules.StartHP-4 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("Damage returned %d, hp %v; want 4 and seat 1 down 4", got, g.hp)
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:3:fireball", "1:1:nightmare_room"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want %v", got, want)
	}
}

func TestNightmareRoomCopiesStack(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	putRoom(g, 0, 2)
	start := len(g.log)
	burnAPI(g, 0).Damage(2)
	if g.hp[1] != g.rules.StartHP-4 {
		t.Fatalf("hp %d, want 2 + 1 + 1 lost", g.hp[1])
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:2:fireball", "1:1:nightmare_room", "1:1:nightmare_room"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want %v", got, want)
	}
}

func TestNightmareRoomIgnoresBattleDamage(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(5, 1, StanceAttack, 1), unit(4, 1, StanceAttack, 1))
	g.setField(1, unit(2, 1, StanceAttack, 1))
	start := len(g.log)
	// Battle excess: 5 against 2 deals 3; then a direct attack deals 4. Neither gets the extra.
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 0, "attack:1:direct")
	if g.hp[1] != g.rules.StartHP-7 {
		t.Fatalf("hp %d, want 3 + 4 lost", g.hp[1])
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:3:", "1:4:"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want %v", got, want)
	}
}

// An HP cost never goes through the damage path: the opponent paying HP under the Room loses
// only the cost.
func TestNightmareRoomIgnoresHPCosts(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	start := len(g.log)
	if err := burnAPI(g, 1).PayHP(4); err != nil {
		t.Fatal(err)
	}
	if g.hp[1] != g.rules.StartHP-4 || len(eventsOf(g.log[start:], EvDamage)) != 0 {
		t.Fatalf("hp %d, events %+v; want only the 4 HP cost", g.hp[1], g.log[start:])
	}
}

func TestNightmareRoomWardStopsBaseAndBonus(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	g.setWard(1, WardDamage)
	start := len(g.log)
	if got := burnAPI(g, 0).Damage(3); got != 0 || g.hp[1] != g.rules.StartHP {
		t.Fatalf("warded: Damage %d, hp %d; want nothing taken", got, g.hp[1])
	}
	evs := g.log[start:]
	if wards := eventsOf(evs, EvWard); len(wards) != 1 || wards[0].Amount != 3 || len(eventsOf(evs, EvDamage)) != 0 {
		t.Fatalf("events %+v, want one ward of 3 and no damage", evs)
	}
}

func TestNightmareRoomNothingAfterLethalBase(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	g.hp[1] = 3
	start := len(g.log)
	burnAPI(g, 0).Damage(3)
	if !g.over || g.winner != 0 || g.hp[1] != 0 {
		t.Fatalf("over %v winner %d hp %d; want seat 0 to win", g.over, g.winner, g.hp[1])
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:3:fireball"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want only the base", got)
	}
}

// The extra can be the lethal hit: 1 HP left after the base.
func TestNightmareRoomBonusCanWin(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	g.hp[1] = 3
	burnAPI(g, 0).Damage(2)
	if !g.over || g.winner != 0 || g.hp[1] != 0 {
		t.Fatalf("over %v winner %d hp %d; want the extra to win", g.over, g.winner, g.hp[1])
	}
}

// Rooms on both sides: each side's extra is not effect damage that raises the other side's Room.
func TestNightmareRoomBonusDoesNotLoop(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	putRoom(g, 1, 0)
	start := len(g.log)
	burnAPI(g, 0).Damage(2)
	if g.hp[1] != g.rules.StartHP-3 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("hp %v, want seat 1 down 3 and seat 0 untouched", g.hp)
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:2:fireball", "1:1:nightmare_room"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want %v", got, want)
	}
}

func TestNightmareRoomPendingGrantsNothing(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	g.spells[0][0].Pending = true
	burnAPI(g, 0).Damage(2)
	if g.hp[1] != g.rules.StartHP-2 {
		t.Fatalf("pending Room added: hp %d", g.hp[1])
	}
}

func TestNightmareRoomDestroyedLiftsAtOnce(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	g.destroySpellZone(0, 0)
	burnAPI(g, 0).Damage(2)
	if g.hp[1] != g.rules.StartHP-2 {
		t.Fatalf("after the destroy: hp %d, want only the base", g.hp[1])
	}
}

func TestNightmareRoomExpiresThroughTheCast(t *testing.T) {
	g := setup(t)
	g.hands[0] = append(g.hands[0], nightmareRoom())
	evs := mustApply(t, g, 0, "cast:"+itoa(len(g.hands[0])-1))
	casts := eventsOf(evs, EvCast)
	if len(casts) != 1 {
		t.Fatalf("cast events %+v", casts)
	}
	z := atoiZone(t, casts[0].Zone)
	burnAPI(g, 0).Damage(2)
	if g.hp[1] != g.rules.StartHP-3 {
		t.Fatalf("cast Room: hp %d, want 3 lost", g.hp[1])
	}
	g.spells[0][z].TurnsLeft = 1
	evs = mustApply(t, g, 0, "end_turn")
	if d := eventsOf(evs, EvDestroy); len(d) != 1 || d[0].Detail != "expired" || g.spells[0][z] != nil {
		t.Fatalf("destroy events %+v, zone %+v", d, g.spells[0][z])
	}
	before := g.hp[1]
	burnAPI(g, 0).Damage(2)
	if g.hp[1] != before-2 {
		t.Fatalf("expired: hp %d, want only the base", g.hp[1])
	}
}

// The Room hits the owner's opponent only: its owner's own effect damage to themselves is not raised.
func TestNightmareRoomOwnDamageUnchanged(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	ctrl := PlayerID(0)
	api := effectAPI{g: g, hook: hookTurnStart, owner: 0, slot: 0, trigger: TriggerControllerTurnStart, controller: &ctrl, card: Card{ID: "molten_giant"}}
	if got := api.LoseHP(2); got != 2 || g.hp[0] != g.rules.StartHP-2 {
		t.Fatalf("LoseHP %d, hp %d; want only 2 lost", got, g.hp[0])
	}
	// The Room's owner taking the opponent's effect damage is not raised either.
	burnAPI(g, 1).Damage(2)
	if g.hp[0] != g.rules.StartHP-4 {
		t.Fatalf("hp %d, want 2 more lost, no extra", g.hp[0])
	}
}

// The opponent's own effect damage to themselves counts.
func TestNightmareRoomOpponentSelfDamage(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	ctrl := PlayerID(1)
	api := effectAPI{g: g, hook: hookTurnStart, owner: 1, slot: 0, trigger: TriggerControllerTurnStart, controller: &ctrl, card: Card{ID: "molten_giant"}}
	start := len(g.log)
	if got := api.LoseHP(2); got != 3 || g.hp[1] != g.rules.StartHP-3 {
		t.Fatalf("LoseHP %d, hp %d; want 3 reported and lost", got, g.hp[1])
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:2:molten_giant", "1:1:nightmare_room"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want %v", got, want)
	}
}

// Bitter Fruit's converted heal is effect damage, so the Room adds to it.
func TestNightmareRoomRaisesBitterFruit(t *testing.T) {
	g := setup(t)
	putFruit(g, 0, 0)
	putRoom(g, 0, 1)
	g.hp[1] = 20
	start := len(g.log)
	if got := healAPI(g, 1).Heal(4); got != 0 || g.hp[1] != 15 {
		t.Fatalf("Heal %d, hp %d; want 4 converted plus 1", got, g.hp[1])
	}
	if got, want := roomDamage(g.log[start:]), []string{"1:4:bitter_fruit", "1:1:nightmare_room"}; !slices.Equal(got, want) {
		t.Fatalf("damage events %v, want %v", got, want)
	}
}

// Lua API v68: ctx.damage returns the total HP the opponent lost, every Room's extra included;
// 0 when a ward stopped the base.
func TestNightmareRoomDamageReturnsTotal(t *testing.T) {
	for _, c := range []struct {
		name  string
		rooms int
		ward  bool
		want  int
	}{
		{"one room", 1, false, 3},
		{"two rooms", 2, false, 4},
		{"warded", 1, true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := setup(t)
			for z := range c.rooms {
				putRoom(g, 0, z)
			}
			if c.ward {
				g.setWard(1, WardDamage)
			}
			if got := burnAPI(g, 0).Damage(2); got != c.want || g.hp[1] != g.rules.StartHP-c.want {
				t.Fatalf("Damage(2) = %d, hp %d; want %d lost and returned", got, g.hp[1], c.want)
			}
		})
	}
}

// The return is capped by what HP the opponent had: an extra that ends the game counts only the HP removed.
func TestNightmareRoomDamageReturnCappedAtHP(t *testing.T) {
	g := setup(t)
	putRoom(g, 0, 0)
	putRoom(g, 0, 1)
	g.hp[1] = 3
	if got := burnAPI(g, 0).Damage(2); got != 3 || g.hp[1] != 0 || !g.over {
		t.Fatalf("Damage(2) = %d, hp %d, over %v; want 3 (all HP) and game over", got, g.hp[1], g.over)
	}
}
