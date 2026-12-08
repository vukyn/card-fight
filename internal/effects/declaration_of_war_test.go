package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestDeclarationOfWarData pins Declaration of War / Lời Tuyên Chiến (EFX-035).
func TestDeclarationOfWarData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["declaration_of_war"], meta["declaration_of_war"]
	if c.Name != "Declaration of War" || m.NameVI != "Lời Tuyên Chiến" || m.No != 51 || m.Rarity != "rare" || c.Faction != "knight" || c.Spell != engine.SpellInstant {
		t.Errorf("identity: %q %q no %d %q %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.Spell)
	}
	want := []engine.Effect{{Trigger: cards.TriggerCast, Text: "Choose 1 of your Knight monsters: it can attack 1 more time this turn."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "declaration_of_war.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

func TestDeclarationOfWarGateAndOptions(t *testing.T) {
	pool, r := loadReal(t)
	decl := pool["declaration_of_war"]
	if r.CanCast(&recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "slime", Name: "Slime"}}}, 0, decl) {
		t.Fatal("castable without a knight")
	}
	api := &recAPI{ownField: []engine.FieldUnit{
		{Slot: 0, ID: "cavalier", Name: "Cavalier", Faction: "knight"},
		{Slot: 1, ID: "slime", Name: "Slime"},
		{Slot: 2, ID: "squire", Name: "Squire", Faction: "knight"},
	}}
	if !r.CanCast(api, 0, decl) {
		t.Fatal("not castable beside a knight")
	}
	r.OnCast(api, 0, decl)
	if len(api.offered) != 1 || api.offered[0].private {
		t.Fatalf("offers %+v, want one public decision", api.offered)
	}
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Cavalier (ô 1)", LabelEN: "Cavalier (slot 1)", Card: "cavalier"}, {ID: "slot:2", Label: "Squire (ô 3)", LabelEN: "Squire (slot 3)", Card: "squire"}}
	if got := r.ChoiceOptions(api, 0, decl, cards.TriggerCast); !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v (no skip)", got, want)
	}
	r.OnChoice(api, 0, decl, cards.TriggerCast, "slot:2")
	if !slices.Equal(api.extraAt, []int{2}) {
		t.Fatalf("extraAt %v, want [2]", api.extraAt)
	}
}

// TestDeclarationOfWarAttacksTwice: seat 0 summons Cavalier on turn 1, casts the spell in Main 1
// of turn 3, and Cavalier attacks the empty-fielded opponent directly twice.
func TestDeclarationOfWarAttacksTwice(t *testing.T) {
	g := spellDuel(t, shipped(t, "cavalier", "declaration_of_war"), nil)
	playHand(t, g, 0, "cavalier", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "declaration_of_war", "cast:%d")
	mustApply(t, g, 0, "choose:slot:0")
	if u := g.View(0).Me.Field[0]; u == nil || u.ExtraAttacks != 1 {
		t.Fatalf("Cavalier %+v, want one extra attack", u)
	}
	hp := g.View(1).Me.HP
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 0, "attack:0:direct")
	if got := g.View(1).Me.HP; got != hp-2*5 {
		t.Fatalf("opponent HP %d, want %d after two Cavalier hits", got, hp-10)
	}
	if legalHasPrefix(g, "attack:0:") {
		t.Fatal("a third attack is legal")
	}
}
