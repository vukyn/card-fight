package match

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
)

// openingMatch builds a match at the coin toss (human seat 0, fake timers), with the agent limit
// set, and plays the order so that agentFirst decides who goes first. It returns at the opening step.
func openingMatch(t *testing.T, limit time.Duration, agentFirst bool) (*Match, *fakeClock) {
	t.Helper()
	rs := bigHandRules()
	g, err := engine.New(rs, twigDecks(rs, nil, nil), 1)
	if err != nil {
		t.Fatal(err)
	}
	m, err := New("m1", g, 0, filepath.Join(t.TempDir(), "run"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	c := &fakeClock{}
	c.install(m)
	m.SetAgentTurnTimeout(limit)
	winner := g.Actor()
	order := "order:second"
	if (winner == m.Agent) == agentFirst {
		order = "order:first"
	}
	mustPlay(t, m, winner, order)
	if v, _ := m.View(m.Human); v.Opening == nil {
		t.Fatal("no opening step after the order")
	}
	if p, _ := current(m); (p == m.Agent) != agentFirst {
		t.Fatalf("first player %d, want agent first %v", p, agentFirst)
	}
	return m, c
}

// humanTimers is every live timer armed with the human decision timeout.
func humanTimers(c *fakeClock) []*fakeTimer {
	var out []*fakeTimer
	for _, tm := range liveTimers(c) {
		if tm.d == DecisionTimeout {
			out = append(out, tm)
		}
	}
	return out
}

func inOpening(m *Match) bool {
	v, _ := m.View(m.Human)
	return v.Opening != nil
}

// TestHumanOpeningTimeoutKeeps (review focus 3): the agent has answered, the human has not; the
// human's decision timer fires, the match plays keep for it with reason timeout and turn 1 starts.
func TestHumanOpeningTimeoutKeeps(t *testing.T) {
	m, c := openingMatch(t, 0, false)
	if n := len(humanTimers(c)); n != 1 {
		t.Fatalf("want one human timer in the opening step, got %d", n)
	}
	if m.DecisionDeadline(m.Human).IsZero() {
		t.Fatal("no human deadline in the opening step")
	}
	mustPlay(t, m, m.Agent, "keep")
	live := humanTimers(c)
	if len(live) != 1 {
		t.Fatalf("the agent's answer reset the human timer: %d live", len(live))
	}
	n := entryCount(m)

	fire(live[0])

	assertTimeoutEntry(t, m, n, m.Human, engine.EvOpeningChoice, "")
	if slices.ContainsFunc(entriesOf(m)[n:], func(e Entry) bool { return e.Type == engine.EvRedraw }) {
		t.Fatal("the timeout redrew")
	}
	if inOpening(m) {
		t.Fatal("still in the opening step after the timeout")
	}
	if p, turn := current(m); p != m.Human || turn != 1 || m.g.Phase() == engine.PhaseSetup {
		t.Fatalf("turn 1 did not start: current %d turn %d phase %s", p, turn, m.g.Phase())
	}
	if !m.DecisionDeadline(m.Human).IsZero() {
		t.Fatal("deadline left after the opening")
	}
}

// TestHumanOpeningAnswerDisarms: the human answers in time; its timer is disarmed.
func TestHumanOpeningAnswerDisarms(t *testing.T) {
	m, c := openingMatch(t, 0, true)
	mustPlay(t, m, m.Human, "redraw")
	if n := len(humanTimers(c)); n != 0 {
		t.Fatalf("%d human timers live after the human answered", n)
	}
	if !m.DecisionDeadline(m.Human).IsZero() {
		t.Fatal("deadline left after the human answered")
	}
}

// TestAgentOpeningTimeoutKeeps: with a limit, the agent's opening answer is timed whoever goes
// first; expiry plays keep with reason timeout. When the agent goes first, turn 1 arms a fresh
// clock at its real start, not the opening's.
func TestAgentOpeningTimeoutKeeps(t *testing.T) {
	for _, agentFirst := range []bool{true, false} {
		m, c := openingMatch(t, agentLimit, agentFirst)
		tm := oneAgentTimer(t, c)
		n := entryCount(m)

		fire(tm)

		if !slices.ContainsFunc(entriesOf(m)[n:], func(e Entry) bool {
			return e.Type == engine.EvOpeningChoice && e.Player == m.Agent && e.sealed && e.held == "timeout"
		}) {
			t.Fatal("no sealed timeout answer of the agent")
		}
		if !inOpening(m) {
			t.Fatal("the step resolved without the human's answer")
		}
		if len(agentTimers(c)) != 0 {
			t.Fatal("an agent timer is live after the agent's opening answer")
		}
		if _, err := m.Play(m.Agent, "redraw", "late"); err == nil {
			t.Fatal("a late agent answer was accepted")
		}
		mustPlay(t, m, m.Human, "keep")
		if inOpening(m) {
			t.Fatal("still in the opening step")
		}
		// Unsealed once the step resolved: the human reads the timeout reason.
		assertTimeoutEntry(t, m, n, m.Agent, engine.EvOpeningChoice, "")
		if slices.ContainsFunc(entriesOf(m)[n:], func(e Entry) bool { return e.Type == engine.EvRedraw && e.Player == m.Agent }) {
			t.Fatal("the agent timeout redrew")
		}
		live := agentTimers(c)
		if !agentFirst {
			if len(live) != 0 {
				t.Fatal("an agent timer is live in the human's turn 1")
			}
			continue
		}
		if len(live) != 1 || live[0] == tm {
			t.Fatalf("turn 1 did not arm its own clock: %d live", len(live))
		}
	}
}

// TestAgentOpeningClockStopsOnAnswer: the agent answers in time; its opening clock stops, and
// as first player its turn-1 clock starts only when the step resolves.
func TestAgentOpeningClockStopsOnAnswer(t *testing.T) {
	m, c := openingMatch(t, agentLimit, true)
	tm := oneAgentTimer(t, c)
	mustPlay(t, m, m.Agent, "keep")
	if len(agentTimers(c)) != 0 {
		t.Fatal("the agent clock runs while only the human decides")
	}
	mustPlay(t, m, m.Human, "keep")
	if live := oneAgentTimer(t, c); live == tm {
		t.Fatal("turn 1 reused the opening clock")
	}
}

// TestAgentOpeningNoLimitArmsNothing: with no limit nothing is armed for the agent's opening
// answer; only the human's decision timer runs.
func TestAgentOpeningNoLimitArmsNothing(t *testing.T) {
	for _, agentFirst := range []bool{true, false} {
		_, c := openingMatch(t, 0, agentFirst)
		for _, tm := range liveTimers(c) {
			if tm.d != DecisionTimeout {
				t.Fatalf("a %v timer is armed with no agent limit", tm.d)
			}
		}
	}
}

// TestWaitForTurnWakesForOpening: the agent's wait returns your_turn while the human, the first
// player, is still undecided: both seats answer at once.
func TestWaitForTurnWakesForOpening(t *testing.T) {
	m, _ := openingMatch(t, 0, false)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ti, err := m.WaitForTurn(ctx, m.Agent, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ti.Status != "your_turn" || !slices.ContainsFunc(ti.Legal, func(a engine.Action) bool { return a.ID == "redraw" }) {
		t.Fatalf("wait = %s, legal %v", ti.Status, ti.Legal)
	}
	mustPlay(t, m, m.Agent, "keep")
	ti, err = m.WaitForTurn(ctx, m.Agent, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if ti.Status != "still_waiting" {
		t.Fatalf("after answering the agent waits: status %s", ti.Status)
	}
}

const humanSecret = "HUMANSECRETREASON"
const agentSecret = "AGENTSECRETREASON"

// TestOpeningNoLeakToAgentHistory (review focus 2): the human answers redraw first; the agent's
// History and wait events show the opening_choice with no reason and no redraw until both have
// answered. After that the redraw event and the reason are there.
func TestOpeningNoLeakToAgentHistory(t *testing.T) {
	m, _ := openingMatch(t, 0, true)
	if _, err := m.Play(m.Human, "redraw", humanSecret); err != nil {
		t.Fatal(err)
	}
	ti, err := m.WaitForTurn(context.Background(), m.Agent, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for name, es := range map[string][]Entry{"history": m.History(m.Agent, 0), "wait": ti.NewEvents} {
		b, _ := json.Marshal(es)
		if strings.Contains(string(b), humanSecret) || strings.Contains(string(b), `"type":"redraw"`) {
			t.Fatalf("%s leaks the human's opening answer: %s", name, b)
		}
		if !strings.Contains(string(b), `"type":"opening_choice"`) {
			t.Fatalf("%s lacks the human's opening_choice", name)
		}
	}
	mustPlay(t, m, m.Agent, "keep")
	b, _ := json.Marshal(m.History(m.Agent, 0))
	if !strings.Contains(string(b), humanSecret) || !strings.Contains(string(b), `"type":"redraw"`) {
		t.Fatal("after the step the agent's history lacks the human's redraw and reason")
	}
}

// TestOpeningNoLeakToHuman (review focus 2, the human side): the agent answers redraw first with
// a reason; the human's entries (the WS backlog, History) and its agent panel show no reason and
// no redraw until the human answers. Then the reason comes as an entry_patch and the panel item as
// an agent_patch; log.jsonl keeps the reason.
func TestOpeningNoLeakToHuman(t *testing.T) {
	m, _ := openingMatch(t, 0, false)
	m.PublishAgentMasked(func(func(string) string) any {
		return map[string]string{"kind": "tool_use", "tool": "play", "input": `{"action_id":"redraw"}`}
	})
	es, err := m.Play(m.Agent, "redraw", agentSecret)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) == 0 || es[0].Reason != agentSecret {
		t.Fatalf("the agent does not read its own answer's reason: %+v", es)
	}
	_, cancel, backlog := m.Subscribe()
	defer cancel()
	b, _ := json.Marshal(backlog)
	if strings.Contains(string(b), agentSecret) || strings.Contains(string(b), `"type":"redraw"`) || strings.Contains(string(b), "action_id") {
		t.Fatalf("the human's backlog leaks the agent's opening answer: %s", b)
	}
	if !strings.Contains(string(b), OpeningSealText) {
		t.Fatal("the panel item is not sealed")
	}
	h, _ := json.Marshal(m.History(m.Human, 0))
	if strings.Contains(string(h), agentSecret) {
		t.Fatal("the human's history leaks the agent's reason")
	}
	if e := m.History(m.Agent, 0); !slices.ContainsFunc(e, func(e Entry) bool { return e.Reason == agentSecret }) {
		t.Fatal("the agent's history lost its own reason")
	}

	ch, cancel2, _ := m.Subscribe()
	defer cancel2()
	mustPlay(t, m, m.Human, "keep")
	var patched, panel bool
	for len(ch) > 0 {
		u := <-ch
		if u.Kind == "entry_patch" && u.Entries[0].Reason == agentSecret && u.Entries[0].Type == engine.EvOpeningChoice {
			patched = true
		}
		if u.Kind == "agent_patch" && strings.Contains(string(u.Agent), "action_id") {
			panel = true
		}
	}
	if !patched || !panel {
		t.Fatalf("after the step: entry_patch %v, agent_patch %v", patched, panel)
	}
	_, cancel3, backlog := m.Subscribe()
	defer cancel3()
	b, _ = json.Marshal(backlog)
	if !strings.Contains(string(b), agentSecret) || strings.Contains(string(b), OpeningSealText) {
		t.Fatal("the backlog was not patched after the step")
	}
	if h := m.History(m.Human, 0); !slices.ContainsFunc(h, func(e Entry) bool { return e.Reason == agentSecret }) {
		t.Fatal("the human's history lacks the reason after the step")
	}
	logb, err := readLog(m)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logb, agentSecret) {
		t.Fatal("log.jsonl lost the sealed reason")
	}
}

// TestSecondOpeningAnswerNotSealed: the answer that resolves the step is not sealed.
func TestSecondOpeningAnswerNotSealed(t *testing.T) {
	m, _ := openingMatch(t, 0, true)
	mustPlay(t, m, m.Human, "keep")
	if _, err := m.Play(m.Agent, "redraw", agentSecret); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	n := len(m.sealed)
	m.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d sealed entries left after the step", n)
	}
	if h := m.History(m.Human, 0); !slices.ContainsFunc(h, func(e Entry) bool { return e.Reason == agentSecret }) {
		t.Fatal("the resolving answer's reason is hidden from the human")
	}
}

func readLog(m *Match) (string, error) {
	b, err := os.ReadFile(filepath.Join(m.RunDir, "log.jsonl"))
	return string(b), err
}
