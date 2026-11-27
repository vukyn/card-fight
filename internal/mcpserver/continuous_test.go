package mcpserver

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestContinuousLockInAgentView: the human casts Forest Labyrinth in turn 1; in turn 2 the agent's
// state shows its side locked and the countdown, and its legal actions hold no attack.
func TestContinuousLockInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	deck := slices.Repeat([]engine.Card{pool["forest_labyrinth"]}, 30)
	discardDown := func(g *engine.Game, do func(engine.PlayerID, string)) {
		for slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == "discard:0" }) {
			do(0, "discard:0")
		}
	}
	_, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "forest_labyrinth") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "forest_labyrinth")))
			do(0, "end_turn")
			discardDown(g, do)
			do(1, "summon:0:0:attack")
			do(1, "to_battle")
		})
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"attacks_locked":true`) || !strings.Contains(state, `"turns_left":2`) {
		t.Fatalf("get_state lacks attacks_locked or turns_left 2: %s", state)
	}
	legal, _ := call(t, cs, "legal_actions", nil)
	if strings.Contains(legal, "attack:") {
		t.Fatalf("the agent attacks under the lock: %s", legal)
	}
}
