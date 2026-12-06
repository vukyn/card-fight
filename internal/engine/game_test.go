package engine

import (
	"errors"
	"reflect"
	"testing"
)

func newDefault(t *testing.T, seed int64) *Game {
	t.Helper()
	g, err := New(DefaultRuleset(), [2][]Card{deckOf(30, 10, 10), deckOf(30, 10, 10)}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return started(t, g)
}

func TestOrderDealsStartingHands(t *testing.T) {
	g := newDefault(t, 1)
	for p := 0; p < 2; p++ {
		if len(g.hands[p]) != 4 || len(g.decks[p]) != 26 || g.hp[p] != 30 {
			t.Fatalf("p%d hand=%d deck=%d hp=%d", p, len(g.hands[p]), len(g.decks[p]), g.hp[p])
		}
	}
	if g.Turn() != 1 {
		t.Fatalf("turn=%d", g.Turn())
	}
}

// TestDefaultStartHandIsFour: the default ruleset deals 4 cards each, and nobody has drawn
// yet on turn 1 (the first player skips the Draw step), so every hand holds exactly 4.
func TestDefaultStartHandIsFour(t *testing.T) {
	if got := DefaultRuleset().StartHand; got != 4 {
		t.Fatalf("StartHand=%d", got)
	}
	g := newDefault(t, 7)
	for p := 0; p < 2; p++ {
		if len(g.hands[p]) != 4 || len(g.decks[p]) != 26 {
			t.Fatalf("p%d hand=%d deck=%d", p, len(g.hands[p]), len(g.decks[p]))
		}
	}
}

func TestNewSameSeedSameGame(t *testing.T) {
	a, b := newDefault(t, 42), newDefault(t, 42)
	if !reflect.DeepEqual(a.Log(), b.Log()) {
		t.Fatal("logs differ")
	}
}

// TestNewDeckSizeRange (RUL-033): each seat's deck holds DeckMin (20) to DeckMax (30) cards; the
// two seats may differ.
func TestNewDeckSizeRange(t *testing.T) {
	r := DefaultRuleset()
	if r.DeckMin != 20 || r.DeckMax != 30 {
		t.Fatalf("ruleset deck range %d-%d", r.DeckMin, r.DeckMax)
	}
	for _, n := range [][2]int{{20, 30}, {30, 20}, {20, 20}, {25, 30}} {
		if _, err := New(r, [2][]Card{deckOf(n[0], 1, 1), deckOf(n[1], 1, 1)}, 1); err != nil {
			t.Fatalf("decks %v: %v", n, err)
		}
	}
	for _, n := range [][2]int{{19, 30}, {30, 31}, {0, 20}} {
		if _, err := New(r, [2][]Card{deckOf(n[0], 1, 1), deckOf(n[1], 1, 1)}, 1); !errors.Is(err, ErrBadDeck) {
			t.Fatalf("decks %v: err=%v", n, err)
		}
	}
}

func TestNewRejectsStatOutOfRange(t *testing.T) {
	_, err := New(DefaultRuleset(), [2][]Card{deckOf(30, 100, 1), deckOf(30, 1, 1)}, 1)
	if !errors.Is(err, ErrBadDeck) {
		t.Fatalf("err=%v", err)
	}
}

func TestNewHonorsRuleset(t *testing.T) {
	r := Ruleset{StartHP: 1, StartHand: 2, MaxField: 3, DeckMin: 5, DeckMax: 5}
	g, err := New(r, [2][]Card{deckOf(5, 1, 1), deckOf(5, 1, 1)}, 3)
	if err != nil {
		t.Fatal(err)
	}
	started(t, g)
	if g.hp[0] != 1 || len(g.hands[1]) != 2 || len(g.decks[0]) != 3 {
		t.Fatal("ruleset ignored")
	}
}

func TestFirstPlayerNoDrawTurn1(t *testing.T) {
	g := newDefault(t, 7)
	var first, draws, seq int
	var turnStart *Event
	for i, e := range g.Log() {
		if e.Seq != i+1 {
			t.Fatalf("seq %d at %d", e.Seq, i)
		}
		seq = e.Seq
		switch e.Type {
		case "first_player":
			first++
		case "draw":
			draws++
		case "turn_start":
			e := e
			turnStart = &e
		}
	}
	if first != 1 || draws != 8 || seq == 0 {
		t.Fatalf("first=%d draws=%d", first, draws)
	}
	if turnStart == nil || turnStart.Player != g.Current() {
		t.Fatal("bad turn_start")
	}
	if len(g.hands[g.Current()]) != 4 {
		t.Fatal("first player drew turn 1")
	}
}
