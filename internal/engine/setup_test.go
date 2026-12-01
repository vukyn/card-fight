package engine

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// setupGame returns a game straight from New, still in the setup phase.
func setupGame(t *testing.T, seed int64) *Game {
	t.Helper()
	g, err := New(DefaultRuleset(), [2][]Card{deckOf(30, 10, 10), deckOf(30, 10, 10)}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestNewStopsInSetup(t *testing.T) {
	g := setupGame(t, 1)
	if g.Phase() != PhaseSetup || g.Turn() != 0 {
		t.Fatalf("phase=%q turn=%d", g.Phase(), g.Turn())
	}
	for p := 0; p < 2; p++ {
		if len(g.hands[p]) != 0 || len(g.decks[p]) != 30 {
			t.Fatalf("p%d hand=%d deck=%d", p, len(g.hands[p]), len(g.decks[p]))
		}
	}
	if g.Current() != g.Actor() {
		t.Fatal("the toss winner must be the actor")
	}
}

func TestNewSetupEventOrder(t *testing.T) {
	g := setupGame(t, 1)
	w := g.Current()
	type ev struct {
		typ    EventType
		player PlayerID
		detail string
	}
	want := []ev{
		{EvGameStart, w, ""},
		{EvShuffle, 0, ""},
		{EvShuffle, 1, ""},
		{EvCoinToss, w, ""},
		{EvPhaseStart, w, "setup"},
	}
	log := g.Log()
	if len(log) != len(want) {
		t.Fatalf("log=%+v", log)
	}
	for i, e := range log {
		if e.Type != want[i].typ || e.Player != want[i].player || e.Detail != want[i].detail || e.Card != nil || e.Turn != 0 {
			t.Fatalf("event %d = %+v, want %+v", i, e, want[i])
		}
	}
}

func TestSetupLegalOnlyWinner(t *testing.T) {
	g := setupGame(t, 1)
	w := g.Current()
	var ids []string
	for _, a := range g.LegalActions(w) {
		if a.Type != ActOrder {
			t.Fatalf("type %q", a.Type)
		}
		ids = append(ids, a.ID)
	}
	if !slices.Equal(ids, []string{"order:first", "order:second"}) {
		t.Fatalf("ids=%v", ids)
	}
	if g.LegalActions(other(w)) != nil {
		t.Fatal("loser has actions")
	}
}

func TestSetupRejectsOtherActions(t *testing.T) {
	g := setupGame(t, 1)
	w := g.Current()
	n := len(g.Log())
	if _, err := g.Apply(w, "end_turn"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("end_turn err=%v", err)
	}
	if _, err := g.Apply(other(w), "order:first"); !errors.Is(err, ErrNotYourTurn) {
		t.Fatalf("loser err=%v", err)
	}
	if len(g.Log()) != n || g.Phase() != PhaseSetup {
		t.Fatal("state changed")
	}
}

func TestOrderFirst(t *testing.T) {
	g := setupGame(t, 1)
	w := g.Current()
	n := len(g.Log())
	if _, err := g.Apply(w, "order:first"); err != nil {
		t.Fatal(err)
	}
	// The deal opens the opening step (RUL-027); turn 1 starts once both kept.
	if g.Current() != w || g.Turn() != 1 || g.Phase() != PhaseSetup || !g.opening {
		t.Fatalf("current=%d turn=%d phase=%q opening=%v", g.Current(), g.Turn(), g.Phase(), g.opening)
	}
	if len(g.hands[0]) != 4 || len(g.hands[1]) != 4 {
		t.Fatalf("hands %d/%d", len(g.hands[0]), len(g.hands[1]))
	}
	evs := g.Log()[n:]
	if evs[0].Type != EvOrder || evs[0].Player != w || evs[0].Detail != "first" {
		t.Fatalf("order event %+v", evs[0])
	}
	if evs[1].Type != EvFirstPlayer || evs[1].Player != w {
		t.Fatalf("first_player %+v", evs[1])
	}
	var drawers []PlayerID
	for _, e := range evs[2:10] {
		if e.Type != EvDraw {
			t.Fatalf("want draw, got %+v", e)
		}
		drawers = append(drawers, e.Player)
	}
	if !slices.Equal(drawers, []PlayerID{w, other(w), w, other(w), w, other(w), w, other(w)}) {
		t.Fatalf("deal order %v", drawers)
	}
	if len(evs) != 10 {
		t.Fatalf("order emitted %d events, want 10 (no turn_start before the opening step)", len(evs))
	}
	mustApply(t, g, w, "keep")
	evs = mustApply(t, g, other(w), "keep")
	if evs[1].Type != EvTurnStart || evs[1].Player != w {
		t.Fatalf("turn_start %+v", evs[1])
	}
	if g.Phase() != PhaseMain1 {
		t.Fatalf("phase=%q", g.Phase())
	}
}

func TestOrderSecond(t *testing.T) {
	g := setupGame(t, 1)
	w := g.Current()
	if _, err := g.Apply(w, "order:second"); err != nil {
		t.Fatal(err)
	}
	mustApply(t, g, 0, "keep")
	mustApply(t, g, 1, "keep")
	if g.Current() != other(w) || g.Turn() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("current=%d turn=%d phase=%q", g.Current(), g.Turn(), g.Phase())
	}
	if len(g.hands[other(w)]) != 4 || len(g.hands[w]) != 4 {
		t.Fatalf("hands %d/%d", len(g.hands[0]), len(g.hands[1]))
	}
}

func TestTossWinnerIsOldFirstPlayer(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		r := rand.New(rand.NewPCG(uint64(seed), uint64(seed)^0x9e3779b97f4a7c15))
		for range 2 {
			r.Shuffle(30, func(i, j int) {})
		}
		want := PlayerID(r.IntN(2))
		if got := setupGame(t, seed).Current(); got != want {
			t.Fatalf("seed %d: winner %d, want %d", seed, got, want)
		}
	}
}

func TestSetupViewHidesNothingSecret(t *testing.T) {
	d0 := deckOf(30, 10, 10)
	for i := range d0 {
		d0[i].Name = "SECRET-" + d0[i].ID
	}
	g, err := New(DefaultRuleset(), [2][]Card{d0, deckOf(30, 10, 10)}, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(struct {
		V PlayerView
		E []Event
	}{g.View(1), ViewEvents(g.Log(), 1)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "SECRET-") {
		t.Fatal("setup leaks seat 0's deck")
	}
}
