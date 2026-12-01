package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// openingStep plays the coin toss so the human (seat 0) goes first and leaves the match at the
// opening step (RUL-027).
func openingStep(t *testing.T, m *match.Match) {
	t.Helper()
	v, legal := m.View(1)
	if v.Phase != engine.PhaseSetup {
		t.Fatalf("not at the coin toss: %s", v.Phase)
	}
	if len(legal) > 0 {
		mustPlay(t, m, 1, "order:second")
	} else {
		mustPlay(t, m, 0, "order:first")
	}
	if v, _ := m.View(0); v.Opening == nil {
		t.Fatal("no opening step")
	}
}

// TestWaitForMyTurnWakesForOpening: wait_for_my_turn returns your_turn with redraw / keep while the
// human, the first player, has not answered yet.
func TestWaitForMyTurnWakesForOpening(t *testing.T) {
	m, cs, _ := setupToss(t, true)
	openingStep(t, m)
	out, isErr := call(t, cs, "wait_for_my_turn", nil)
	if isErr || !strings.Contains(out, `"status":"your_turn"`) || !strings.Contains(out, `"id":"redraw"`) || !strings.Contains(out, `"id":"keep"`) {
		t.Fatalf("wait_for_my_turn = %s", out)
	}
	out, isErr = call(t, cs, "play", map[string]any{"action_id": "keep", "reason": "a fine hand"})
	if isErr {
		t.Fatalf("play keep: %s", out)
	}
}

// TestOpeningNoLeakToAgent (review focus 2): the human answers redraw first; the agent's MCP
// results (wait_for_my_turn, get_history, its own play) show no redraw and no reason until both
// answered. After that the redraw event is there.
func TestOpeningNoLeakToAgent(t *testing.T) {
	const secret = "HUMANSECRETREASON"
	m, cs, _ := setupToss(t, false)
	openingStep(t, m)
	if _, err := m.Play(0, "redraw", secret); err != nil {
		t.Fatal(err)
	}
	wait, _ := call(t, cs, "wait_for_my_turn", nil)
	hist, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	for name, out := range map[string]string{"wait_for_my_turn": wait, "get_history": hist} {
		if strings.Contains(out, secret) || strings.Contains(out, `"type":"redraw"`) {
			t.Fatalf("%s leaks the human's opening answer: %s", name, out)
		}
		if !strings.Contains(out, `"type":"opening_choice"`) {
			t.Fatalf("%s lacks the human's opening_choice: %s", name, out)
		}
	}
	play, isErr := call(t, cs, "play", map[string]any{"action_id": "keep", "reason": "a fine hand"})
	if isErr {
		t.Fatalf("play keep: %s", play)
	}
	hist, _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if !strings.Contains(hist, `"type":"redraw"`) {
		t.Fatalf("after the step the agent's history lacks the human's redraw: %s", hist)
	}
}

// TestPlayDescriptionMentionsOpening: the play tool names the opening answers.
func TestPlayDescriptionMentionsOpening(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "play" {
			for _, want := range []string{"redraw", "keep", "view.opening"} {
				if !strings.Contains(tool.Description, want) {
					t.Errorf("play description lacks %q", want)
				}
			}
			return
		}
	}
	t.Fatal("no play tool")
}
