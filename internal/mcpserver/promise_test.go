package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestPromiseWindowNoLeakToAgent (EFX-064): the human sets Promise and the agent's raider destroys
// the human's wall in battle. While the human's window is open no agent tool result names the trap;
// once it fires the trap event does. The other way round, the agent's set Promise is not named to
// the human before it fires.
func TestPromiseWindowNoLeakToAgent(t *testing.T) {
	secrets := []string{"promise", "Promise", "Lời Hẹn Ước"}
	hasSecret := func(txt string) string {
		for _, s := range secrets {
			if strings.Contains(txt, s) {
				return s
			}
		}
		return ""
	}

	t.Run("human trap", func(t *testing.T) {
		g := trapGameWith(t, "promise", 0)
		m, cs, _ := connect(t, g)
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
				if s := hasSecret(txt); s != "" {
					t.Errorf("%s %s names the face-down trap (%q): %s", when, tool, s, txt)
				}
			}
		}
		playSeat(t, m, g, 0, "dragonling", "summon:%d:0:defense")
		playSeat(t, m, g, 0, "promise", "set:%d")
		mustPlay(t, m, 0, "end_turn")
		playSeat(t, m, g, 1, "raider", "summon:%d:0:attack")
		mustPlay(t, m, 1, "to_battle")
		txt, isErr := call(t, cs, "play", map[string]any{"action_id": "attack:0:0", "reason": "r"})
		if isErr {
			t.Fatalf("attack refused: %s", txt)
		}
		if s := hasSecret(txt); s != "" {
			t.Errorf("play result names the trap (%q): %s", s, txt)
		}
		hv := g.View(0).Decision
		if hv == nil || hv.Window != "trap" || hv.Trigger != "ally_battle_destroyed" || len(hv.Options) != 2 {
			t.Fatalf("human decision %+v", hv)
		}
		av := g.View(1).Decision
		if av == nil || av.Window != "trap" || len(av.Options) != 0 || !av.Private || av.Card.Name != "" || av.Card.ID != "" {
			t.Fatalf("agent sees decision %+v, want a private blank window with no options", av)
		}
		sweep("during the window")
		old := maxWait
		maxWait = 50 * time.Millisecond
		defer func() { maxWait = old }()
		txt, isErr = call(t, cs, "wait_for_my_turn", nil)
		if isErr || !strings.Contains(txt, "still_waiting") {
			t.Fatalf("wait_for_my_turn: %v %s", isErr, txt)
		}
		if s := hasSecret(txt); s != "" {
			t.Errorf("wait_for_my_turn names the trap (%q): %s", s, txt)
		}
		mustPlay(t, m, 0, "choose:trap:0")
		txt, _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
		if hasSecret(txt) == "" {
			t.Errorf("the trap event does not name the fired trap: %s", txt)
		}
	})

	t.Run("agent trap", func(t *testing.T) {
		g := trapGameWith(t, "promise", 1)
		m, cs, _ := connect(t, g)
		humanSees := func(when string, extra any) {
			t.Helper()
			b, err := json.Marshal([]any{g.View(0), extra})
			if err != nil {
				t.Fatal(err)
			}
			if s := hasSecret(string(b)); s != "" {
				t.Errorf("%s: the human's view names the agent's face-down trap (%q): %s", when, s, b)
			}
		}
		playSeat(t, m, g, 0, "raider", "summon:%d:0:attack")
		mustPlay(t, m, 0, "end_turn")
		for _, a := range []struct{ id, f string }{{"dragonling", "summon:%d:0:defense"}, {"promise", "set:%d"}} {
			i := handIdxOf(g, 1, a.id)
			if txt, isErr := call(t, cs, "play", map[string]any{"action_id": strings.Replace(a.f, "%d", itoa(i), 1), "reason": "r"}); isErr {
				t.Fatalf("%s refused: %s", a.id, txt)
			}
		}
		if _, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"}); isErr {
			t.Fatal("end_turn refused")
		}
		humanSees("after the agent set it", nil)
		mustPlay(t, m, 0, "to_battle")
		entries, err := m.Play(0, "attack:0:0", "r")
		if err != nil {
			t.Fatal(err)
		}
		humanSees("during the window", entries)
		if hv := g.View(0).Decision; hv == nil || hv.Window != "trap" || len(hv.Options) != 0 || hv.Card.Name != "" {
			t.Fatalf("human sees decision %+v, want a blank window with no options", hv)
		}
	})
}
