package engine

import (
	"fmt"
	"testing"
)

func deckOf(n int, atk, def int) []Card {
	d := make([]Card, n)
	for i := range d {
		d[i] = Card{ID: fmt.Sprintf("c%d", i), Name: fmt.Sprintf("Card %d", i), ATK: atk, DEF: def}
	}
	return d
}

// started plays order:first for the toss winner, then keep for both players (RUL-027), so the
// game is dealt and in turn 1 with the same first player and hands a seed gave before the setup
// phase existed.
func started(t *testing.T, g *Game) *Game {
	t.Helper()
	if _, err := g.Apply(g.Actor(), "order:first"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []PlayerID{g.Current(), other(g.Current())} {
		if _, err := g.Apply(p, "keep"); err != nil {
			t.Fatal(err)
		}
	}
	return g
}
