package engine

import (
	"slices"
	"testing"
)

// attachFake is a hookFake that also runs Khi gắn (EFX-061): each call records what Equipped
// answers and the EquipTo of the equip's zone; run, when set, goes on to act.
type attachFake struct {
	*hookFake
	calls []attachCall
	run   func(api EffectAPI, g *Game)
}

type attachCall struct {
	equip    string
	equipped *FieldUnit
	equipTo  int
	owner    PlayerID
}

func (f *attachFake) OnEquipAttached(api EffectAPI, owner PlayerID, equip Card) {
	a := api.(effectAPI)
	call := attachCall{equip: equip.ID, equipped: api.Equipped(), owner: owner, equipTo: -2}
	for _, s := range a.g.spells[owner] {
		if s != nil && s.Card.ID == equip.ID {
			call.equipTo = s.EquipTo
		}
	}
	f.calls = append(f.calls, call)
	if f.run != nil {
		f.run(api, a.g)
	}
}

var _ EquipAttachEffects = (*attachFake)(nil)

func giftCard(id string) Card {
	return Card{ID: id, Name: "Gift " + id, Type: CardTypeSpell, Spell: SpellEquip, Text: "x",
		Equip:   EquipStats{ATK: 2},
		Effects: []Effect{{Trigger: TriggerEquipAttached, Text: "x"}}}
}

// attachGame: seat 0 holds the gift in hand and one unit in slot 0.
func attachGame(t *testing.T, fx *attachFake) *Game {
	t.Helper()
	g := setup(t)
	g.effects = fx
	g.setField(0, unit(1, 1, StanceAttack, 1))
	g.hands[0] = []Card{giftCard("gift")}
	return g
}

func TestEquipAttachedFiresOnceAfterTheCast(t *testing.T) {
	fx := &attachFake{hookFake: &hookFake{}}
	g := attachGame(t, fx)
	evs := mustApply(t, g, 0, "cast:0:0")
	if len(fx.calls) != 1 {
		t.Fatalf("calls %+v", fx.calls)
	}
	c := fx.calls[0]
	if c.equip != "gift" || c.owner != 0 || c.equipTo != 0 {
		t.Fatalf("call %+v: the equip must already be attached when the hook runs", c)
	}
	if c.equipped == nil || c.equipped.ID != "u" || c.equipped.Slot != 0 || c.equipped.Name != "U" {
		t.Fatalf("equipped %+v", c.equipped)
	}
	var got []string
	for _, e := range evs {
		if e.Type == EvEffect {
			got = append(got, e.Card.ID+":"+e.Zone+":"+e.Detail)
		}
	}
	if !slices.Equal(got, []string{"gift:0:equip_attached"}) {
		t.Fatalf("effect events %v", got)
	}
}

func TestEquipAttachedNotOnANegatedCast(t *testing.T) {
	var calls []string
	fx := &attachFake{hookFake: chainFake(&calls, true)}
	g := attachGame(t, fx)
	setChainTrap(g, 1, 0, chainTrap("t1"))
	evs := mustApply(t, g, 0, "cast:0:0")
	evs = append(evs, mustApply(t, g, 1, "choose:trap:0")...)
	for _, e := range eventsOf(evs, EvEffect) {
		if e.Card.ID == "gift" {
			t.Fatalf("effect event for the negated equip: %+v", e)
		}
	}
	if len(fx.calls) != 0 {
		t.Fatalf("calls %+v", fx.calls)
	}
}

func TestEquipAttachedNotWithoutTheTriggerOrAfterGameOver(t *testing.T) {
	fx := &attachFake{hookFake: &hookFake{}}
	g := attachGame(t, fx)
	plain := giftCard("gift")
	plain.Effects = nil
	g.hands[0] = []Card{plain}
	mustApply(t, g, 0, "cast:0:0")
	if len(fx.calls) != 0 {
		t.Fatalf("an equip without the trigger ran %+v", fx.calls)
	}
	fx2 := &attachFake{hookFake: &hookFake{}}
	g2 := attachGame(t, fx2)
	g2.over = true
	g2.fireEquipAttached(0, 0, giftCard("gift"), 0, g2.fields[0][0])
	g2.resolveQueued()
	if len(fx2.calls) != 0 {
		t.Fatalf("ran after game over: %+v", fx2.calls)
	}
}

// TestEquippedAnswersInTheOfferedDecision: an offer from the hook opens with the equip as its card
// and no source unit, and Equipped answers in its choice hooks until the unit leaves.
func TestEquippedAnswersInTheOfferedDecision(t *testing.T) {
	for _, leaves := range []bool{false, true} {
		var inChoice []*FieldUnit
		hf := &hookFake{options: []ChoiceOption{{ID: "go", Label: "Đi", LabelEN: "Go"}}}
		hf.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) { inChoice = append(inChoice, api.Equipped()) }
		fx := &attachFake{hookFake: hf, run: func(api EffectAPI, _ *Game) { api.Offer("", false) }}
		g := attachGame(t, fx)
		mustApply(t, g, 0, "cast:0:0")
		if g.decision == nil || g.decision.Card.ID != "gift" || g.decision.Trigger != TriggerEquipAttached || g.decisionSrc != nil {
			t.Fatalf("decision %+v src %v", g.decision, g.decisionSrc)
		}
		if leaves {
			g.sacrificeUnit(0, 0)
		}
		mustApply(t, g, 0, "choose:go")
		if len(inChoice) != 1 || (inChoice[0] == nil) != leaves {
			t.Fatalf("leaves=%v: Equipped in the choice hook = %+v", leaves, inChoice)
		}
	}
}

func TestEquippedIsNilElsewhere(t *testing.T) {
	g := attachGame(t, &attachFake{hookFake: &hookFake{}})
	eq := &equipSource{owner: 0, slot: 0, unit: g.fields[0][0]}
	for _, tc := range []struct {
		name string
		api  effectAPI
		want bool
	}{
		{"no source", effectAPI{g: g, hook: hookDestroyed, owner: 0}, false},
		{"source in on_destroyed", effectAPI{g: g, hook: hookDestroyed, owner: 0, equip: eq}, true},
		{"source in a gate", effectAPI{g: g, hook: hookGate, owner: 0, equip: eq}, false},
		{"source in on_field", effectAPI{g: g, hook: hookField, owner: 0, equip: eq}, false},
	} {
		if got := tc.api.Equipped() != nil; got != tc.want {
			t.Errorf("%s: Equipped non-nil = %v, want %v", tc.name, got, tc.want)
		}
	}
	// A different unit in the same slot is not the equipped one.
	g.setField(0, unit(1, 1, StanceAttack, 1))
	if (effectAPI{g: g, hook: hookDestroyed, owner: 0, equip: eq}).Equipped() != nil {
		t.Error("a new unit in the slot answered")
	}
}
