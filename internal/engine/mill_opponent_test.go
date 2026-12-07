package engine

import (
	"errors"
	"testing"
)

// EFX-084: MillOpponent sends the top n of the opponent's deck to their graveyard, one public mill event
// each, a short deck milling what it holds; only in acting hooks, n 1-5.
func TestMillOpponent(t *testing.T) {
	g := setup(t)
	top := []Card{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "c", Name: "C"}}
	g.decks[1] = append(append([]Card{}, top...), Card{ID: "d", Name: "D"})
	api := effectAPI{g: g, hook: hookSummoned, owner: 0, slot: -1, trigger: TriggerSummoned}
	start := len(g.log)
	n, err := api.MillOpponent(3)
	if err != nil || n != 3 || len(g.decks[1]) != 1 || g.decks[1][0].ID != "d" {
		t.Fatalf("milled %d err %v deck %v", n, err, g.decks[1])
	}
	if len(g.discard[1]) != 3 || g.discard[1][0].ID != "a" || g.discard[1][2].ID != "c" {
		t.Fatalf("graveyard %v, want a b c in order", g.discard[1])
	}
	mills := 0
	for _, e := range g.log[start:] {
		if e.Type == EvMill {
			if e.Player != 1 || e.Card == nil {
				t.Fatalf("mill event %+v, want player 1 with the card", e)
			}
			mills++
		}
	}
	if mills != 3 {
		t.Fatalf("%d mill events, want 3", mills)
	}
	// A short deck mills what it holds and never loses.
	if n, err := api.MillOpponent(5); err != nil || n != 1 || len(g.decks[1]) != 0 || g.over {
		t.Fatalf("short deck: milled %d err %v over %v", n, err, g.over)
	}
	if n, err := api.MillOpponent(2); err != nil || n != 0 {
		t.Fatalf("empty deck: milled %d err %v", n, err)
	}
	// Refused in a read-only hook and for n out of range; nothing moves.
	g.decks[1] = []Card{{ID: "e", Name: "E"}}
	if _, err := (effectAPI{g: g, hook: hookGate, owner: 0, slot: -1}).MillOpponent(1); !errors.Is(err, ErrBadMillOpponent) || len(g.decks[1]) != 1 {
		t.Fatalf("read-only hook: err %v deck %v", err, g.decks[1])
	}
	if _, err := api.MillOpponent(6); !errors.Is(err, ErrBadMillOpponent) || len(g.decks[1]) != 1 {
		t.Fatalf("n 6: err %v", err)
	}
}
