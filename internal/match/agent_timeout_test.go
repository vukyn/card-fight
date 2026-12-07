package match

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// agentLimit is the per-turn limit the agent clock tests use.
const agentLimit = 30 * time.Second

// agentClockMatch builds a match with the shipped effects whose seat 0 moves first and passes
// ok; the human sits in humanSeat and the timers are fake.
func agentClockMatch(t *testing.T, rs engine.Ruleset, decks [2][]engine.Card, humanSeat engine.PlayerID, ok func(*engine.Game) bool) (*Match, *fakeClock) {
	t.Helper()
	_, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, decks, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || (ok != nil && !ok(g)) {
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

// fire runs a fake timer as the runtime would: once fired it is no longer live.
func fire(tm *fakeTimer) {
	tm.stopped = true
	tm.f()
}

// agentTimers is every live timer armed with the agent limit.
func agentTimers(c *fakeClock) []*fakeTimer {
	var out []*fakeTimer
	for _, tm := range liveTimers(c) {
		if tm.d == agentLimit {
			out = append(out, tm)
		}
	}
	return out
}

// oneAgentTimer returns the single live agent timer, failing otherwise.
func oneAgentTimer(t *testing.T, c *fakeClock) *fakeTimer {
	t.Helper()
	live := agentTimers(c)
	if len(live) != 1 {
		t.Fatalf("want one live agent timer, got %d", len(live))
	}
	return live[0]
}

func entriesOf(m *Match) []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.entries)
}

func current(m *Match) (engine.PlayerID, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.g.Current(), m.g.Turn()
}

// assertTimeoutEntry finds the entry of seat p with type typ and detail detail (any detail when
// empty) at or after index from, checks its reason is timeout and that log.jsonl holds it, and
// returns its index.
func assertTimeoutEntry(t *testing.T, m *Match, from int, p engine.PlayerID, typ engine.EventType, detail string) int {
	t.Helper()
	es := entriesOf(m)
	i := slices.IndexFunc(es[from:], func(e Entry) bool {
		return e.Type == typ && e.Player == p && (detail == "" || e.Detail == detail)
	})
	if i < 0 {
		t.Fatalf("no %s %q entry of seat %d after %d", typ, detail, p, from)
	}
	i += from
	if es[i].Reason != "timeout" {
		t.Fatalf("%s reason = %q, want timeout", typ, es[i].Reason)
	}
	b, err := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) <= i || !strings.Contains(lines[i], `"reason":"timeout"`) || !strings.Contains(lines[i], `"type":"`+string(typ)+`"`) {
		t.Fatalf("log.jsonl line %d lacks the timeout %s", i, typ)
	}
	return i
}

func twigDecks(rs engine.Ruleset, extra0, extra1 []engine.Card) [2][]engine.Card {
	pad := func(d []engine.Card) []engine.Card {
		for len(d) < rs.DeckMax {
			d = append(d, ttTwig)
		}
		return d
	}
	return [2][]engine.Card{pad(extra0), pad(extra1)}
}

func bigHandRules() engine.Ruleset {
	rs := engine.DefaultRuleset()
	rs.StartHand = 9
	rs.MaxHand = 12
	rs.DeckMin, rs.DeckMax = 14, 14
	return rs
}

// TestAgentTurnTimeoutEndsTurn: the agent's turn clock starts with its turn; on expiry the match
// plays end_turn for it with reason timeout, and the human's turn begins.
func TestAgentTurnTimeoutEndsTurn(t *testing.T) {
	rs := bigHandRules()
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m.SetAgentTurnTimeout(agentLimit)
	tm := oneAgentTimer(t, c)
	n := entryCount(m)

	fire(tm)

	assertTimeoutEntry(t, m, n, 0, engine.EvEndTurn, "")
	if p, turn := current(m); p != 1 || turn != 2 {
		t.Fatalf("after the timeout: current %d turn %d", p, turn)
	}
	if len(agentTimers(c)) != 0 {
		t.Fatal("an agent timer is live in the human's turn")
	}
}

// TestAgentTurnTimeoutAnswersOpenDecision: the agent's own decision is open at expiry; the match
// answers it (skip) and then ends the expired turn, both with reason timeout.
func TestAgentTurnTimeoutAnswersOpenDecision(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	rs := bigHandRules()
	// The revealed cards become option cards, which must be real pool cards, so the deck is padded
	// with a shipped card instead of the fake filler.
	decks := twigDecks(rs, []engine.Card{pool["fortune_reading"]}, nil)
	for i := 1; i < len(decks[0]); i++ {
		decks[0][i] = pool["shadow_assassin"]
	}
	m, c := agentClockMatch(t, rs, decks, 1, func(g *engine.Game) bool {
		return slices.ContainsFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "fortune_reading" })
	})
	m.SetAgentTurnTimeout(agentLimit)
	tm := oneAgentTimer(t, c)
	playCard(t, m, 0, "fortune_reading", "cast:%d")
	// The human holds a hand, so the cast opens its chain window first (RUL-030); it offers only
	// skip, so the match answers it inside the cast.
	assertHumanWindowAutoSkipped(t, m, 1)
	if v, _ := m.View(0); v.Decision == nil || v.Decision.Decider != 0 {
		t.Fatalf("no agent decision open: %+v", v.Decision)
	}
	n := entryCount(m)

	fire(tm)

	i := assertTimeoutEntry(t, m, n, 0, engine.EvDecision, "skip")
	assertTimeoutEntry(t, m, i+1, 0, engine.EvEndTurn, "")
	if p, _ := current(m); p != 1 {
		t.Fatalf("the expired turn did not end: current %d", p)
	}
}

// TestAgentTurnClockDoesNotReset: actions at 10 s and 20 s keep the one timer armed at the turn
// start, so it fires 30 s after the turn began.
func TestAgentTurnClockDoesNotReset(t *testing.T) {
	rs := bigHandRules()
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m.SetAgentTurnTimeout(agentLimit)
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "end_turn")
	armed := len(c.armed())
	tm := oneAgentTimer(t, c)
	armedAt := c.at
	c.at = armedAt.Add(10 * time.Second)
	mustPlay(t, m, 0, "to_battle")
	c.at = armedAt.Add(20 * time.Second)
	mustPlay(t, m, 0, "end_battle")
	if len(c.armed()) != armed || oneAgentTimer(t, c) != tm || tm.d != agentLimit {
		t.Fatalf("an action re-armed the clock: %d timers armed, want %d", len(c.armed()), armed)
	}
	c.at = armedAt.Add(agentLimit)
	n := entryCount(m)
	fire(tm)
	assertTimeoutEntry(t, m, n, 0, engine.EvEndTurn, "")
}

// TestAgentTurnExpiredWhileHumanWindowOpen: the agent's turn expires while the human's trap
// window is open, so nothing is played; once the human's own timer answers the window, the
// expired turn is ended for the agent at once.
func TestAgentTurnExpiredWhileHumanWindowOpen(t *testing.T) {
	m, c := trapTimeoutMatch(t, 0)
	m.SetAgentTurnTimeout(agentLimit)
	if len(c.armed()) != 0 {
		t.Fatal("a timer armed in the human's turn")
	}
	playCard(t, m, 0, "wall", "summon:%d:0:defense")
	playCard(t, m, 0, "ancient_oath", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	agentTm := oneAgentTimer(t, c)
	playCard(t, m, 1, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:0")
	assertTrapWindow(t, m, 0)
	var humanTm *fakeTimer
	for _, tm := range liveTimers(c) {
		if tm.d == DecisionTimeout {
			humanTm = tm
		}
	}
	if humanTm == nil {
		t.Fatal("the human window armed no timer")
	}
	n := entryCount(m)

	fire(agentTm)

	if entryCount(m) != n {
		t.Fatal("the expiry played while the human window was open")
	}
	assertTrapWindow(t, m, 0)

	fire(humanTm)

	i := assertTimeoutEntry(t, m, n, 0, engine.EvDecision, "skip")
	assertTimeoutEntry(t, m, i+1, 1, engine.EvEndTurn, "")
	if p, _ := current(m); p != 0 {
		t.Fatalf("the expired agent turn did not end: current %d", p)
	}
}

// TestAgentDecisionInHumanTurnTimesOut: the agent's trap window opens in the human's turn; it
// gets the same limit from its opening and is answered with skip, reason timeout.
func TestAgentDecisionInHumanTurnTimesOut(t *testing.T) {
	m, c := trapTimeoutMatch(t, 1)
	m.SetAgentTurnTimeout(agentLimit)
	turnTm := oneAgentTimer(t, c)
	playCard(t, m, 0, "wall", "summon:%d:0:defense")
	playCard(t, m, 0, "ancient_oath", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	if !turnTm.stopped {
		t.Fatal("ending the turn left its clock armed")
	}
	if len(agentTimers(c)) != 0 {
		t.Fatal("an agent timer is live in the human's turn")
	}
	playCard(t, m, 1, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 1, "to_battle")
	mustPlay(t, m, 1, "attack:0:0")
	assertTrapWindow(t, m, 0)
	tm := oneAgentTimer(t, c)
	if !m.DecisionDeadline(0).IsZero() {
		t.Fatal("the agent's decision shows a human deadline")
	}
	n := entryCount(m)

	fire(tm)

	i := assertTimeoutEntry(t, m, n, 0, engine.EvDecision, "skip")
	if !slices.ContainsFunc(entriesOf(m)[i:], func(e Entry) bool { return e.Type == engine.EvAttack }) {
		t.Fatal("the attack did not resolve after the skip")
	}
	if v, _ := m.View(0); v.Decision != nil {
		t.Fatalf("a decision is still open: %+v", v.Decision)
	}
	if p, _ := current(m); p != 1 {
		t.Fatalf("the human's turn ended: current %d", p)
	}
	if len(agentTimers(c)) != 0 {
		t.Fatal("an agent timer is live after the answer")
	}
}

// TestAgentTurnTimeoutZeroArmsNothing: with no limit, or a limit of 0 or below, no timer is ever
// armed, whoever acts.
func TestAgentTurnTimeoutZeroArmsNothing(t *testing.T) {
	for _, set := range []bool{false, true} {
		for _, d := range []time.Duration{0, -1, -time.Second} {
			zeroLimitCase(t, set, d)
		}
	}
}

func zeroLimitCase(t *testing.T, set bool, d time.Duration) {
	t.Helper()
	{
		m, c := trapTimeoutMatch(t, 1)
		if set {
			m.SetAgentTurnTimeout(d)
		}
		setTrapAndAttack(t, m)
		mustPlay(t, m, 0, "choose:skip")
		mustPlay(t, m, 1, "end_turn")
		if n := len(c.armed()); n != 0 {
			t.Fatalf("limit %v armed %d timers", d, n)
		}
	}
}

// TestAgentTurnTimerDisarmedOnGameOverAndNewTurn: ending the turn stops its clock, the next
// agent turn arms a new one, game over and Close stop it.
func TestAgentTurnTimerDisarmedOnGameOverAndNewTurn(t *testing.T) {
	rs := bigHandRules()
	rs.StartHP = 1
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m.SetAgentTurnTimeout(agentLimit)
	first := oneAgentTimer(t, c)
	playCard(t, m, 0, "twig", "summon:%d:0:attack")
	mustPlay(t, m, 0, "end_turn")
	if !first.stopped {
		t.Fatal("the turn change did not stop the clock")
	}
	mustPlay(t, m, 1, "end_turn")
	second := oneAgentTimer(t, c)
	if second == first {
		t.Fatal("the new turn did not arm a new clock")
	}
	mustPlay(t, m, 0, "to_battle")
	mustPlay(t, m, 0, "attack:0:direct")
	m.mu.Lock()
	_, over := m.g.Winner()
	m.mu.Unlock()
	if !over {
		t.Fatal("the attack did not end the game")
	}
	if !second.stopped {
		t.Fatal("game over did not stop the clock")
	}
	n := entryCount(m)
	second.f()
	if entryCount(m) != n {
		t.Fatal("a timer fired after game over played")
	}

	// Close stops a live clock too.
	m2, c2 := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m2.SetAgentTurnTimeout(agentLimit)
	tm := oneAgentTimer(t, c2)
	m2.Close()
	if !tm.stopped {
		t.Fatal("Close did not stop the clock")
	}
	fire(tm)
}

// TestAgentTurnStaleTimerNoop: a turn clock fired after its turn ended, even during a later
// agent turn, and a decision clock fired after its decision was answered, play nothing.
func TestAgentTurnStaleTimerNoop(t *testing.T) {
	rs := bigHandRules()
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m.SetAgentTurnTimeout(agentLimit)
	t1 := oneAgentTimer(t, c)
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "end_turn")
	t3 := oneAgentTimer(t, c)
	if t3 == t1 {
		t.Fatal("turn 3 reuses the turn 1 clock")
	}
	n := entryCount(m)
	t1.f()
	if entryCount(m) != n {
		t.Fatal("the turn 1 clock played in turn 3")
	}
	if p, turn := current(m); p != 0 || turn != 3 {
		t.Fatalf("current %d turn %d", p, turn)
	}

	m2, c2 := trapTimeoutMatch(t, 1)
	m2.SetAgentTurnTimeout(agentLimit)
	setTrapAndAttack(t, m2)
	dt := oneAgentTimer(t, c2)
	mustPlay(t, m2, 0, "choose:skip")
	if !dt.stopped {
		t.Fatal("the answer did not stop the decision clock")
	}
	n = entryCount(m2)
	dt.f()
	if entryCount(m2) != n {
		t.Fatal("a stale decision clock played")
	}
}

// TestAgentLatePlayGetsLegalError: once the match ended the agent's turn, the agent's own late
// end_turn gets the usual refusal (not its turn) and records nothing.
func TestAgentLatePlayGetsLegalError(t *testing.T) {
	rs := bigHandRules()
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m.SetAgentTurnTimeout(agentLimit)
	fire(oneAgentTimer(t, c))
	n := entryCount(m)
	if _, err := m.Play(0, "end_turn", "late"); !errors.Is(err, engine.ErrNotYourTurn) {
		t.Fatalf("late play err = %v, want ErrNotYourTurn", err)
	}
	if entryCount(m) != n {
		t.Fatal("the late play recorded something")
	}
	if p, _ := current(m); p != 1 {
		t.Fatalf("current %d", p)
	}
}

// TestAgentTurnTimeoutDiscardsInEndPhase: an expired turn that stops in the End phase for a
// discard is finished for the agent: it discards and the turn passes.
func TestAgentTurnTimeoutDiscardsInEndPhase(t *testing.T) {
	rs := bigHandRules()
	rs.MaxHand = 8
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	m.SetAgentTurnTimeout(agentLimit)
	n := entryCount(m)
	fire(oneAgentTimer(t, c))
	i := assertTimeoutEntry(t, m, n, 0, engine.EvEndTurn, "")
	if !slices.ContainsFunc(entriesOf(m)[i:], func(e Entry) bool { return e.Type == engine.EvDiscard && e.Player == 0 }) {
		t.Fatal("no discard after the timeout end_turn")
	}
	if p, _ := current(m); p != 1 {
		t.Fatalf("the turn did not pass: current %d", p)
	}
}

// TestAgentCoinTossTimesOut: the agent won the coin toss; its order choice is timed like a turn,
// and on expiry the match plays order:first for it with reason timeout. The opening step
// (RUL-027) then arms a fresh clock for the agent's opening answer.
func TestAgentCoinTossTimesOut(t *testing.T) {
	rs := bigHandRules()
	decks := twigDecks(rs, nil, nil)
	_, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	g, err := engine.New(rs, decks, 1, engine.WithEffects(runner))
	if err != nil {
		t.Fatal(err)
	}
	agent := g.Actor()
	m, err := New("m1", g, 1-agent, filepath.Join(t.TempDir(), "run"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	c := &fakeClock{}
	c.install(m)
	m.SetAgentTurnTimeout(agentLimit)
	toss := oneAgentTimer(t, c)
	n := entryCount(m)

	fire(toss)

	assertTimeoutEntry(t, m, n, agent, engine.EvOrder, "first")
	if p, turn := current(m); p != agent || turn != 1 {
		t.Fatalf("after the order: current %d turn %d", p, turn)
	}
	if tm := oneAgentTimer(t, c); tm == toss {
		t.Fatal("the opening step did not arm its own clock")
	}
}

// TestAgentCoinTossZeroLimitArmsNothing: with limit 0 and the agent holding the coin toss,
// nothing is armed and the match waits for the agent.
func TestAgentCoinTossZeroLimitArmsNothing(t *testing.T) {
	rs := bigHandRules()
	decks := twigDecks(rs, nil, nil)
	_, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	g, err := engine.New(rs, decks, 1, engine.WithEffects(runner))
	if err != nil {
		t.Fatal(err)
	}
	agent := g.Actor()
	m, err := New("m1", g, 1-agent, filepath.Join(t.TempDir(), "run"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	c := &fakeClock{}
	c.install(m)
	m.SetAgentTurnTimeout(0)
	if n := len(agentTimers(c)); n != 0 {
		t.Fatalf("limit 0 armed %d agent timers at the coin toss", n)
	}
	if p, turn := current(m); p != agent || turn != 0 {
		t.Fatalf("match moved: current %d turn %d", p, turn)
	}
}

// TestAgentAutoPlayGameOverDisarms: the timeout's end_turn hands the turn to a human with an
// empty deck, who loses at the draw: the clocks are disarmed and the game-over callbacks run once.
func TestAgentAutoPlayGameOverDisarms(t *testing.T) {
	rs := bigHandRules()
	rs.DeckMin, rs.DeckMax = rs.StartHand, rs.StartHand
	m, c := agentClockMatch(t, rs, twigDecks(rs, nil, nil), 1, nil)
	overs := 0
	m.OnGameOver(func() { overs++ })
	m.SetAgentTurnTimeout(agentLimit)
	n := entryCount(m)

	fire(oneAgentTimer(t, c))

	assertTimeoutEntry(t, m, n, 0, engine.EvEndTurn, "")
	m.mu.Lock()
	w, over := m.g.Winner()
	turnTm, decTm := m.agentTurnTimer, m.agentDecTimer
	m.mu.Unlock()
	if !over || w != 0 {
		t.Fatalf("over %v winner %d", over, w)
	}
	if turnTm != nil || decTm != nil || len(liveTimers(c)) != 0 {
		t.Fatal("a clock is still armed after game over")
	}
	if overs != 1 {
		t.Fatalf("game-over callbacks ran %d times", overs)
	}
	mustPlayErr := func() {
		if _, err := m.Play(1, "end_turn", "x"); err == nil {
			t.Fatal("a play after game over was accepted")
		}
	}
	mustPlayErr()
	if overs != 1 {
		t.Fatalf("game-over callbacks ran %d times", overs)
	}
}

// TestAgentDecisionClockDisarmedAtAgentTurn: the decision clock of an agent window in the human's
// turn is gone once the agent's own turn starts; only the turn clock is live then.
func TestAgentDecisionClockDisarmedAtAgentTurn(t *testing.T) {
	m, c := trapTimeoutMatch(t, 1)
	m.SetAgentTurnTimeout(agentLimit)
	setTrapAndAttack(t, m)
	dt := oneAgentTimer(t, c)
	mustPlay(t, m, 0, "choose:skip")
	mustPlay(t, m, 1, "end_turn")
	if p, _ := current(m); p != 0 {
		t.Fatalf("current %d", p)
	}
	if !dt.stopped {
		t.Fatal("the decision clock is live in the agent's turn")
	}
	if tm := oneAgentTimer(t, c); tm == dt {
		t.Fatal("the live clock is the decision clock")
	}
	m.mu.Lock()
	dec := m.agentDecTimer
	m.mu.Unlock()
	if dec != nil {
		t.Fatal("a decision clock is kept in the agent's turn")
	}
	n := entryCount(m)
	dt.f()
	if entryCount(m) != n {
		t.Fatal("the old decision clock played in the agent's turn")
	}
}

// TestAgentExpiredTurnAnswersLaterStep: the agent's turn expires while the human's summon trap
// window is open; once the human skips, the summoned Baby Goblin opens a step for the agent,
// which the catch-up answers before ending the turn, all with reason timeout.
func TestAgentExpiredTurnAnswersLaterStep(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	rs := bigHandRules()
	inHand := func(g *engine.Game, p engine.PlayerID, id string) bool {
		return slices.ContainsFunc(g.View(p).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	}
	m, c := agentClockMatch(t, rs, twigDecks(rs, []engine.Card{pool["baby_goblin"]}, []engine.Card{pool["goblin_trap"]}), 1, func(g *engine.Game) bool {
		return inHand(g, 0, "baby_goblin") && inHand(g, 1, "goblin_trap")
	})
	m.SetAgentTurnTimeout(agentLimit)
	mustPlay(t, m, 0, "end_turn")
	playCard(t, m, 1, "goblin_trap", "set:%d")
	mustPlay(t, m, 1, "end_turn")
	tm := oneAgentTimer(t, c)
	playCard(t, m, 0, "baby_goblin", "summon:%d:0:attack")
	assertTrapWindow(t, m, 1)
	n := entryCount(m)

	fire(tm)

	if entryCount(m) != n {
		t.Fatal("the expiry played while the human window was open")
	}
	mustPlay(t, m, 1, "choose:skip")
	// Baby Goblin's trigger is a link, and the human holds a hand: its skip-only chain window
	// (RUL-030), which the match answers inside that same play.
	assertHumanWindowAutoSkipped(t, m, 1)

	i := assertTimeoutEntry(t, m, n, 0, engine.EvDecision, "skip")
	assertTimeoutEntry(t, m, i+1, 0, engine.EvEndTurn, "")
	if p, _ := current(m); p != 1 {
		t.Fatalf("the expired turn did not end: current %d", p)
	}
}

// assertHumanWindowAutoSkipped asserts the human has no open decision and its last decision
// entries are a chain window opened and then skipped by the match (no reason): since RUL-030 one
// opens on every opponent link while the human holds a card, and a skip-only one is auto-skipped.
func assertHumanWindowAutoSkipped(t *testing.T, m *Match, human engine.PlayerID) {
	t.Helper()
	if v, _ := m.View(human); v.Decision != nil && v.Decision.Decider == human {
		t.Fatalf("human decision still open: %+v", v.Decision)
	}
	var last []Entry
	for _, e := range entriesOf(m) {
		if e.Type == engine.EvDecision && e.Player == human {
			last = append(last, e)
		}
	}
	if len(last) < 2 {
		t.Fatalf("human decision entries %+v, want an open and a skip", last)
	}
	open, skip := last[len(last)-2], last[len(last)-1]
	if open.Detail != "open" || open.Trigger != cards.TriggerOppEffect || skip.Detail != "skip" || skip.Reason != "" {
		t.Fatalf("human decision entries end %+v, %+v; want its chain window opened then auto-skipped", open, skip)
	}
}
