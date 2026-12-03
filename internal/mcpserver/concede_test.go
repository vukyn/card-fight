package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestAgentConcedesThroughPlay (RUL-023): concede is in the agent's legal while it may act, and
// playing it ends the match for the human; afterwards nothing is legal.
func TestAgentConcedesThroughPlay(t *testing.T) {
	m, cs, _ := setup(t, true)
	txt, isErr := call(t, cs, "legal_actions", nil)
	if isErr || !strings.Contains(txt, `"id":"concede","type":"concede"`) {
		t.Fatalf("legal %q", txt)
	}
	txt, isErr = call(t, cs, "play", map[string]any{"action_id": "concede", "reason": "no way back"})
	if isErr {
		t.Fatal(txt)
	}
	var out struct {
		Over      bool `json:"over"`
		NewEvents []struct {
			Type   engine.EventType `json:"type"`
			Detail string           `json:"detail"`
			Reason string           `json:"reason"`
		} `json:"new_events"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	if !out.Over || len(out.NewEvents) != 2 || out.NewEvents[0].Type != engine.EvConcede || out.NewEvents[0].Reason != "no way back" || out.NewEvents[1].Detail != "concede" {
		t.Fatalf("%s", txt)
	}
	if w, over := func() (engine.PlayerID, bool) { v, _ := m.View(0); return *v.Winner, v.Over }(); !over || w != 0 {
		t.Fatalf("human view: over %v winner %d", over, w)
	}
	if txt, _ = call(t, cs, "legal_actions", nil); strings.Contains(txt, "concede") {
		t.Fatalf("legal after game over %q", txt)
	}
}

// TestHumanConcedeOnAgentsTurn: the human concedes while the agent is to act.
func TestHumanConcedeOnAgentsTurn(t *testing.T) {
	m, cs, _ := setup(t, true)
	mustPlay(t, m, 0, engine.ActionConcede)
	txt, _ := call(t, cs, "wait_for_my_turn", nil)
	if !strings.Contains(txt, `"status":"game_over"`) {
		t.Fatalf("wait %q", txt)
	}
}
