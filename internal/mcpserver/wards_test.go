package mcpserver

import (
	"strings"
	"testing"
	"time"
)

// TestWardTrapNoLeakToAgent: the human sets a two-trigger ward trap; whichever window it opens
// on (an attack on the human, or the agent's own effect), no agent tool result names it while
// the human's window is open, and the agent sees a private window with no options.
func TestWardTrapNoLeakToAgent(t *testing.T) {
	cases := []struct {
		name, trap, window string
		secrets            []string
	}{
		{"attack window", "guardian_veil", "trap", []string{"guardian_veil", "Guardian Veil", "Màn Chắn Thiêng"}},
		{"chain window", "warding_charm", "chain", []string{"warding_charm", "Warding Charm", "Bùa Hộ Thân"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := trapGameWith(t, tc.trap, 0, "battle_mage")
			m, cs, _ := connectWait(t, g, 50*time.Millisecond)
			check := func(when, txt string) {
				t.Helper()
				for _, s := range tc.secrets {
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
			playSeat(t, m, g, 0, tc.trap, "set:%d")
			sweep("after set")
			mustPlay(t, m, 0, "end_turn")
			sweep("after end_turn")
			var txt string
			var isErr bool
			if tc.window == "trap" {
				playSeat(t, m, g, 1, "raider", "summon:%d:0:attack")
				mustPlay(t, m, 1, "to_battle")
				txt, isErr = call(t, cs, "play", map[string]any{"action_id": "attack:0:0", "reason": "r"})
			} else {
				playSeat(t, m, g, 1, "battle_mage", "summon:%d:0:attack")
				txt, isErr = call(t, cs, "play", map[string]any{"action_id": "activate:field:0", "reason": "r"})
			}
			if isErr {
				t.Fatalf("play refused: %s", txt)
			}
			check("play result", txt)
			hv := g.View(0).Decision
			if hv == nil || hv.Window != tc.window || len(hv.Options) != 2 {
				t.Fatalf("human decision %+v", hv)
			}
			if av := g.View(1).Decision; av == nil || av.Window != tc.window || len(av.Options) != 0 || !av.Private || av.Card.ID == tc.trap {
				t.Fatalf("agent sees decision %+v, want a private window with no options", av)
			}
			sweep("during the window")
			txt, isErr = call(t, cs, "wait_for_my_turn", nil)
			if isErr || !strings.Contains(txt, "still_waiting") {
				t.Fatalf("wait_for_my_turn: err %v %s", isErr, txt)
			}
			check("during the window wait_for_my_turn", txt)
		})
	}
}
