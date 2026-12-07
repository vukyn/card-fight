package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestVineTrapCancelInAgentView (EFX-054): the agent sets Vine Trap, the human's Raider attacks,
// and the agent fires the trap through play. The play result carries attack_cancel and no attack,
// and the agent's state shows the Raider in defense with its HP untouched.
func TestVineTrapCancelInAgentView(t *testing.T) {
	g := trapGameWith(t, "vine_trap", 1)
	m, cs, _ := connect(t, g)
	mustPlay(t, m, 0, "end_turn")
	for _, a := range []struct{ id, f string }{{"dragonling", "summon:%d:0:defense"}, {"vine_trap", "set:%d"}} {
		i := handIdxOf(g, 1, a.id)
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": strings.Replace(a.f, "%d", itoa(i), 1), "reason": "r"}); isErr {
			t.Fatalf("%s refused: %s", a.id, txt)
		}
	}
	if _, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"}); isErr {
		t.Fatal("end_turn refused")
	}
	playSeat(t, m, g, 0, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 0, "to_battle")
	mustPlay(t, m, 0, "attack:0:0")

	if txt, isErr := call(t, cs, "wait_for_my_turn", nil); isErr || !strings.Contains(txt, `"window":"trap"`) {
		t.Fatalf("no trap window: %s", txt)
	}
	hp := g.View(1).Me.HP
	txt, isErr := call(t, cs, "play", map[string]any{"action_id": "choose:trap:0", "reason": "vines"})
	if isErr {
		t.Fatalf("choose refused: %s", txt)
	}
	if strings.Contains(txt, `"type":"attack"`) {
		t.Fatalf("play result: %s", txt)
	}
	// The trap's link opens the human's chain window first (RUL-030), which the human skips; the
	// cancel then reaches the agent in its history rather than in the play result.
	if history, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0}); !strings.Contains(history, `"attack_cancel"`) {
		t.Fatalf("history lacks the cancel: %s", history)
	}
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatal(state)
	}
	var out struct {
		View engine.PlayerView `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatalf("%v: %s", err, state)
	}
	r := out.View.Opponent.Field[0]
	if r == nil || r.Card.ID != "raider" || r.Stance != engine.StanceDefense || !r.Attacked || out.View.Me.HP != hp {
		t.Fatalf("raider %+v hp %d (was %d)", r, out.View.Me.HP, hp)
	}
}
