package engine

import (
	"reflect"
	"testing"
)

// OwnField lists the owner's own units (token included, either stance) in slot order, never
// the opponent's, in every hook that may call it, and changes nothing.
func TestOwnFieldListsOwnUnits(t *testing.T) {
	var gate, opts, choice [][]FieldUnit
	f := &gateFake{hookFake: &hookFake{}}
	f.gate = func(api EffectAPI, _ PlayerID, _ Card) bool {
		gate = append(gate, api.OwnField())
		return true
	}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.optsFor = func(api EffectAPI) []ChoiceOption {
		opts = append(opts, api.OwnField())
		return []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}
	}
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) { choice = append(choice, api.OwnField()) }

	g := setup(t)
	g.effects = f
	token := &Unit{Card: Card{ID: "t_token", Name: "Tok", DEF: 1, Token: true}, Stance: StanceDefense}
	factioned := unit(2, 6, StanceAttack, 1)
	factioned.Card.Faction = "goblin"
	g.setField(0, perTurnUnit(), token, factioned)
	g.setField(1, unit(9, 9, StanceAttack, 1))
	before := g.fields[0][2].Card
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:go")

	want := []FieldUnit{
		{Slot: 0, ID: "whelp", Name: "Whelp", DEF: 2},
		{Slot: 1, ID: "t_token", Name: "Tok", DEF: 1},
		{Slot: 2, ID: before.ID, Name: before.Name, DEF: 6, Faction: "goblin"},
	}
	for name, got := range map[string][][]FieldUnit{"gate": gate, "options": opts, "choice": choice} {
		if len(got) == 0 {
			t.Fatalf("%s never ran", name)
		}
		for _, l := range got {
			if !reflect.DeepEqual(l, want) {
				t.Fatalf("%s: own_field %+v, want %+v", name, l, want)
			}
		}
	}
	if occupied(g, 0) != 3 || occupied(g, 1) != 1 {
		t.Fatalf("own_field changed the field: %d / %d", occupied(g, 0), occupied(g, 1))
	}
}

// Outside the four hooks (choice options, on_choice, can_activate, can_cast) the engine answers nil.
func TestOwnFieldNilElsewhere(t *testing.T) {
	var got []FieldUnit
	called := false
	f := &gateFake{hookFake: &hookFake{}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { got, called = api.OwnField(), true }
	g := setup(t)
	g.effects = f
	g.setField(0, perTurnUnit(), unit(2, 6, StanceAttack, 1))
	mustApply(t, g, 0, "activate:field:0")
	if !called || got != nil {
		t.Fatalf("on_activate own_field = %+v (called %v), want nil", got, called)
	}
}

// A token reports no faction even if its card data carried one; a faction-less card reports "".
func TestOwnFieldFaction(t *testing.T) {
	var got []FieldUnit
	f := &gateFake{hookFake: &hookFake{}}
	f.gate = func(api EffectAPI, _ PlayerID, _ Card) bool {
		got = api.OwnField()
		return true
	}
	g := setup(t)
	g.effects = f
	token := &Unit{Card: Card{ID: "t_token", Name: "Tok", DEF: 1, Token: true, Faction: "dragon"}, Stance: StanceDefense}
	factioned := unit(2, 6, StanceAttack, 1)
	factioned.Card.Faction = "forest"
	g.setField(0, perTurnUnit(), token, factioned)
	g.LegalActions(0)
	want := []string{"", "", "forest"}
	if len(got) != len(want) {
		t.Fatalf("own_field %+v", got)
	}
	for i, w := range want {
		if got[i].Faction != w {
			t.Fatalf("slot %d faction %q, want %q (%+v)", i, got[i].Faction, w, got)
		}
	}
}

// castFieldFake records what OwnField / OppField answer inside OnCast.
type castFieldFake struct {
	*castFake
	own, opp []FieldUnit
}

func (f *castFieldFake) OnCast(api EffectAPI, p PlayerID, c Card) {
	f.own, f.opp = api.OwnField(), api.OppField()
	f.castFake.OnCast(api, p, c)
}

// Since Lua API v34 (CRD-015) a spell's on_cast reads both fields, which are public.
func TestOwnFieldInOnCast(t *testing.T) {
	f := &castFieldFake{castFake: newCastFake("bolt")}
	g := setup(t)
	g.effects = f
	g.setField(0, unit(2, 6, StanceAttack, 1))
	g.setField(1, unit(3, 3, StanceAttack, 2), unit(1, 1, StanceDefense, 3))
	g.hands[0] = []Card{instant("bolt", "Bolt")}
	mustApply(t, g, 0, "cast:0")
	if len(f.own) != 1 || len(f.opp) != 2 {
		t.Fatalf("own %+v opp %+v", f.own, f.opp)
	}
}
