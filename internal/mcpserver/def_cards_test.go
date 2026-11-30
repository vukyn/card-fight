package mcpserver

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestFiftyPublicDecisionInAgentView: the agent casts 50 Lên Non and sees the public decision with
// its up / sea options (get_state, legal_actions), the human sees the same, and answering with
// `play choose:up` applies at once (Defense, +3 DEF).
func TestFiftyPublicDecisionInAgentView(t *testing.T) {
	g := agentFieldSpellGame(t, "fifty_mountains_fifty_sea")
	_, cs, _ := connect(t, g)
	play := func(id string) {
		t.Helper()
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"}); isErr {
			t.Fatalf("%s refused: %s", id, txt)
		}
	}
	play(fmt.Sprintf("summon:%d:0:attack", agentHandIdx(g, "twig")))
	play(fmt.Sprintf("cast:%d", agentHandIdx(g, "fifty_mountains_fifty_sea")))
	av, hv := g.View(1).Decision, g.View(0).Decision
	if av == nil || hv == nil || av.Private || hv.Private || av.Decider != 1 || hv.Decider != 1 {
		t.Fatalf("agent %+v human %+v, want one public decision decided by seat 1", av, hv)
	}
	want := fmt.Sprint([]engine.ChoiceOption{{ID: "up", Label: "Twig (ô 1): Lên non", LabelEN: "Twig (slot 1): Up the mountain", Card: "twig"}, {ID: "sea", Label: "Twig (ô 1): Xuống biển", LabelEN: "Twig (slot 1): Down to the sea", Card: "twig"}})
	if fmt.Sprint(av.Options) != want || fmt.Sprint(hv.Options) != want {
		t.Fatalf("agent options %+v human %+v, want %s", av.Options, hv.Options, want)
	}
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, "Twig (slot 1): Up the mountain") || !strings.Contains(state, "Twig (slot 1): Down to the sea") {
		t.Fatalf("get_state lacks the decision options: %s", state)
	}
	legal, _ := call(t, cs, "legal_actions", nil)
	if !strings.Contains(legal, "choose:up") || !strings.Contains(legal, "choose:sea") {
		t.Fatalf("legal_actions lacks the answers: %s", legal)
	}
	play("choose:up")
	if u := g.View(1).Me.Field[0]; u.Stance != engine.StanceDefense || u.EffectiveDEF()+u.DEFAura != 4 {
		t.Fatalf("Twig %+v, want Defense with 1+3 DEF", u)
	}
	if g.View(1).Decision != nil {
		t.Fatalf("a second step opened with one unit: %+v", g.View(1).Decision)
	}
}
