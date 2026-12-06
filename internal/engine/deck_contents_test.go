package engine

import (
	"slices"
	"testing"
)

// AGT-022: DeckContents lists a seat's deck sorted by name then id, never in deck order, and
// returns a copy.
func TestDeckContentsSortedNeverInOrder(t *testing.T) {
	deck := []Card{
		{ID: "zeta", Name: "Zeta", ATK: 1, DEF: 1},
		{ID: "alpha_b", Name: "Alpha", ATK: 1, DEF: 1},
		{ID: "mid", Name: "Mid", ATK: 1, DEF: 1},
		{ID: "alpha_a", Name: "Alpha", ATK: 1, DEF: 1},
		{ID: "beta", Name: "Beta", ATK: 1, DEF: 1},
		{ID: "mid", Name: "Mid", ATK: 1, DEF: 1},
	}
	other := []Card{{ID: "opp", Name: "Opp", ATK: 1, DEF: 1}, {ID: "opp", Name: "Opp", ATK: 1, DEF: 1}}
	rs := DefaultRuleset()
	rs.DeckMin, rs.DeckMax = len(deck), len(deck)
	other = append(other, other...)
	other = append(other, other[:2]...)
	g, err := New(rs, [2][]Card{other, deck}, 7)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(cs []Card) []string {
		out := make([]string, len(cs))
		for i, c := range cs {
			out[i] = c.ID
		}
		return out
	}
	got := ids(g.DeckContents(1))
	want := []string{"alpha_a", "alpha_b", "beta", "mid", "mid", "zeta"}
	if !slices.Equal(got, want) {
		t.Fatalf("DeckContents = %v, want %v", got, want)
	}
	if slices.Equal(ids(g.decks[1]), want) {
		t.Fatal("seed leaves the deck in sorted order: the test cannot tell order from sort")
	}
	c := g.DeckContents(1)
	c[0].Name = "changed"
	if g.DeckContents(1)[0].Name == "changed" {
		t.Fatal("DeckContents must return a copy")
	}
	for _, c := range g.DeckContents(0) {
		if c.ID != "opp" {
			t.Fatalf("seat 0 lists %q", c.ID)
		}
	}
}
