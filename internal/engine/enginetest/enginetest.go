// Package enginetest holds test helpers for packages that build engine games.
package enginetest

import (
	"errors"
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

// SkipEmptyChainWindows answers choose:skip, for whichever seat decides, while the open decision
// is a chain or third-summon window (EFX-078) that offers only skip, and returns the events of
// those answers. In play both seats answer such a window at once (RUL-030: it opens on every
// opponent link while the answerer holds a card), so a test driving a game by hand calls this
// after each action to play the same.
// A window with any other option is left open.
func SkipEmptyChainWindows(tb testing.TB, g *engine.Game) []engine.Event {
	tb.Helper()
	evts, err := SkipEmptyChainWindowsErr(g)
	if err != nil {
		tb.Fatal(err)
	}
	return evts
}

// SkipEmptyChainWindowsErr is SkipEmptyChainWindows for a caller without a testing.TB.
func SkipEmptyChainWindowsErr(g *engine.Game) ([]engine.Event, error) {
	var out []engine.Event
	for range 64 {
		var d *engine.Decision
		for _, p := range []engine.PlayerID{0, 1} {
			if v := g.View(p).Decision; v != nil && v.Decider == p {
				d = v
			}
		}
		if d == nil || (d.Window != engine.ChainWindow && d.Window != engine.ThirdSummonWindow) || len(d.Options) != 1 || d.Options[0].ID != "skip" {
			return out, nil
		}
		evts, err := g.Apply(d.Decider, "choose:skip")
		if err != nil {
			return out, err
		}
		out = append(out, evts...)
	}
	return out, errors.New("enginetest: chain windows kept opening")
}
