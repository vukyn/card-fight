package engine

import (
	"slices"
	"testing"
)

func graveIDs(cs []Card) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out
}

// TestGraveCardsOwnMatchingMonsters: the owner's own graveyard, monsters only, every copy (EFX-092:
// the sandbox folds them into one entry with a count), oldest first; any hook, no private decision
// needed (EFX-049).
func TestGraveCardsOwnMatchingMonsters(t *testing.T) {
	g := setup(t)
	whelp := Card{ID: "whelp", Name: "Whelp", Faction: "dragon"}
	egg := Card{ID: "egg", Name: "Egg", Faction: "dragon"}
	goblin := Card{ID: "goblin", Name: "Goblin", Faction: "goblin"}
	spell := Card{ID: "spell", Name: "Dragon Spell", Type: CardTypeSpell, Spell: SpellInstant, Faction: "dragon"}
	g.discard[0] = []Card{goblin, egg, spell, whelp, egg}
	g.discard[1] = []Card{{ID: "foe", Name: "Foe", Faction: "dragon"}}
	for _, hook := range []hookKind{hookCast, hookCastGate, hookOptions, hookField} {
		a := effectAPI{g: g, hook: hook, owner: 0}
		if got := graveIDs(a.GraveCards("", Presence{Faction: "dragon"})); !slices.Equal(got, []string{"egg", "whelp", "egg"}) {
			t.Fatalf("hook %d: grave_cards %v, want [egg whelp egg]", hook, got)
		}
	}
	a := effectAPI{g: g, hook: hookCast, owner: 1}
	if got := graveIDs(a.GraveCards("", Presence{Faction: "dragon"})); !slices.Equal(got, []string{"foe"}) {
		t.Fatalf("seat 1: %v, want [foe]", got)
	}
	if got := a.GraveCards("", Presence{Name: "Egg"}); len(got) != 0 {
		t.Fatalf("seat 1 sees seat 0's grave: %v", got)
	}
}
