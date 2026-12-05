package engine

import "testing"

// RUL-032: every draw from an empty deck loses the drawing player the game, not only the Draw
// phase draw. A partial draw (2 asked, 1 left) draws the card that is there, then loses.

func TestEffectAPIPartialDrawLoses(t *testing.T) {
	g := setup(t)
	g.decks[1] = []Card{{ID: "last", Name: "Last"}}
	api := effectAPI{g: g, hook: hookActivate, owner: 0, slot: -1}
	if n := api.Draw(1, 2); n != 1 {
		t.Fatalf("drew %d, want 1", n)
	}
	if w, over := g.Winner(); !over || w != 0 {
		t.Fatalf("winner %v over %v, want seat 0", w, over)
	}
	if last := g.Log()[len(g.Log())-1]; last.Type != EvGameOver || last.Detail != "deck_out" {
		t.Fatalf("last event %+v", last)
	}
}

// TestEffectAPIDrawStopsAfterLoss: once the game is over, a later draw in the same script does
// nothing (the first player to draw from an empty deck loses; the other is never asked).
func TestEffectAPIDrawStopsAfterLoss(t *testing.T) {
	g := setup(t)
	g.decks[0], g.decks[1] = nil, nil
	api := effectAPI{g: g, hook: hookActivate, owner: 0, slot: -1}
	api.Draw(0, 1)
	api.Draw(1, 1)
	if w, over := g.Winner(); !over || w != 1 {
		t.Fatalf("winner %v over %v, want seat 1 (seat 0 drew first)", w, over)
	}
	if n := len(eventsOf(g.Log(), EvGameOver)); n != 1 {
		t.Fatalf("%d game_over events, want 1", n)
	}
}

func TestTrapDrawFromEmptyDeckLoses(t *testing.T) {
	g, _ := trapRecallGame(t, RecallHand, 2)
	g.decks[1] = []Card{{ID: "o1", Name: "O1"}}
	hand := len(g.hands[1])
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	if w, over := g.Winner(); !over || w != 0 || len(g.hands[1]) != hand+1 {
		t.Fatalf("winner %v over %v hand %d, want 1 drawn then seat 1 loses", w, over, len(g.hands[1])-hand)
	}
}
