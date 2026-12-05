package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestDragonTombData pins Dragon Tomb / Long mộ (EFX-032, EFX-049).
func TestDragonTombData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["dragon_tomb"], meta["dragon_tomb"]
	if c.Name != "Dragon Tomb" || m.NameVI != "Long Mộ" || m.No != 11 || m.Rarity != "rare" || c.Faction != "dragon" || c.Spell != engine.SpellInstant {
		t.Errorf("identity: %q %q no %d %q %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.Spell)
	}
	want := []engine.Effect{{Trigger: "cast", Text: "Pay 3 HP: Special Summon 1 Dragon monster from your graveyard."}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "dragon_tomb.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
}

// TestDragonTombGate: castable only with HP above 3, a Phe Rồng monster in the graveyard and a
// free slot, so it is never cast for nothing.
func TestDragonTombGate(t *testing.T) {
	pool, r := loadReal(t)
	tomb := pool["dragon_tomb"]
	egg := []engine.Card{{ID: "dragon_egg", Name: "Dragon Egg"}}
	full := []engine.FieldUnit{{Slot: 0}, {Slot: 1}, {Slot: 2}}
	cases := []struct {
		name string
		api  *recAPI
		want bool
	}{
		{"ready", &recAPI{hp: 4, maxField: 3, graveCards: egg}, true},
		{"hp 3", &recAPI{hp: 3, maxField: 3, graveCards: egg}, false},
		{"no dragon in grave", &recAPI{hp: 30, maxField: 3}, false},
		{"full field", &recAPI{hp: 30, maxField: 3, graveCards: egg, ownField: full}, false},
	}
	for _, c := range cases {
		if got := r.CanCast(c.api, 0, tomb); got != c.want {
			t.Errorf("%s: can_cast %v, want %v", c.name, got, c.want)
		}
		if len(c.api.graveMatch) > 0 && c.api.graveMatch[0] != (engine.Presence{Faction: "dragon"}) {
			t.Errorf("%s: filter %+v", c.name, c.api.graveMatch[0])
		}
	}
}

// TestDragonTombRevivesFromGraveyard: seat 0 sacrifices a Dragon Egg for a Dragon Whelp, then
// casts Dragon Tomb: 3 HP paid, a public pick of the Egg, a public slot and stance step, and the
// Egg comes back from the graveyard.
func TestDragonTombRevivesFromGraveyard(t *testing.T) {
	g := spellDuel(t, shipped(t, "dragon_egg", "dragon_whelp", "dragon_tomb"), nil)
	if legalHasPrefix(g, "cast:"+itoa(handOf(g, 0, "dragon_tomb"))) {
		t.Fatal("castable with an empty graveyard")
	}
	playHand(t, g, 0, "dragon_egg", "summon:%d:0:defense")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "dragon_whelp", "summon:%d:0:attack:0")
	hp := g.View(0).Me.HP
	playHand(t, g, 0, "dragon_tomb", "cast:%d")
	v := g.View(0)
	if v.Me.HP != hp-3 {
		t.Fatalf("HP %d, want %d", v.Me.HP, hp-3)
	}
	if v.Decision == nil || v.Decision.Private {
		t.Fatalf("decision %+v, want a public one", v.Decision)
	}
	if want := []engine.ChoiceOption{{ID: "dragon_egg", Label: "Dragon Egg", LabelEN: "Dragon Egg", Card: "dragon_egg"}}; !reflect.DeepEqual(v.Decision.Options, want) {
		t.Fatalf("card step %+v, want %+v (no skip)", v.Decision.Options, want)
	}
	// The opponent sees the same public options.
	if o := g.View(1).Decision; o == nil || len(o.Options) != 1 {
		t.Fatalf("opponent's view %+v", o)
	}
	mustApply(t, g, 0, "choose:dragon_egg")
	// WEB-023: the engine asks for the slot (1 and 2 free), then the stance, in public steps.
	want := []engine.ChoiceOption{{ID: "slot:1", Label: "Ô 2", LabelEN: "Slot 2"}, {ID: "slot:2", Label: "Ô 3", LabelEN: "Slot 3"}}
	if d := g.View(0).Decision; d == nil || d.Window != "place" || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("place step %+v, want %+v", d, want)
	}
	answerPlace(t, g, 0, 2, engine.StanceDefense)
	v = g.View(0)
	if u := v.Me.Field[2]; u == nil || u.Card.ID != "dragon_egg" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 2 %+v, want the Egg in defense", u)
	}
	if slices.ContainsFunc(v.Me.Discard, func(c engine.Card) bool { return c.ID == "dragon_egg" }) {
		t.Fatal("the Egg is still in the graveyard")
	}
	if v.Decision != nil {
		t.Fatalf("decision still open: %+v", v.Decision)
	}
}
