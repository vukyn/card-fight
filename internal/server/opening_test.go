package server

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// openingStepMatch is a match (human seat 0) left at the opening step after the coin toss.
func openingStepMatch(t *testing.T) *match.Match {
	t.Helper()
	rs := engine.DefaultRuleset()
	rs.DeckMin, rs.DeckMax = 14, 14
	twig := engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1}
	var deck []engine.Card
	for range rs.DeckMax {
		deck = append(deck, twig)
	}
	g, err := engine.New(rs, [2][]engine.Card{deck, deck}, 1)
	if err != nil {
		t.Fatal(err)
	}
	m, err := match.New("m1", g, humanSeat, filepath.Join(t.TempDir(), "run"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	mustPlayAction(t, m, g.Actor(), "order:first")
	return m
}

// TestStateOpeningDeadline: the state and snapshot carry decision_deadline while the human has not
// given its opening answer (RUL-027), also after the agent answered, and not once the human did.
func TestStateOpeningDeadline(t *testing.T) {
	before := time.Now()
	m := openingStepMatch(t)
	mustPlayAction(t, m, 1-humanSeat, "keep")
	for name, msg := range map[string]map[string]any{"state": stateMsg(m), "snapshot": snapshotMsg(m, nil)} {
		got, ok := msg["decision_deadline"].(int64)
		if !ok {
			t.Fatalf("%s: decision_deadline = %#v while the human is undecided", name, msg["decision_deadline"])
		}
		lo := before.Add(match.DecisionTimeout).UnixMilli()
		hi := time.Now().Add(match.DecisionTimeout).UnixMilli()
		if got < lo || got > hi {
			t.Fatalf("%s: decision_deadline %d outside [%d, %d]", name, got, lo, hi)
		}
	}
	mustPlayAction(t, m, humanSeat, "keep")
	if _, ok := stateMsg(m)["decision_deadline"]; ok {
		t.Fatal("deadline kept after the human's opening answer")
	}
}

// TestOpeningNoLeakToHumanWS (review focus 2): the agent answers redraw first with a reason; the
// human's snapshot entries show its opening_choice with no reason and no redraw until the human
// answers, then an entry_patch carries the reason.
func TestOpeningNoLeakToHumanWS(t *testing.T) {
	const secret = "AGENTSECRETREASON"
	m := openingStepMatch(t)
	if _, err := m.Play(1-humanSeat, "redraw", secret); err != nil {
		t.Fatal(err)
	}
	_, cancel, backlog := m.Subscribe()
	defer cancel()
	b, _ := json.Marshal(snapshotMsg(m, backlog)["entries"])
	if strings.Contains(string(b), secret) || strings.Contains(string(b), `"type":"redraw"`) {
		t.Fatalf("snapshot entries leak the agent's opening answer: %s", b)
	}
	if !strings.Contains(string(b), `"type":"opening_choice"`) {
		t.Fatal("snapshot lacks the agent's opening_choice")
	}

	ch, cancel2, _ := m.Subscribe()
	defer cancel2()
	mustPlayAction(t, m, humanSeat, "keep")
	var patched bool
	for len(ch) > 0 {
		if msg, ok := patchMsg(<-ch); ok && msg["type"] == "entry_patch" && msg["reason"] == secret {
			patched = true
		}
	}
	if !patched {
		t.Fatal("no entry_patch with the agent's reason after the step")
	}
}
