package mcpserver

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestChainWindowNoLeakToAgent: the human sets Sealing Rune, the agent activates a monster effect;
// while the human's chain window is open no agent tool result names the trap, and once it fires the
// trap event does.
func TestChainWindowNoLeakToAgent(t *testing.T) {
	g := trapGameWith(t, "sealing_rune", 0, "battle_mage")
	m, cs, _ := connectWait(t, g, 50*time.Millisecond)
	secrets := []string{"sealing_rune", "Sealing Rune", "Bùa Phong Ấn"}
	check := func(when, txt string) {
		t.Helper()
		for _, s := range secrets {
			if strings.Contains(txt, s) {
				t.Errorf("%s names the face-down trap (%q): %s", when, s, txt)
			}
		}
	}
	sweep := func(when string) {
		t.Helper()
		for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
			var args map[string]any
			if tool == "get_history" {
				args = map[string]any{"since_turn": 0}
			}
			txt, isErr := call(t, cs, tool, args)
			if isErr {
				t.Fatalf("%s %s returned an error result: %s", when, tool, txt)
			}
			check(when+" "+tool, txt)
		}
	}
	playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
	playSeat(t, m, g, 0, "sealing_rune", "set:%d")
	sweep("after set")
	mustPlay(t, m, 0, "end_turn")
	sweep("after end_turn")
	playSeat(t, m, g, 1, "battle_mage", "summon:%d:0:attack")
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "activate:field:0", "reason": "r"})
	if isErr {
		t.Fatalf("activation refused: %s", txt)
	}
	check("play result", txt)
	hv := g.View(0).Decision
	if hv == nil || hv.Window != "chain" || len(hv.Options) != 2 {
		t.Fatalf("human decision %+v", hv)
	}
	if av := g.View(1).Decision; av == nil || av.Window != "chain" || len(av.Options) != 0 || !av.Private {
		t.Fatalf("agent sees decision %+v, want a private window with no options", av)
	}
	sweep("during the chain window")
	// The agent is not the decider, so wait_for_my_turn runs out its (shortened) wait.
	txt, isErr = call(t, cs, "wait_for_my_turn", nil)
	if isErr {
		t.Fatalf("wait_for_my_turn returned an error result: %s", txt)
	}
	if !strings.Contains(txt, "still_waiting") {
		t.Errorf("wait_for_my_turn did not report still_waiting: %s", txt)
	}
	check("during the chain window wait_for_my_turn", txt)
	mustPlay(t, m, 0, "choose:trap:0")
	txt, _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if !strings.Contains(txt, "Sealing Rune") && !strings.Contains(txt, "sealing_rune") {
		t.Errorf("the trap event does not name the fired rune: %s", txt)
	}
}

// TestAgentAnswersChainWindowThroughMCP: the agent's set Sealing Rune, the human activates a monster;
// wait_for_my_turn returns the window, legal lists trap and skip, and play of the trap negates.
func TestAgentAnswersChainWindowThroughMCP(t *testing.T) {
	g := trapGameWith(t, "sealing_rune", 1, "battle_mage")
	m, cs, _ := connect(t, g)
	playSeat(t, m, g, 0, "battle_mage", "summon:%d:0:attack")
	mustPlay(t, m, 0, "end_turn")
	for _, a := range []struct{ id, f string }{{"dragonling", "summon:%d:0:defense"}, {"sealing_rune", "set:%d"}} {
		i := handIdxOf(g, 1, a.id)
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": strings.Replace(a.f, "%d", itoa(i), 1), "reason": "r"}); isErr {
			t.Fatalf("%s refused: %s", a.id, txt)
		}
	}
	if _, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"}); isErr {
		t.Fatal("end_turn refused")
	}
	mustPlay(t, m, 0, "activate:field:0")

	txt, isErr := call(t, cs, "wait_for_my_turn", nil)
	if isErr {
		t.Fatal(txt)
	}
	var out struct {
		Status   string `json:"status"`
		Decision *struct {
			Window  string `json:"window"`
			Options []struct {
				ID string `json:"id"`
			} `json:"options"`
		} `json:"decision"`
	}
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "your_turn" || out.Decision == nil || out.Decision.Window != "chain" {
		t.Fatalf("wait result: %s", txt)
	}
	var ids []string
	for _, o := range out.Decision.Options {
		ids = append(ids, o.ID)
	}
	if !slices.Equal(ids, []string{"trap:0", "skip"}) {
		t.Fatalf("options %v", ids)
	}
	legal, _ := call(t, cs, "legal_actions", nil)
	for _, want := range []string{"choose:trap:0", "choose:skip"} {
		if !strings.Contains(legal, want) {
			t.Errorf("legal lacks %q: %s", want, legal)
		}
	}
	hp := g.View(1).Me.HP
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "choose:trap:0", "reason": "rune"}); isErr {
		t.Fatalf("choose refused: %s", txt)
	}
	if g.View(1).Decision != nil || g.View(1).Me.HP != hp {
		t.Fatalf("window still open or the damage landed: %+v hp %d -> %d", g.View(1).Decision, hp, g.View(1).Me.HP)
	}
	h, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if !strings.Contains(h, `"negate"`) {
		t.Errorf("no negate event in the history: %s", h)
	}
}

// TestPlayDescriptionMentionsChain: the play tool names the chain window answers.
func TestPlayDescriptionMentionsChain(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "play" {
			for _, want := range []string{"chain", "choose:trap:"} {
				if !strings.Contains(tool.Description, want) {
					t.Errorf("play description lacks %q", want)
				}
			}
			return
		}
	}
	t.Fatal("no play tool")
}

// TestNullifyNoHandLeak: the human sets Nullify; the agent's monster effect opens the human's
// window with nothing named for the agent. Once it fires the agent draws 1 (the answered link's
// controller).
func TestNullifyNoHandLeak(t *testing.T) {
	g := trapGameWith(t, "nullify", 0, "battle_mage")
	m, cs, _ := connectWait(t, g, 50*time.Millisecond)
	secrets := []string{"nullify", "Nullify", "Hư Không Hoá"}
	sweep := func(when string) {
		t.Helper()
		for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
			var args map[string]any
			if tool == "get_history" {
				args = map[string]any{"since_turn": 0}
			}
			txt, isErr := call(t, cs, tool, args)
			if isErr {
				t.Fatalf("%s %s returned an error result: %s", when, tool, txt)
			}
			for _, s := range secrets {
				if strings.Contains(txt, s) {
					t.Errorf("%s %s names the face-down trap (%q): %s", when, tool, s, txt)
				}
			}
		}
	}
	playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
	playSeat(t, m, g, 0, "nullify", "set:%d")
	mustPlay(t, m, 0, "end_turn")
	playSeat(t, m, g, 1, "battle_mage", "summon:%d:0:attack")
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "activate:field:0", "reason": "r"})
	if isErr {
		t.Fatalf("activation refused: %s", txt)
	}
	if av := g.View(1).Decision; av == nil || av.Window != "chain" || len(av.Options) != 0 || !av.Private {
		t.Fatalf("agent sees decision %+v, want a private window with no options", av)
	}
	sweep("during the chain window")
	hand, deck := len(g.View(1).Me.Hand), g.View(1).Me.DeckCount
	mustPlay(t, m, 0, "choose:trap:0")
	if got := len(g.View(1).Me.Hand); got != hand+1 || g.View(1).Me.DeckCount != deck-1 {
		t.Fatalf("agent hand %d -> %d, deck %d -> %d: want one draw", hand, got, deck, g.View(1).Me.DeckCount)
	}
}
