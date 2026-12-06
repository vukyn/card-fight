package match

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// fakeTimer is one timer armed through Match.afterFunc; a test fires it by hand.
type fakeTimer struct {
	d       time.Duration
	f       func()
	stopped bool
}

func (t *fakeTimer) Stop() bool {
	was := !t.stopped
	t.stopped = true
	return was
}

// fakeClock replaces Match.afterFunc and Match.now so no test waits for a real timer.
type fakeClock struct {
	mu     sync.Mutex
	timers []*fakeTimer
	at     time.Time
}

func (c *fakeClock) install(m *Match) {
	c.at = time.UnixMilli(1_800_000_000_000)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = func() time.Time { return c.at }
	m.afterFunc = func(d time.Duration, f func()) stopper {
		c.mu.Lock()
		defer c.mu.Unlock()
		t := &fakeTimer{d: d, f: f}
		c.timers = append(c.timers, t)
		return t
	}
}

func (c *fakeClock) armed() []*fakeTimer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.timers)
}

var (
	ttWall   = engine.Card{ID: "wall", Name: "Wall", ATK: 0, DEF: 9, Faction: "dragon"}
	ttRaider = engine.Card{ID: "raider", Name: "Raider", ATK: 4, DEF: 1}
	ttTwig   = engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1}
)

// trapTimeoutMatch: seat 0 moves first and holds the shipped Ancient Oath and a Dragon wall;
// seat 1 holds a Raider. The human sits in humanSeat; the timers are fake.
func trapTimeoutMatch(t *testing.T, humanSeat engine.PlayerID) (*Match, *fakeClock) {
	t.Helper()
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 9
	rs.MaxHand = 12
	rs.DeckMin, rs.DeckMax = 14, 14
	pad := func(d []engine.Card) []engine.Card {
		for len(d) < rs.DeckMax {
			d = append(d, ttTwig)
		}
		return d
	}
	decks := [2][]engine.Card{pad([]engine.Card{pool["ancient_oath"], ttWall}), pad([]engine.Card{ttRaider})}
	has := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || !has(g, 0, "ancient_oath") || !has(g, 0, "wall") || !has(g, 1, "raider") {
			continue
		}
		m, err := New("m1", g, humanSeat, filepath.Join(t.TempDir(), "run"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { m.Close() })
		c := &fakeClock{}
		c.install(m)
		return m, c
	}
	t.Fatal("no seed deals the scenario")
	return nil, nil
}

func playCard(t *testing.T, m *Match, p engine.PlayerID, id, format string) {
	t.Helper()
	v, _ := m.View(p)
	i := slices.IndexFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == id })
	if i < 0 {
		t.Fatalf("%s not in seat %d hand", id, p)
	}
	mustPlay(t, m, p, strings.Replace(format, "%d", strconv.Itoa(i), 1))
}

// setTrapAndAttack: seat 0 sets its trap behind the wall and ends the turn; seat 1 summons
// the Raider and attacks the wall, which opens seat 0's trap window.
func setTrapAndAttack(t *testing.T, m *Match) {
	t.Helper()
	playCard(t, m, 0, "wall", "summon:%d:0:defense")
	playCard(t, m, 0, "ancient_oath", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	playCard(t, m, 1, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:0")
	assertTrapWindow(t, m, 0)
}

func assertTrapWindow(t *testing.T, m *Match, decider engine.PlayerID) {
	t.Helper()
	v, _ := m.View(decider)
	if v.Decision == nil || v.Decision.Window != "trap" || v.Decision.Decider != decider {
		t.Fatalf("no trap window open for seat %d: %+v", decider, v.Decision)
	}
}

func entryCount(m *Match) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.entries)
}

func liveTimers(c *fakeClock) []*fakeTimer {
	var out []*fakeTimer
	for _, tm := range c.armed() {
		if !tm.stopped {
			out = append(out, tm)
		}
	}
	return out
}

// TestTrapWindowAutoSkips: the human's trap window opens on the agent's attack; when its timer
// fires, the match plays choose:skip for the human with reason timeout and the attack resolves.
func TestTrapWindowAutoSkips(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	setTrapAndAttack(t, m)
	live := liveTimers(c)
	if len(live) != 1 {
		t.Fatalf("want one armed timer, got %d", len(live))
	}
	if live[0].d != TrapWindowTimeout || TrapWindowTimeout != 45*time.Second {
		t.Fatalf("timer duration %v, TrapWindowTimeout %v", live[0].d, TrapWindowTimeout)
	}
	if got, want := m.DecisionDeadline(0), c.at.Add(TrapWindowTimeout); !got.Equal(want) {
		t.Fatalf("DecisionDeadline = %v, want %v", got, want)
	}
	if !m.DecisionDeadline(1).IsZero() {
		t.Fatal("the agent seat has a deadline")
	}
	ch, unsub, _ := m.Subscribe()
	defer unsub()

	live[0].f()

	m.mu.Lock()
	es := slices.Clone(m.entries)
	m.mu.Unlock()
	i := slices.IndexFunc(es, func(e Entry) bool {
		return e.Type == engine.EvDecision && e.Player == 0 && e.Detail == "skip"
	})
	if i < 0 {
		t.Fatal("no skip answer in the entries")
	}
	if es[i].Reason != "timeout" {
		t.Fatalf("skip reason = %q, want timeout", es[i].Reason)
	}
	if !slices.ContainsFunc(es[i:], func(e Entry) bool { return e.Type == engine.EvAttack }) {
		t.Fatal("the attack did not resolve after the skip")
	}
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatalf("a decision is still open: %+v", v.Decision)
	}
	if !m.DecisionDeadline(0).IsZero() {
		t.Fatal("deadline kept after the window closed")
	}
	select {
	case u := <-ch:
		if u.Kind != "entries" || u.Entries[0].Reason != "timeout" {
			t.Fatalf("broadcast %+v", u)
		}
	default:
		t.Fatal("the timeout play was not broadcast")
	}
	b, err := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"reason":"timeout"`) {
		t.Fatal("log.jsonl lacks the timeout answer")
	}
	// Firing again is a stale timer: nothing changes.
	n := entryCount(m)
	live[0].f()
	if entryCount(m) != n {
		t.Fatal("a second fire played again")
	}
}

// TestTrapTimerDisarmedOnAnswer: once the human answers, the old timer is stopped, and a late
// fire plays nothing.
func TestTrapTimerDisarmedOnAnswer(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	setTrapAndAttack(t, m)
	timers := c.armed()
	if len(timers) != 1 {
		t.Fatalf("want one timer, got %d", len(timers))
	}
	mustPlay(t, m, 0, "choose:skip")
	if !timers[0].stopped {
		t.Fatal("the answer did not stop the timer")
	}
	if !m.DecisionDeadline(0).IsZero() {
		t.Fatal("deadline kept after the answer")
	}
	n := entryCount(m)
	timers[0].f()
	if entryCount(m) != n {
		t.Fatal("a stale timer played after the answer")
	}
}

// TestTrapTimerNotForAgent: a trap window the agent decides arms nothing.
func TestTrapTimerNotForAgent(t *testing.T) {
	m, c := trapTimeoutMatch(t, 1)
	setTrapAndAttack(t, m)
	if n := len(c.armed()); n != 0 {
		t.Fatalf("agent window armed %d timers", n)
	}
	if !m.DecisionDeadline(0).IsZero() || !m.DecisionDeadline(1).IsZero() {
		t.Fatal("a deadline without a human window")
	}
}

// TestTrapTimerStaleWindow: window 1 is answered, window 2 opens on a later attack; the first
// timer fires late and leaves window 2 open; window 2's own timer still skips it.
func TestTrapTimerStaleWindow(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	setTrapAndAttack(t, m)
	first := c.armed()[0]
	mustPlay(t, m, 0, "choose:skip")
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:0")
	assertTrapWindow(t, m, 0)
	live := liveTimers(c)
	if len(live) != 1 || live[0] == first {
		t.Fatalf("want one new armed timer, got %d", len(live))
	}
	n := entryCount(m)
	first.f()
	if entryCount(m) != n {
		t.Fatal("the stale timer played into window 2")
	}
	assertTrapWindow(t, m, 0)
	live[0].f()
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatal("window 2's timer did not skip it")
	}
}

// TestTrapTimerNotForOtherDecisions: an effect's decision for the human never times out.
// TestDecisionTimerPlainDecisionSkips (EFX-040): an effect's decision of the human is timed like
// a trap window; when the timer fires, the match answers skip with reason timeout.
func TestDecisionTimerPlainDecisionSkips(t *testing.T) {
	m := slimeMatch(t, 0, 0)
	c := &fakeClock{}
	c.install(m)
	killSlime(t, m)
	v, _ := m.View(0)
	if v.Decision == nil || v.Decision.Decider != 0 || v.Decision.Window != "" {
		t.Fatalf("want a plain decision for seat 0, got %+v", v.Decision)
	}
	live := liveTimers(c)
	if len(live) != 1 || live[0].d != DecisionTimeout || m.DecisionDeadline(0).IsZero() {
		t.Fatalf("timers %d, deadline %v", len(live), m.DecisionDeadline(0))
	}
	live[0].f()
	if d := lastAnswer(t, m, 0); d.Detail != "skip" || d.Reason != "timeout" {
		t.Fatalf("answer %+v, want skip with reason timeout", d)
	}
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatalf("a decision is still open: %+v", v.Decision)
	}
}

// noSkipFx is offerFx with a decision that has no Bỏ qua: two summon options.
type noSkipFx struct{ offerFx }

func (noSkipFx) ChoiceOptions(api engine.EffectAPI, owner engine.PlayerID, _ engine.Card, _ string) []engine.ChoiceOption {
	free := api.FreeSlots(owner)
	if len(free) == 0 {
		return nil
	}
	s := strconv.Itoa(free[0])
	return []engine.ChoiceOption{{ID: "attack:" + s, Label: "Token", LabelEN: "Token"}, {ID: "defense:" + s, Label: "Token (thủ)", LabelEN: "Token (thủ)"}}
}

// TestDecisionTimerNoSkipPicksFirst (EFX-040, owner decision 2026-11-28): a decision with no skip
// option answers its first option when the timer fires.
func TestDecisionTimerNoSkipPicksFirst(t *testing.T) {
	m := slimeMatchWith(t, 0, 0, noSkipFx{})
	c := &fakeClock{}
	c.install(m)
	killSlime(t, m)
	v, _ := m.View(0)
	if v.Decision == nil || len(v.Decision.Options) != 2 {
		t.Fatalf("want a two-option decision, got %+v", v.Decision)
	}
	first := v.Decision.Options[0].ID
	live := liveTimers(c)
	if len(live) != 1 {
		t.Fatalf("want one armed timer, got %d", len(live))
	}
	live[0].f()
	if d := lastAnswer(t, m, 0); d.Detail != first || d.Reason != "timeout" {
		t.Fatalf("answer %+v, want %s with reason timeout", d, first)
	}
}

// lastAnswer is the last decision answer seat p logged (a decision event that is not "open").
func lastAnswer(t *testing.T, m *Match, p engine.PlayerID) Entry {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.entries) - 1; i >= 0; i-- {
		if e := m.entries[i]; e.Type == engine.EvDecision && e.Player == p && e.Detail != "open" {
			return e
		}
	}
	t.Fatal("no decision answer logged")
	return Entry{}
}

func TestTimeoutAnswer(t *testing.T) {
	for _, c := range []struct {
		opts []engine.ChoiceOption
		want string
	}{
		{[]engine.ChoiceOption{{ID: "a"}, {ID: "skip"}}, "skip"},
		{[]engine.ChoiceOption{{ID: "b"}, {ID: "a"}}, "b"},
		{nil, ""},
	} {
		if got := timeoutAnswer(c.opts); got != c.want {
			t.Errorf("timeoutAnswer(%v) = %q, want %q", c.opts, got, c.want)
		}
	}
}

// TestTrapTimerDisarmedOnClose: closing the match stops the timer, and a late fire plays nothing.
func TestTrapTimerDisarmedOnClose(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	setTrapAndAttack(t, m)
	tm := c.armed()[0]
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if !tm.stopped {
		t.Fatal("Close did not stop the timer")
	}
	n := entryCount(m)
	tm.f()
	if entryCount(m) != n {
		t.Fatal("a timer played into a closed match")
	}
	if !m.DecisionDeadline(0).IsZero() {
		t.Fatal("deadline kept after Close")
	}
}

// TestTrapTimerWaitsForLock: a fire while another call holds the match lock waits for it,
// then skips the window.
func TestTrapTimerWaitsForLock(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	setTrapAndAttack(t, m)
	tm := c.armed()[0]
	m.mu.Lock()
	done := make(chan struct{})
	go func() { tm.f(); close(done) }()
	select {
	case <-done:
		m.mu.Unlock()
		t.Fatal("the fire ran while the lock was held")
	case <-time.After(50 * time.Millisecond):
	}
	m.mu.Unlock()
	<-done
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatal("the window is still open after the fire")
	}
}

// TestTrapTimerRealAfterFunc: the default timer is time.AfterFunc.
func TestTrapTimerRealAfterFunc(t *testing.T) {
	m := slimeMatch(t, 0, 0)
	if m.afterFunc == nil || m.now == nil {
		t.Fatal("New left the timer hooks unset")
	}
	s := m.afterFunc(time.Hour, func() {})
	if !s.Stop() {
		t.Fatal("default afterFunc returned a stopped timer")
	}
}

// TestTrapTimeoutLogsWriteError: the timeout answer has no caller, so a failed log.jsonl write
// is reported through the match logger with the match id and seat, never the MCP token.
func TestTrapTimeoutLogsWriteError(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	var buf strings.Builder
	var bufMu sync.Mutex
	m.mu.Lock()
	m.logger = slog.New(slog.NewTextHandler(lockedWriter{&bufMu, &buf}, nil))
	m.mu.Unlock()
	setTrapAndAttack(t, m)
	tm := c.armed()[0]
	m.mu.Lock()
	m.file.Close() // the timeout answer's write now fails
	m.mu.Unlock()
	tm.f()
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatal("the window is still open: the skip must apply even when the write fails")
	}
	bufMu.Lock()
	out := buf.String()
	bufMu.Unlock()
	for _, want := range []string{"log write", "match=m1", "seat=0"} {
		if !strings.Contains(out, want) {
			t.Fatalf("log output lacks %q: %s", want, out)
		}
	}
	if strings.Contains(out, m.MCPToken()) {
		t.Fatal("the log names the MCP token")
	}
}

type lockedWriter struct {
	mu *sync.Mutex
	b  *strings.Builder
}

func (w lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}
