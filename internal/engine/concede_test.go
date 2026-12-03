package engine

import (
	"errors"
	"testing"
)

// RUL-023: either seat concedes at any time after the coin toss's order choice, through Apply.

func TestConcedeOnOwnTurnEndsTheGame(t *testing.T) {
	g := setup(t)
	if !g.CanConcede(0) || !g.View(0).CanConcede {
		t.Fatal("seat 0 cannot concede in main1")
	}
	evs := mustApply(t, g, 0, ActionConcede)
	w, over := g.Winner()
	if !over || w != 1 {
		t.Fatalf("over %v winner %d", over, w)
	}
	if got := typesOf(evs); len(got) != 2 || got[0] != "concede" || got[1] != "game_over(concede)" {
		t.Fatalf("events %v", got)
	}
	if evs[0].Player != 0 || evs[1].Player != 1 {
		t.Fatalf("players %d/%d", evs[0].Player, evs[1].Player)
	}
	if g.CanConcede(0) || g.CanConcede(1) || g.View(1).CanConcede {
		t.Fatal("a finished game still offers concede")
	}
	if _, err := g.Apply(1, ActionConcede); !errors.Is(err, ErrGameOver) {
		t.Fatalf("concede after game over: %v", err)
	}
}

func TestConcedeOnOpponentsTurn(t *testing.T) {
	g := setup(t) // seat 0's turn
	mustApply(t, g, 1, ActionConcede)
	if w, over := g.Winner(); !over || w != 0 {
		t.Fatalf("over %v winner %d", over, w)
	}
}

func TestConcedeNotInLegalActions(t *testing.T) {
	g := setup(t)
	for _, p := range []PlayerID{0, 1} {
		for _, a := range g.LegalActions(p) {
			if a.ID == ActionConcede {
				t.Fatalf("seat %d lists concede in LegalActions", p)
			}
		}
	}
}

func TestConcedeWhileDecisionOpen(t *testing.T) {
	g := setup(t)
	g.decision = &Decision{Decider: 1, Options: []ChoiceOption{{ID: "skip", Label: "Bỏ qua"}}}
	mustApply(t, g, 0, ActionConcede)
	if w, over := g.Winner(); !over || w != 1 || g.decision != nil {
		t.Fatalf("over %v winner %d decision %+v", over, w, g.decision)
	}
}

func TestConcedeRefusedBeforeOrderChosen(t *testing.T) {
	g := tossed(t) // stops at the coin toss's order choice
	for _, p := range []PlayerID{0, 1} {
		if g.CanConcede(p) || g.View(p).CanConcede {
			t.Fatalf("seat %d can concede during the order choice", p)
		}
		if _, err := g.Apply(p, ActionConcede); !errors.Is(err, ErrIllegalAction) {
			t.Fatalf("seat %d concede during the order choice: %v", p, err)
		}
	}
}

func TestConcedeDuringOpeningStep(t *testing.T) {
	g := tossed(t)
	w := g.Actor()
	mustApply(t, g, w, "order:first")
	if !g.opening {
		t.Fatal("not in the opening step")
	}
	mustApply(t, g, other(w), ActionConcede)
	if win, over := g.Winner(); !over || win != w || g.opening {
		t.Fatalf("over %v winner %d opening %v", over, win, g.opening)
	}
	if g.View(0).Opening != nil {
		t.Fatal("view still shows the opening step")
	}
}

// tossed is a fresh game stopped at the coin toss's order choice.
func tossed(t *testing.T) *Game {
	t.Helper()
	g, err := New(DefaultRuleset(), [2][]Card{deckOf(30, 10, 10), deckOf(30, 10, 10)}, 1)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
