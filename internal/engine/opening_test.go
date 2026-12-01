package engine

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// openingGame returns a game whose toss winner chose to go first, so it sits in the opening step
// with both hands dealt and both players undecided.
func openingGame(t *testing.T, seed int64) *Game {
	t.Helper()
	g := setupGame(t, seed)
	if _, err := g.Apply(g.Actor(), "order:first"); err != nil {
		t.Fatal(err)
	}
	return g
}

// handIDs lists the card ids of cs in order.
func handIDs(cs []Card) []string {
	ids := make([]string, 0, len(cs))
	for _, c := range cs {
		ids = append(ids, c.ID)
	}
	return ids
}

func openingIDs(acts []Action) []string {
	var ids []string
	for _, a := range acts {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestOpeningBothKeepStartsTurnOne(t *testing.T) {
	g := openingGame(t, 1)
	first := g.Current()
	if g.Phase() != PhaseSetup {
		t.Fatalf("after order phase=%q, want setup", g.Phase())
	}
	hands := [2][]Card{slices.Clone(g.hands[0]), slices.Clone(g.hands[1])}
	for _, p := range []PlayerID{first, other(first)} {
		acts := g.LegalActions(p)
		if !slices.Equal(openingIDs(acts), []string{"redraw", "keep"}) {
			t.Fatalf("p%d legal %v", p, openingIDs(acts))
		}
		for _, a := range acts {
			if a.Type != ActionOpening {
				t.Fatalf("type %q", a.Type)
			}
		}
	}
	evs := mustApply(t, g, other(first), "keep")
	if len(evs) != 1 || evs[0].Type != EvOpeningChoice || evs[0].Player != other(first) || evs[0].Detail != "" || evs[0].Card != nil {
		t.Fatalf("first answer events %+v", evs)
	}
	if g.Phase() != PhaseSetup {
		t.Fatal("one answer must not start the turn")
	}
	evs = mustApply(t, g, first, "keep")
	if evs[0].Type != EvOpeningChoice || evs[1].Type != EvTurnStart || evs[1].Player != first {
		t.Fatalf("second answer events %+v", evs[:2])
	}
	if g.Turn() != 1 || g.Current() != first || g.Phase() != PhaseMain1 {
		t.Fatalf("turn=%d current=%d phase=%q", g.Turn(), g.Current(), g.Phase())
	}
	// The first player skips the turn-1 draw, so both kept hands are unchanged.
	for p := range 2 {
		if !slices.Equal(handIDs(g.hands[p]), handIDs(hands[p])) {
			t.Fatalf("p%d hand changed on keep", p)
		}
	}
	if g.View(0).Opening != nil {
		t.Fatal("opening view outside the step")
	}
}

func TestOpeningRedrawKeepsCounts(t *testing.T) {
	g := openingGame(t, 1)
	first := g.Current()
	sizes := func() [4]int {
		return [4]int{len(g.hands[0]), len(g.decks[0]), len(g.hands[1]), len(g.decks[1])}
	}
	before := sizes()
	all := func(p PlayerID) []string {
		var ids []string
		for _, c := range append(slices.Clone(g.hands[p]), g.decks[p]...) {
			ids = append(ids, c.ID)
		}
		slices.Sort(ids)
		return ids
	}
	cards := [2][]string{all(0), all(1)}
	oldHand := slices.Clone(g.hands[first])
	mustApply(t, g, first, "redraw")
	if sizes() != before {
		t.Fatal("a recorded answer must change nothing yet")
	}
	evs := mustApply(t, g, other(first), "redraw")
	// Both redrew; the turn-1 draw of the first player is skipped, so the sizes are the deal's.
	if g.Phase() != PhaseMain1 {
		t.Fatalf("phase=%q", g.Phase())
	}
	if sizes() != before {
		t.Fatalf("sizes %v, want %v", sizes(), before)
	}
	for p := PlayerID(0); p < 2; p++ {
		if !slices.Equal(all(p), cards[p]) {
			t.Fatalf("p%d lost or gained cards", p)
		}
	}
	if slices.EqualFunc(g.hands[first], oldHand, func(a, b Card) bool { return a.ID == b.ID }) {
		t.Fatal("redraw dealt the same hand (seed coincidence?)")
	}
	var redraws, shuffles, draws int
	for _, e := range evs {
		switch e.Type {
		case EvRedraw:
			redraws++
			if e.Card != nil || e.Detail != "" {
				t.Fatalf("redraw event carries data %+v", e)
			}
		case EvShuffle:
			shuffles++
		case EvDraw:
			draws++
		}
	}
	if redraws != 2 || shuffles != 2 || draws != 2*g.rules.StartHand {
		t.Fatalf("redraw=%d shuffle=%d draw=%d", redraws, shuffles, draws)
	}
}

// playOpening plays the opening answers in the given order and returns the game.
func playOpening(t *testing.T, seed int64, order []PlayerID, choice map[PlayerID]string) *Game {
	t.Helper()
	g := openingGame(t, seed)
	for _, p := range order {
		mustApply(t, g, p, choice[p])
	}
	return g
}

func TestOpeningResolvesFirstPlayerFirst(t *testing.T) {
	probe := openingGame(t, 1)
	first := probe.Current()
	second := other(first)
	choice := map[PlayerID]string{first: "redraw", second: "redraw"}
	a := playOpening(t, 1, []PlayerID{first, second}, choice)
	b := playOpening(t, 1, []PlayerID{second, first}, choice)
	for p := range 2 {
		if !slices.Equal(handIDs(a.hands[p]), handIDs(b.hands[p])) || !slices.Equal(handIDs(a.decks[p]), handIDs(b.decks[p])) {
			t.Fatalf("p%d: answer order changed the result", p)
		}
	}
	// The logs differ only in the order of the two opening_choice events.
	strip := func(log []Event) []Event {
		var out []Event
		for _, e := range log {
			if e.Type != EvOpeningChoice {
				e.Seq = 0
				out = append(out, e)
			}
		}
		return out
	}
	la, lb := strip(a.Log()), strip(b.Log())
	ja, _ := json.Marshal(la)
	jb, _ := json.Marshal(lb)
	if string(ja) != string(jb) {
		t.Fatal("logs differ beyond the opening_choice order")
	}
	var redrawers []PlayerID
	for _, e := range a.Log() {
		if e.Type == EvRedraw {
			redrawers = append(redrawers, e.Player)
		}
	}
	if !slices.Equal(redrawers, []PlayerID{first, second}) {
		t.Fatalf("resolution order %v, want first player first", redrawers)
	}
}

func TestOpeningChoiceHiddenUntilBoth(t *testing.T) {
	d0 := deckOf(30, 10, 10)
	for i := range d0 {
		d0[i].Name = "SECRET-" + d0[i].ID
	}
	g, err := New(DefaultRuleset(), [2][]Card{d0, deckOf(30, 10, 10)}, 1)
	if err != nil {
		t.Fatal(err)
	}
	// Seat 1 must not learn seat 0's cards: make seat 0 redraw and watch from seat 1.
	mustApply(t, g, g.Actor(), "order:first")
	start := len(g.Log())
	mustApply(t, g, 0, "redraw")
	v1 := g.View(1)
	if v1.Opening == nil || v1.Opening.Decided || !v1.Opening.OpponentDecided {
		t.Fatalf("seat 1 opening view %+v", v1.Opening)
	}
	v0 := g.View(0)
	if v0.Opening == nil || !v0.Opening.Decided || v0.Opening.OpponentDecided {
		t.Fatalf("seat 0 opening view %+v", v0.Opening)
	}
	b, err := json.Marshal(struct {
		V PlayerView
		E []Event
	}{v1, ViewEvents(g.Log()[start:], 1)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "SECRET-") {
		t.Fatalf("seat 1 learns seat 0's cards: %s", b)
	}
	for _, e := range ViewEvents(g.Log()[start:], 1) {
		if e.Type == EvRedraw || e.Detail != "" {
			t.Fatalf("seat 1 learns seat 0's choice: %+v", e)
		}
	}
	if !strings.Contains(string(b), `"opponent_decided":true`) {
		t.Fatalf("opening json %s", b)
	}
	mustApply(t, g, 1, "keep")
	b, err = json.Marshal(ViewEvents(g.Log()[start:], 1))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "SECRET-") {
		t.Fatal("seat 1 sees seat 0's redrawn cards")
	}
}

func TestOpeningActionsOnlyOnce(t *testing.T) {
	g := openingGame(t, 1)
	first := g.Current()
	mustApply(t, g, first, "keep")
	if g.LegalActions(first) != nil {
		t.Fatalf("decided player still has %v", openingIDs(g.LegalActions(first)))
	}
	n := len(g.Log())
	if _, err := g.Apply(first, "redraw"); !errors.Is(err, ErrNotYourTurn) {
		t.Fatalf("second answer err=%v", err)
	}
	if _, err := g.Apply(other(first), "end_turn"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("end_turn err=%v", err)
	}
	if _, err := g.Apply(other(first), "order:first"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("order err=%v", err)
	}
	if len(g.Log()) != n {
		t.Fatal("rejected answer changed the log")
	}
	mustApply(t, g, other(first), "redraw")
	for p := PlayerID(0); p < 2; p++ {
		for _, a := range g.LegalActions(p) {
			if a.Type == ActionOpening {
				t.Fatalf("p%d still has %s after the step", p, a.ID)
			}
		}
	}
}

func TestCanActBothDuringOpening(t *testing.T) {
	g := setupGame(t, 1)
	w := g.Current()
	if !g.CanAct(w) || g.CanAct(other(w)) {
		t.Fatal("order step: only the toss winner acts")
	}
	mustApply(t, g, w, "order:second")
	first := g.Current()
	if !g.CanAct(0) || !g.CanAct(1) {
		t.Fatal("both undecided players act in the opening step")
	}
	if g.Actor() != first {
		t.Fatalf("actor %d, want first player %d", g.Actor(), first)
	}
	if v := g.View(0); v.Actor != first {
		t.Fatalf("view actor %d", v.Actor)
	}
	mustApply(t, g, first, "keep")
	if g.CanAct(first) || !g.CanAct(other(first)) || g.Actor() != other(first) {
		t.Fatalf("after first answered: can %v/%v actor %d", g.CanAct(first), g.CanAct(other(first)), g.Actor())
	}
	mustApply(t, g, other(first), "keep")
	if !g.CanAct(first) || g.CanAct(other(first)) || g.Actor() != first {
		t.Fatal("turn 1: only the first player acts")
	}
}

func TestOpeningReplayDeterministic(t *testing.T) {
	type step struct {
		p  PlayerID
		id string
	}
	g := setupGame(t, 7)
	w := g.Current()
	steps := []step{{w, "order:second"}, {w, "redraw"}, {other(w), "redraw"}}
	for _, s := range steps {
		mustApply(t, g, s.p, s.id)
	}
	// Play a few turns past the opening so the RNG state after it matters too.
	for range 6 {
		p := g.Actor()
		acts := g.LegalActions(p)
		id := acts[len(acts)-1].ID
		mustApply(t, g, p, id)
		steps = append(steps, step{p, id})
	}
	r := setupGame(t, 7)
	for _, s := range steps {
		mustApply(t, r, s.p, s.id)
	}
	ja, _ := json.Marshal(g.Log())
	jb, _ := json.Marshal(r.Log())
	if string(ja) != string(jb) {
		t.Fatal("seed + action log does not replay")
	}
}
