package engine

import "testing"

// oppDrawFake answers every opp_effect window with a fixed result.
type oppDrawFake struct {
	*windowChainFake
	res ChainTrapResult
}

func (f *oppDrawFake) OnTriggerChain(EffectAPI, PlayerID, Card, LinkInfo) ChainTrapResult {
	return f.res
}

// oppDrawGame sets an attack by seat 0 whose chain trap (seat 0's) answers seat 1's fired trap.
func oppDrawGame(t *testing.T, res ChainTrapResult, deck int) (*Game, []Event) {
	t.Helper()
	g, tf := trapGame(t, true, -3)
	tf.handled["seal"] = true
	g.effects = &oppDrawFake{windowChainFake: &windowChainFake{trapFake: tf}, res: res}
	g.setField(1)
	setChainTrap(g, 0, 0, chainTrap("seal"))
	g.decks = [2][]Card{{}, nil}
	for range deck {
		g.decks[0] = append(g.decks[0], Card{ID: "d0"})
		g.decks[1] = append(g.decks[1], Card{ID: "d1"})
	}
	g.hands = [2][]Card{nil, nil}
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 1, "choose:trap:0")
	return g, mustApply(t, g, 0, "choose:trap:0")
}

func drawsFor(evs []Event, p PlayerID) int {
	n := 0
	for _, e := range eventsOf(evs, EvDraw) {
		if e.Player == p {
			n++
		}
	}
	return n
}

// TestOppDrawAfterNegate: OppDraw goes to the opponent of the trap's owner, alongside the negate.
func TestOppDrawAfterNegate(t *testing.T) {
	g, evs := oppDrawGame(t, ChainTrapResult{Negate: true, OppDraw: 1}, 5)
	if len(g.hands[1]) != 1 || len(g.hands[0]) != 0 || len(g.decks[1]) != 4 {
		t.Fatalf("hands %d/%d, deck 1 %d", len(g.hands[0]), len(g.hands[1]), len(g.decks[1]))
	}
	if drawsFor(evs, 1) != 1 {
		t.Fatalf("draw events %+v", eventsOf(evs, EvDraw))
	}
	if neg := eventsOf(evs, EvNegate); len(neg) != 1 {
		t.Fatalf("negate events %+v", neg)
	}
	// The log reads negate first, then the opponent's draw.
	negAt, drawAt := -1, -1
	for i, e := range evs {
		if e.Type == EvNegate && negAt < 0 {
			negAt = i
		}
		if e.Type == EvDraw && e.Player == 1 && drawAt < 0 {
			drawAt = i
		}
	}
	if negAt < 0 || drawAt < negAt {
		t.Fatalf("negate at %d, draw at %d: the draw must follow the negate", negAt, drawAt)
	}
}

// TestOppDrawCappedAndEmptyDeck: more than 2 counts as 2; a draw from an empty deck loses the
// drawing player the game (RUL-032), after the cards that were there (2 asked, 1 left: 1 drawn, then the loss).
func TestOppDrawCappedAndEmptyDeck(t *testing.T) {
	g, _ := oppDrawGame(t, ChainTrapResult{OppDraw: 5}, 5)
	if len(g.hands[1]) != 2 {
		t.Fatalf("hand %d, want the cap of 2", len(g.hands[1]))
	}
	g, evs := oppDrawGame(t, ChainTrapResult{Negate: true, OppDraw: 1}, 0)
	if w, over := g.Winner(); len(g.hands[1]) != 0 || !over || w != 0 || len(eventsOf(evs, EvDraw)) != 0 {
		t.Fatalf("hand %d winner %v over %v", len(g.hands[1]), w, over)
	}
	g, _ = oppDrawGame(t, ChainTrapResult{OppDraw: 2}, 1)
	if w, over := g.Winner(); len(g.hands[1]) != 1 || !over || w != 0 {
		t.Fatalf("partial draw: hand %d winner %v over %v, want 1 drawn then a loss", len(g.hands[1]), w, over)
	}
}
