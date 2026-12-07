package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestRecallToDeckNoLeakToAgent (EFX-073): the human's Raider attacks into the agent's face-down
// Purple-Gold Gourd and is recalled to the human's deck. The agent sees the public return (detail
// deck) and the shuffle, the deck count rising by one, and never a position: no hand_idx anywhere,
// and the human's own view of the event carries none either (a deck recall has no position at all).
func TestRecallToDeckNoLeakToAgent(t *testing.T) {
	g := trapGameWith(t, "purple_gold_gourd", 1)
	m, cs, _ := connect(t, g)
	mustPlay(t, m, 0, "end_turn")
	i := handIdxOf(g, 1, "purple_gold_gourd")
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": strings.Replace("set:%d", "%d", itoa(i), 1), "reason": "r"}); isErr {
		t.Fatalf("set refused: %s", txt)
	}
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"}); isErr {
		t.Fatalf("end_turn refused: %s", txt)
	}
	playSeat(t, m, g, 0, "raider", "summon:%d:0:attack")
	mustPlay(t, m, 0, "to_battle")
	mustPlay(t, m, 0, "attack:0:direct")
	if txt, isErr := call(t, cs, "wait_for_my_turn", nil); isErr || !strings.Contains(txt, `"window":"trap"`) {
		t.Fatalf("no trap window: %s", txt)
	}
	deck := g.View(0).Me.DeckCount
	play, isErr := call(t, cs, "play", map[string]any{"action_id": "choose:trap:0", "reason": "gourd"})
	if isErr {
		t.Fatalf("choose refused: %s", play)
	}
	// The trap's link opens the human's chain window first (RUL-030), which the human skips; the
	// return then reaches the agent in its history rather than in the play result.
	history, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if !strings.Contains(history, `"return"`) || !strings.Contains(history, `"deck"`) || !strings.Contains(history, `"shuffle"`) {
		t.Fatalf("history lacks the public return / shuffle: %s", history)
	}
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatal(state)
	}
	for name, txt := range map[string]string{"play": play, "get_history": history, "get_state": state} {
		if strings.Contains(txt, "hand_idx") {
			t.Errorf("%s leaks a position: %s", name, txt)
		}
	}
	var out struct {
		View engine.PlayerView `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatalf("%v: %s", err, state)
	}
	if out.View.Opponent.DeckCount != deck+1 || out.View.Opponent.Field[0] != nil {
		t.Fatalf("opponent deck %d (was %d) field %+v, want the Raider in the deck", out.View.Opponent.DeckCount, deck, out.View.Opponent.Field[0])
	}
	for _, seat := range []engine.PlayerID{0, 1} {
		for _, e := range engine.ViewEvents(g.Log(), seat) {
			if e.Type == engine.EvReturn && (e.Detail != "deck" || e.HandIdx != nil) {
				t.Errorf("seat %d sees return %+v, want detail deck and no hand_idx", seat, e)
			}
		}
	}
}
