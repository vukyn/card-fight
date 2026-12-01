// Package enginetest holds test helpers for packages that build engine games.
package enginetest

import (
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// Start plays order:first for the coin-toss winner of a game fresh from engine.New, then keep
// for both players in the opening step (RUL-027), so the game is dealt and in turn 1 with the
// toss winner as first player and the hands the deal gave.
func Start(tb testing.TB, g *engine.Game) *engine.Game {
	tb.Helper()
	if _, err := g.Apply(g.Actor(), "order:first"); err != nil {
		tb.Fatal(err)
	}
	first := g.Current()
	for _, p := range []engine.PlayerID{first, 1 - first} {
		if _, err := g.Apply(p, "keep"); err != nil {
			tb.Fatal(err)
		}
	}
	return g
}
