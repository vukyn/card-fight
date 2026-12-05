package engine

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func swordCard() Card {
	return Card{ID: "iron_sword", Name: "Iron Sword", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{ATK: 2}, Text: "Quái được trang bị +2 ATK."}
}

func forestEnv() Card {
	return Card{ID: "ancient_forest", Name: "Ancient Forest", Type: CardTypeSpell, Spell: SpellEnvironment, Faction: "forest", Environment: EnvStats{ATK: 1, Faction: "forest"}, Text: "Mọi quái Phe Rừng trên sân +1 ATK."}
}

func plainEnv(atk int) Card {
	return Card{ID: "sun", Name: "Nắng", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: atk}, Text: "Mọi quái trên sân +ATK."}
}

func boltCard() Card {
	return Card{ID: "bolt", Name: "Bolt", Type: CardTypeSpell, Spell: SpellInstant, Effects: []Effect{{Trigger: TriggerCast}}}
}

func forestUnit(atk int, st Stance) *Unit {
	return &Unit{Card: Card{ID: "elf", Name: "Elf", ATK: atk, DEF: 1, Faction: "forest"}, Stance: st, SummonedTurn: 1}
}

// equipOn puts an equip card in p's spell slot zone, attached to p's monster in target.
func (g *Game) equipOn(p PlayerID, zone, target int, c Card) {
	g.spells[p][zone] = &SpellSlot{Card: c, EquipTo: target}
}

// spellDestroys lists the destroy events of spell cards, as "<player>:<id>@<zone>".
func spellDestroys(evs []Event) []string {
	var out []string
	for _, e := range evs {
		if e.Type == EvDestroy && e.Card != nil && e.Card.IsSpell() {
			out = append(out, string(rune('0'+e.Player))+":"+e.Card.ID+"@"+e.Zone)
		}
	}
	return out
}

func actionIDs(g *Game, p PlayerID, prefix string) []string {
	var out []string
	for _, a := range g.LegalActions(p) {
		if len(a.ID) >= len(prefix) && a.ID[:len(prefix)] == prefix {
			out = append(out, a.ID)
		}
	}
	return out
}

func TestEquipCast(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1), nil, unit(1, 1, StanceDefense, 1))
	g.hands[0] = []Card{swordCard()}
	if got, want := actionIDs(g, 0, "cast:"), []string{"cast:0:0", "cast:0:2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cast actions %v, want %v", got, want)
	}
	for _, a := range g.LegalActions(0) {
		if a.ID == "cast:0:2" && (a.Type != ActCast || a.HandIdx != 0 || a.FieldIdx != 2) {
			t.Fatalf("action %+v", a)
		}
	}
	g.spells[0][0] = &SpellSlot{Card: swordCard(), EquipTo: 0} // slot 0 taken: the lowest free is 1
	evs := mustApply(t, g, 0, "cast:0:2")
	s := g.spells[0][1]
	if s == nil || s.Card.ID != "iron_sword" || s.EquipTo != 2 || len(g.hands[0]) != 0 {
		t.Fatalf("spells %+v hand %v", g.spells[0], g.hands[0])
	}
	if got := typesOf(evs, EvCast, EvEffect); !reflect.DeepEqual(got, []string{"cast(equip)"}) {
		t.Fatalf("events %v", got)
	}
	for _, e := range evs {
		if e.Type == EvCast && (e.Zone != "1" || e.Slot == nil || *e.Slot != 2 || e.Card.ID != "iron_sword") {
			t.Fatalf("cast event %+v", e)
		}
		// The equipped monster is named on the event, so a log line can say who got it.
		if e.Type == EvCast && (e.Target == nil || e.Target.ID != g.fields[0][2].Card.ID) {
			t.Fatalf("cast event target %+v, want %+v", e.Target, g.fields[0][2].Card)
		}
	}
	if g.summoned || len(g.discard[0]) != 0 {
		t.Fatalf("summoned %v discard %v", g.summoned, g.discard[0])
	}
}

func TestEquipCastZoneZero(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.hands[0] = []Card{swordCard()}
	evs := mustApply(t, g, 0, "cast:0:0")
	for _, e := range evs {
		if e.Type == EvCast && (e.Zone != "0" || e.Slot == nil || *e.Slot != 0) {
			t.Fatalf("cast event %+v", e)
		}
	}
}

func TestEquipNeedsFreeSpellSlot(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake("bolt")
	g.setField(0, unit(2, 2, StanceAttack, 1))
	for z := range g.spells[0] {
		g.equipOn(0, z, 0, swordCard())
	}
	g.hands[0] = []Card{swordCard(), forestEnv(), boltCard()}
	if got, want := actionIDs(g, 0, "cast:"), []string{"cast:1", "cast:2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cast actions %v, want %v", got, want)
	}
}

func TestEquipNeedsOwnMonster(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(2, 2, StanceAttack, 1))
	g.hands[0] = []Card{swordCard()}
	if got := actionIDs(g, 0, "cast:"); len(got) != 0 {
		t.Fatalf("cast actions %v", got)
	}
}

func TestEquipOnlyInMain(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.hands[0] = []Card{swordCard(), forestEnv()}
	g.forcePhase(PhaseBattle)
	if got := actionIDs(g, 0, "cast:"); len(got) != 0 {
		t.Fatalf("cast in battle %v", got)
	}
	g.forcePhase(PhaseMain2)
	if got := actionIDs(g, 0, "cast:"); len(got) != 2 {
		t.Fatalf("cast in main2 %v", got)
	}
	g.QueueOfferForTest(0, Card{ID: "x"})
	if got := actionIDs(g, 0, "cast:"); len(got) != 0 {
		t.Fatalf("cast with a queued offer %v", got)
	}
}

func TestEnvironmentCast(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{forestEnv()}
	if got := actionIDs(g, 0, "cast:"); !reflect.DeepEqual(got, []string{"cast:0"}) {
		t.Fatalf("cast actions %v", got)
	}
	evs := mustApply(t, g, 0, "cast:0")
	if g.envs[0] == nil || g.envs[0].ID != "ancient_forest" || len(g.hands[0]) != 0 {
		t.Fatalf("env %+v hand %v", g.envs[0], g.hands[0])
	}
	if got := typesOf(evs, EvCast, EvEffect, EvDestroy); !reflect.DeepEqual(got, []string{"cast(environment)"}) {
		t.Fatalf("events %v", got)
	}
	for _, e := range evs {
		if e.Type == EvCast && (e.Zone != "env" || e.Slot != nil) {
			t.Fatalf("cast event %+v", e)
		}
	}
	if g.summoned {
		t.Fatal("cast used the summon")
	}
}

func TestEnvironmentReplaceAndStack(t *testing.T) {
	g := setup(t)
	old := plainEnv(3)
	g.envs[0] = &old
	theirs := forestEnv()
	g.envs[1] = &theirs
	g.setField(0, forestUnit(2, StanceAttack))
	g.setField(1, forestUnit(2, StanceAttack))
	g.hands[0] = []Card{forestEnv()}
	evs := mustApply(t, g, 0, "cast:0")
	if g.envs[0] == nil || g.envs[0].ID != "ancient_forest" {
		t.Fatalf("own env %+v", g.envs[0])
	}
	if g.envs[1] == nil || g.envs[1].ID != "ancient_forest" {
		t.Fatalf("opponent env %+v", g.envs[1])
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "sun" || len(g.discard[1]) != 0 {
		t.Fatalf("discards %v / %v", g.discard[0], g.discard[1])
	}
	if got := typesOf(evs, EvCast, EvDestroy); !reflect.DeepEqual(got, []string{"cast(environment)", "destroy"}) {
		t.Fatalf("events %v", got)
	}
	if got := spellDestroys(evs); !reflect.DeepEqual(got, []string{"0:sun@env"}) {
		t.Fatalf("spell destroys %v", got)
	}
	// Both forests stack on Rừng units on both fields.
	for p := PlayerID(0); p < 2; p++ {
		if got := g.effectiveATK(p, 0); got != 4 {
			t.Fatalf("player %d forest unit ATK %d, want 4", p, got)
		}
	}
}

func TestEquipAndEnvATK(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.equipOn(0, 0, 0, swordCard())
	for _, seat := range []PlayerID{0, 1} {
		v := g.View(seat)
		side := v.Me
		if seat == 1 {
			side = v.Opponent
		}
		if side.Field[0].ATKAura != 2 {
			t.Fatalf("seat %d atk_aura %d, want 2", seat, side.Field[0].ATKAura)
		}
	}
	g.forcePhase(PhaseBattle)
	hp := g.hp[1]
	mustApply(t, g, 0, "attack:0:direct")
	if g.hp[1] != hp-4 {
		t.Fatalf("hp %d, want %d", g.hp[1], hp-4)
	}

	// A faction environment on either side reaches only matching non-token units.
	for _, side := range []PlayerID{0, 1} {
		g := setup(t)
		env := forestEnv()
		g.envs[side] = &env
		tok := forestUnit(2, StanceAttack)
		tok.Card.Token = true
		g.setField(0, forestUnit(2, StanceAttack), unit(2, 2, StanceAttack, 1), tok)
		if got := []int{g.effectiveATK(0, 0), g.effectiveATK(0, 1), g.effectiveATK(0, 2)}; !reflect.DeepEqual(got, []int{3, 2, 2}) {
			t.Fatalf("env on side %d: ATK %v, want [3 2 2]", side, got)
		}
	}

	// No faction: every unit, tokens included.
	g = setup(t)
	env := plainEnv(1)
	g.envs[1] = &env
	tok := unit(2, 2, StanceAttack, 1)
	tok.Card.Token = true
	g.setField(0, forestUnit(2, StanceAttack), unit(2, 2, StanceAttack, 1), tok)
	if got := []int{g.effectiveATK(0, 0), g.effectiveATK(0, 1), g.effectiveATK(0, 2)}; !reflect.DeepEqual(got, []int{3, 3, 3}) {
		t.Fatalf("no-faction env: ATK %v, want [3 3 3]", got)
	}
}

func TestEquipATKInBattle(t *testing.T) {
	// 2 ATK + sword 2 = 4 beats a 3-DEF defender; without the sword it would bounce off.
	g := effectDuel(t, nil, unit(2, 2, StanceAttack, 1), unit(0, 3, StanceDefense, 1))
	g.equipOn(0, 0, 0, swordCard())
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatalf("defender survived: %+v", g.fields[1][0])
	}
	// A forest environment lifts an attacker past a defender too.
	g = effectDuel(t, nil, forestUnit(2, StanceAttack), unit(0, 3, StanceDefense, 1))
	e1, e2 := forestEnv(), forestEnv()
	g.envs[0], g.envs[1] = &e1, &e2
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatalf("defender survived the environment: %+v", g.fields[1][0])
	}
}

func TestSpellBonusCapped(t *testing.T) {
	g := setup(t)
	g.effects = &kingFake{includeSelf: true}
	k := king(90, StanceAttack)
	k.ATKBonus = 1
	g.setField(0, k)
	big := swordCard()
	big.Equip.ATK = 9
	g.equipOn(0, 0, 0, big)
	g.equipOn(0, 1, 0, big)
	env := plainEnv(9)
	g.envs[1] = &env
	if got := g.effectiveATK(0, 0); got != MaxATK {
		t.Fatalf("effective ATK %d, want %d", got, MaxATK)
	}
	u := g.View(0).Me.Field[0]
	if sum := u.Card.ATK + u.ATKBonus + u.ATKAura; sum != MaxATK {
		t.Fatalf("view sum %d (aura %d), want %d", sum, u.ATKAura, MaxATK)
	}
}

func TestEquipDetachesOnEveryLeave(t *testing.T) {
	bystander := func(g *Game, p PlayerID, slot int) {
		g.fields[p][slot] = unit(1, 1, StanceDefense, 1)
		g.equipOn(p, 2, slot, swordCard())
	}
	cases := []struct {
		name   string
		owner  PlayerID
		zone   int
		run    func(t *testing.T) (*Game, []Event)
		target int
	}{
		{"battle destroy", 0, 0, func(t *testing.T) (*Game, []Event) {
			g := effectDuel(t, nil, unit(1, 1, StanceAttack, 1), unit(9, 9, StanceAttack, 1))
			g.equipOn(0, 0, 0, swordCard())
			bystander(g, 0, 1)
			return g, mustApply(t, g, 0, "attack:0:0")
		}, 0},
		{"self-destruct", 0, 0, func(t *testing.T) (*Game, []Event) {
			g := effectDuel(t, nil, sdUnit("kamikaze", 3, 0, StanceAttack, SDAfterAttack), nil)
			g.equipOn(0, 0, 0, swordCard())
			bystander(g, 0, 1)
			return g, mustApply(t, g, 0, "attack:0:direct")
		}, 0},
		{"summon-cost sacrifice", 0, 1, func(t *testing.T) (*Game, []Event) {
			g := setup(t)
			g.setField(0, unit(1, 1, StanceAttack, 1))
			g.equipOn(0, 1, 0, swordCard())
			bystander(g, 0, 1)
			g.hands[0] = []Card{{ID: "big", Name: "Big", ATK: 9, DEF: 9, Cost: Cost{Sacrifice: 1}}}
			return g, mustApply(t, g, 0, "summon:0:2:attack:0")
		}, 0},
		{"sacrifice_self", 0, 0, func(t *testing.T) (*Game, []Event) {
			g := setup(t)
			f := &gateFake{hookFake: &hookFake{options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}}}
			f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
			f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
				if err := api.SacrificeSelf(); err != nil {
					t.Errorf("sacrifice_self: %v", err)
				}
			}
			g.effects = f
			g.setField(0, perTurnUnit())
			g.equipOn(0, 0, 0, swordCard())
			bystander(g, 0, 1)
			mustApply(t, g, 0, "activate:field:0")
			return g, mustApply(t, g, 0, "choose:go")
		}, 0},
		{"ctx.sacrifice(slot)", 0, 0, func(t *testing.T) (*Game, []Event) {
			var defs []int
			var errs []error
			g := setup(t)
			g.effects = slotSacFake(2, &defs, &errs)
			g.setField(0, perTurnUnit(), nil, unit(1, 3, StanceAttack, 1))
			g.equipOn(0, 0, 2, swordCard())
			bystander(g, 0, 1)
			mustApply(t, g, 0, "activate:field:0")
			evs := mustApply(t, g, 0, "choose:go")
			if len(errs) != 1 || errs[0] != nil {
				t.Fatalf("errs %v", errs)
			}
			return g, evs
		}, 2},
		{"Thu hồi", 0, 0, func(t *testing.T) (*Game, []Event) {
			g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), nil)
			g.equipOn(0, 0, 0, swordCard())
			bystander(g, 0, 1)
			return g, mustApply(t, g, 0, "attack:0:direct")
		}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, evs := tc.run(t)
			if g.spells[tc.owner][tc.zone] != nil {
				t.Fatalf("equip still in zone %d: %+v", tc.zone, g.spells[tc.owner][tc.zone])
			}
			if s := g.spells[tc.owner][2]; s == nil || s.EquipTo != 1 {
				t.Fatalf("bystander equip lost: %+v", s)
			}
			want := []string{"0:iron_sword@" + string(rune('0'+tc.zone))}
			if got := spellDestroys(evs); !reflect.DeepEqual(got, want) {
				t.Fatalf("spell destroys %v, want %v", got, want)
			}
			// Cause before effect: the monster's own leave event comes before its equip's destroy.
			leave := slices.IndexFunc(evs, func(e Event) bool {
				return (e.Type == EvDestroy || e.Type == EvSacrifice || e.Type == EvReturn) && e.Card != nil && !e.Card.IsSpell() && e.Player == tc.owner
			})
			equip := slices.IndexFunc(evs, func(e Event) bool { return e.Type == EvDestroy && e.Card != nil && e.Card.IsSpell() })
			if leave < 0 || equip < 0 || leave > equip {
				t.Fatalf("monster leave event at %d, equip destroy at %d; want leave first: %v", leave, equip, typesOf(evs))
			}
			if n := len(slices.DeleteFunc(slices.Clone(g.discard[tc.owner]), func(c Card) bool { return c.ID != "iron_sword" })); n != 1 {
				t.Fatalf("%d swords in the graveyard, want 1", n)
			}
			if !slices.ContainsFunc(g.discard[tc.owner], func(c Card) bool { return c.ID == "iron_sword" }) {
				t.Fatalf("discard %v", g.discard[tc.owner])
			}
		})
	}

	t.Run("Bất tử save keeps it", func(t *testing.T) {
		g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1))
		g.equipOn(1, 0, 0, swordCard())
		evs := mustApply(t, g, 0, "attack:0:0")
		if s := g.spells[1][0]; s == nil || s.EquipTo != 0 {
			t.Fatalf("equip gone after a save: %+v", s)
		}
		if got := spellDestroys(evs); len(got) != 0 {
			t.Fatalf("spell destroys %v", got)
		}
	})
}

func TestSummonIntoFreedSlotHasNoEquip(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(1, 1, StanceAttack, 1))
	g.equipOn(0, 0, 0, swordCard())
	g.hands[0] = []Card{{ID: "big", Name: "Big", ATK: 5, DEF: 5, Cost: Cost{Sacrifice: 1}}}
	mustApply(t, g, 0, "summon:0:0:attack:0")
	if u := g.fields[0][0]; u == nil || u.Card.ID != "big" {
		t.Fatalf("slot 0 %+v", g.fields[0][0])
	}
	for z, s := range g.spells[0] {
		if s != nil {
			t.Fatalf("zone %d still holds %+v", z, s)
		}
	}
	if got := g.effectiveATK(0, 0); got != 5 {
		t.Fatalf("new unit ATK %d, want 5", got)
	}
	if a := g.View(0).Me.Field[0].ATKAura; a != 0 {
		t.Fatalf("new unit atk_aura %d", a)
	}
}

// fieldSpellDeck alternates monsters, equips and environments.
func fieldSpellDeck() []Card {
	d := make([]Card, 30)
	for i := range d {
		switch i % 3 {
		case 0:
			d[i] = Card{ID: "m", Name: "M", ATK: 3, DEF: 3, Faction: "forest"}
		case 1:
			d[i] = swordCard()
		default:
			d[i] = forestEnv()
		}
	}
	return d
}

// playFieldSpells plays a fixed policy: prefer a cast, then a summon, then end the turn (the End
// phase discards the first card); it returns the action ids played.
func playFieldSpells(t *testing.T, g *Game, steps int) []string {
	t.Helper()
	var ids []string
	for i := 0; i < steps && !g.over; i++ {
		p := g.Actor()
		acts := g.LegalActions(p)
		if len(acts) == 0 {
			t.Fatalf("no legal action for %d at step %d", p, i)
		}
		pick := acts[len(acts)-1].ID
		for _, pref := range []string{"cast:", "summon:", "discard:"} {
			if j := slices.IndexFunc(acts, func(a Action) bool { return len(a.ID) >= len(pref) && a.ID[:len(pref)] == pref }); j >= 0 {
				pick = acts[j].ID
				break
			}
		}
		mustApply(t, g, p, pick)
		ids = append(ids, pick)
	}
	return ids
}

func TestSpellsInBothViews(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.equipOn(0, 1, 0, swordCard())
	env := forestEnv()
	g.envs[0] = &env
	for _, seat := range []PlayerID{0, 1} {
		v := g.View(seat)
		side := v.Me
		if seat == 1 {
			side = v.Opponent
		}
		if len(side.Spells) != 3 || side.Spells[0] != nil || side.Spells[2] != nil || side.Spells[1] == nil ||
			side.Spells[1].Card.ID != "iron_sword" || side.Spells[1].EquipTo != 0 {
			t.Fatalf("seat %d spells %+v", seat, side.Spells)
		}
		if side.Env == nil || side.Env.ID != "ancient_forest" {
			t.Fatalf("seat %d env %+v", seat, side.Env)
		}
		other := v.Opponent
		if seat == 1 {
			other = v.Me
		}
		if len(other.Spells) != 3 || other.Env != nil {
			t.Fatalf("seat %d other side spells %+v env %+v", seat, other.Spells, other.Env)
		}
	}
	// A view is a copy: changing it leaves the game alone.
	g.View(0).Me.Spells[1].EquipTo = 2
	if g.spells[0][1].EquipTo != 0 {
		t.Fatal("view aliases the game's spell slot")
	}
	raw, err := json.Marshal(g.View(1).Opponent)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["spells"]; !ok {
		t.Fatalf("no spells key in %s", raw)
	}
	if _, ok := m["env"]; !ok {
		t.Fatalf("no env key in %s", raw)
	}

	// Replay: the same seed and the same action ids reproduce the spell zones.
	newGame := func() *Game {
		g, err := New(DefaultRuleset(), [2][]Card{fieldSpellDeck(), fieldSpellDeck()}, 7)
		if err != nil {
			t.Fatal(err)
		}
		return started(t, g)
	}
	a := newGame()
	ids := playFieldSpells(t, a, 60)
	placed := 0
	for p := 0; p < 2; p++ {
		for _, s := range a.spells[p] {
			if s != nil {
				placed++
			}
		}
		if a.envs[p] != nil {
			placed++
		}
	}
	if placed == 0 {
		t.Fatalf("scripted game placed no field spell: %v", ids)
	}
	b := newGame()
	for _, id := range ids {
		mustApply(t, b, b.Actor(), id)
	}
	for _, seat := range []PlayerID{0, 1} {
		if !reflect.DeepEqual(a.View(seat), b.View(seat)) {
			t.Fatalf("seat %d views differ after replay", seat)
		}
	}
}

func TestSpellCardsEveryHook(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1), unit(2, 2, StanceAttack, 1))
	g.equipOn(0, 2, 1, swordCard())
	g.equipOn(0, 0, 0, swordCard())
	g.envs[0] = &Card{ID: "sun", Name: "Nắng", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: 1}}
	g.equipOn(1, 1, 0, Card{ID: "axe", Name: "Rìu", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{ATK: 1}})
	env := forestEnv()
	g.envs[1] = &env
	want := []SpellRef{
		{0, "0", "iron_sword", "Iron Sword", false}, {0, "2", "iron_sword", "Iron Sword", false}, {0, ZoneEnv, "sun", "Nắng", false},
		{1, "1", "axe", "Rìu", false}, {1, ZoneEnv, "ancient_forest", "Ancient Forest", false},
	}
	for _, h := range allHooks {
		got := effectAPI{g: g, hook: h, owner: 0, slot: -1}.SpellCards()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("hook %d: %+v, want %+v", h, got, want)
		}
	}
	got := effectAPI{g: g, hook: hookField, owner: 1, slot: -1}.SpellCards()
	got[0].ID = "mutated"
	if again := (effectAPI{g: g, hook: hookField, owner: 1, slot: -1}).SpellCards(); again[0].ID != "iron_sword" {
		t.Fatal("SpellCards result is not a fresh copy")
	}
	if g.spells[0][0].Card.ID != "iron_sword" {
		t.Fatal("mutation reached the game")
	}
}

// TestDestroySpellOnlyInCastOrPerTurnChoice: DestroySpell runs only in on_choice of a cast or
// (Lua API v18) a per_turn decision, or (v58, CRD-029) a cast's on_cast; every other hook and trigger is refused.
func TestDestroySpellOnlyInCastOrPerTurnChoice(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.equipOn(0, 0, 0, swordCard())
	for _, h := range allHooks {
		for _, trig := range []string{TriggerCast, TriggerPerTurn, TriggerFromGraveyard, "graveyard", "destroyed", ""} {
			if h == hookChoice && (trig == TriggerCast || trig == TriggerPerTurn) || h == hookCast && trig == TriggerCast {
				continue
			}
			api := effectAPI{g: g, hook: h, owner: 0, slot: -1, trigger: trig}
			if err := api.DestroySpell(0, "0"); err == nil {
				t.Fatalf("hook %d trigger %q: DestroySpell allowed", h, trig)
			}
		}
	}
	if g.spells[0][0] == nil || len(g.discard[0]) != 0 {
		t.Fatal("a refused DestroySpell moved a card")
	}
	api := effectAPI{g: g, hook: hookChoice, owner: 1, slot: -1, trigger: TriggerCast}
	start := len(g.log)
	if err := api.DestroySpell(0, "0"); err != nil {
		t.Fatal(err)
	}
	if g.spells[0][0] != nil || len(g.discard[0]) != 1 || g.discard[0][0].ID != "iron_sword" {
		t.Fatalf("spells %v discard %v", g.spells[0], g.discard[0])
	}
	if got := spellDestroys(g.log[start:]); !reflect.DeepEqual(got, []string{"0:iron_sword@0"}) {
		t.Fatalf("events %v", got)
	}
	// A per_turn choice may destroy too.
	g.equipOn(0, 1, 0, swordCard())
	perTurn := effectAPI{g: g, hook: hookChoice, owner: 1, slot: -1, trigger: TriggerPerTurn}
	if err := perTurn.DestroySpell(0, "1"); err != nil || g.spells[0][1] != nil || len(g.discard[0]) != 2 {
		t.Fatalf("per_turn choice: err %v spells %v", err, g.spells[0])
	}
}

func TestDestroySpellArgsValidated(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.equipOn(0, 0, 0, swordCard())
	g.envs[1] = &Card{ID: "sun", Name: "Nắng", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: 1}}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	for _, bad := range []struct {
		p PlayerID
		z string
	}{{2, "0"}, {-1, "0"}, {0, ""}, {0, "3"}, {0, "-1"}, {0, "x"}, {0, "ENV"}, {0, "01"}, {0, "1"}, {0, ZoneEnv}, {1, "0"}} {
		if err := api.DestroySpell(bad.p, bad.z); err == nil {
			t.Errorf("DestroySpell(%d, %q) succeeded", bad.p, bad.z)
		}
	}
	if g.spells[0][0] == nil || g.envs[1] == nil || len(g.discard[0])+len(g.discard[1]) != 0 {
		t.Fatal("a refused DestroySpell moved a card")
	}
	if err := api.DestroySpell(1, ZoneEnv); err != nil {
		t.Fatal(err)
	}
	if g.envs[1] != nil || len(g.discard[1]) != 1 {
		t.Fatalf("env %v discard %v", g.envs[1], g.discard[1])
	}
}

func TestDestroySpellRemovesBonus(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.equipOn(0, 0, 0, swordCard())
	g.envs[1] = &Card{ID: "sun", Name: "Nắng", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: 3}}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	aura := func() int { return g.View(0).Me.Field[0].ATKAura }
	if a := aura(); a != 5 {
		t.Fatalf("aura %d, want 5", a)
	}
	if err := api.DestroySpell(0, "0"); err != nil {
		t.Fatal(err)
	}
	if a := aura(); a != 3 {
		t.Fatalf("after equip destroyed: aura %d, want 3", a)
	}
	if err := api.DestroySpell(1, ZoneEnv); err != nil {
		t.Fatal(err)
	}
	if a := aura(); a != 0 {
		t.Fatalf("after env destroyed: aura %d, want 0", a)
	}
}

func grantCard(n int) Card {
	return Card{ID: "ward", Name: "Ward", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{Undying: n}}
}

// grantDuel: p0 attacks (two attacks) into p1's slot 0, a plain unit wearing a Bất tử equip.
func grantDuel(t *testing.T, undying int, equips ...Card) *Game {
	t.Helper()
	atk := unit(7, 0, StanceAttack, 1)
	atk.ExtraAttacks = 1
	def := unit(2, 0, StanceAttack, 1)
	def.Card.Undying = undying
	g := effectDuel(t, nil, atk, def)
	for z, c := range equips {
		g.equipOn(1, z, 0, c)
	}
	return g
}

func TestEquipFactionLimit(t *testing.T) {
	g := setup(t)
	c := Card{ID: "leaf", Name: "Leaf", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{ATK: 1, Faction: "forest"}}
	g.setField(0, forestUnit(2, StanceAttack), unit(2, 2, StanceAttack, 1), &Unit{Card: Card{ID: "t_token", Name: "T", Token: true}, Stance: StanceAttack})
	g.hands[0] = []Card{c}
	if got, want := actionIDs(g, 0, "cast:"), []string{"cast:0:0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cast actions %v, want %v", got, want)
	}
	g.setField(0, nil, unit(2, 2, StanceAttack, 1), &Unit{Card: Card{ID: "t_token", Name: "T", Token: true}, Stance: StanceAttack})
	if got := actionIDs(g, 0, "cast:"); len(got) != 0 {
		t.Fatalf("cast actions %v, want none", got)
	}
}

func TestEquipUndyingGrantsSave(t *testing.T) {
	g := grantDuel(t, 0, grantCard(1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect, EvDestroy); !reflect.DeepEqual(got, []string{"protect"}) {
		t.Fatalf("events %v", got)
	}
	if u := g.fields[1][0]; u == nil || u.UndyingUsed != 1 {
		t.Fatalf("unit %+v", u)
	}
	evs = mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect, EvDestroy); len(got) == 0 || got[0] != "destroy" || g.fields[1][0] != nil {
		t.Fatalf("events %v", got)
	}
}

func TestEquipUndyingStacksAfterUse(t *testing.T) {
	g := grantDuel(t, 1)
	g.fields[1][0].UndyingUsed = 1
	g.equipOn(1, 0, 0, grantCard(1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect, EvDestroy); !reflect.DeepEqual(got, []string{"protect"}) {
		t.Fatalf("events %v", got)
	}
	if g.fields[1][0] == nil || g.fields[1][0].UndyingUsed != 2 {
		t.Fatalf("unit %+v", g.fields[1][0])
	}
}

func TestEquipUndyingLeavesWithSpell(t *testing.T) {
	g := grantDuel(t, 0, grantCard(1))
	g.fields[1][0].UndyingUsed = 1
	g.destroySpellZone(1, 0)
	if v := g.View(1).Me.Field[0]; v.UndyingBonus != 0 {
		t.Fatalf("undying_bonus %d", v.UndyingBonus)
	}
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatal("unit survived without the equip")
	}
}

func TestEquipUndyingOnlyNoATK(t *testing.T) {
	g := grantDuel(t, 0, grantCard(2))
	if got := g.spellBonus(1, 0); got != 0 {
		t.Fatalf("spellBonus %d", got)
	}
	v := g.View(1).Me.Field[0]
	if v.ATKAura != 0 || v.UndyingBonus != 2 {
		t.Fatalf("view aura %d bonus %d", v.ATKAura, v.UndyingBonus)
	}
}

func TestEquipUndyingCapped(t *testing.T) {
	g := grantDuel(t, 8, grantCard(2), grantCard(2))
	if got := g.effectiveUndying(1, 0); got != 9 {
		t.Fatalf("effectiveUndying %d", got)
	}
	if v := g.View(1).Me.Field[0]; v.UndyingBonus != 1 {
		t.Fatalf("undying_bonus %d", v.UndyingBonus)
	}
	if got := g.effectiveUndying(1, 2); got != 0 {
		t.Fatalf("empty slot %d", got)
	}
}

func TestEquipUndyingNoSaveAfterLethal(t *testing.T) {
	g := grantDuel(t, 0, grantCard(1))
	g.hp[1] = 5
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect); len(got) != 0 {
		t.Fatalf("protect events %v", got)
	}
	if g.fields[1][0] != nil {
		t.Fatal("unit survived lethal damage")
	}
}

func TestEquipUndyingInBothViews(t *testing.T) {
	g := grantDuel(t, 0, grantCard(2))
	if v := g.View(1).Me.Field[0]; v.UndyingBonus != 2 {
		t.Fatalf("owner view %d", v.UndyingBonus)
	}
	if v := g.View(0).Opponent.Field[0]; v.UndyingBonus != 2 {
		t.Fatalf("opponent view %d", v.UndyingBonus)
	}
}

func tauntEquip() Card {
	return Card{ID: "shield", Name: "Shield", Type: CardTypeSpell, Spell: SpellEquip, Equip: EquipStats{Taunt: true}}
}

// tauntGrantDuel: p0 has one attacker; p1 has three plain units, slot 1 wearing a taunt equip.
func tauntGrantDuel(t *testing.T) *Game {
	t.Helper()
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	g.equipOn(1, 0, 1, tauntEquip())
	return g
}

func TestEquipTauntRestrictsTargets(t *testing.T) {
	g := tauntGrantDuel(t)
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestEquipTauntGoneWhenEquipDestroyed(t *testing.T) {
	g := tauntGrantDuel(t)
	g.destroySpellZone(1, 0)
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0", "attack:0:1", "attack:0:2"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestEquipTauntGoneWhenUnitLeaves(t *testing.T) {
	g := tauntGrantDuel(t)
	g.leaveField(1, 1, func() {}, nil)
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0", "attack:0:2"}) {
		t.Fatalf("attacks %v", got)
	}
	if g.effectiveTaunt(1, 1) {
		t.Fatal("empty slot has taunt")
	}
}

func TestEquipTauntOnPrintedTauntNoFlag(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, tauntUnit(StanceAttack), unit(1, 1, StanceAttack, 1))
	g.equipOn(1, 0, 0, tauntEquip())
	if !g.effectiveTaunt(1, 0) {
		t.Fatal("printed taunt lost")
	}
	if v := g.View(1).Me.Field[0]; v.TauntGranted {
		t.Fatal("taunt_granted set on a printed taunt")
	}
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestEquipTauntInBothViews(t *testing.T) {
	g := tauntGrantDuel(t)
	if v := g.View(1).Me.Field[1]; !v.TauntGranted {
		t.Fatal("owner view lacks taunt_granted")
	}
	if v := g.View(0).Opponent.Field[1]; !v.TauntGranted {
		t.Fatal("opponent view lacks taunt_granted")
	}
	if v := g.View(0).Opponent.Field[0]; v.TauntGranted {
		t.Fatal("unequipped unit flagged")
	}
}

func TestEquipTauntOnToken(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), &Unit{Card: Card{ID: "t_token", Name: "T", Token: true}, Stance: StanceDefense})
	g.equipOn(1, 0, 1, tauntEquip())
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("attacks %v", got)
	}
}
