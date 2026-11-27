package mcpserver

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestBindingRootsLockInAgentView: the human locks the agent's Bruiser in turn 3; in turn 4 the
// agent's state shows attack_locked on it and its legal actions hold no attack for it.
func TestBindingRootsLockInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	deck := slices.Repeat([]engine.Card{pool["binding_roots"]}, 30)
	discardDown := func(g *engine.Game, do func(engine.PlayerID, string)) {
		for slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == "discard:0" }) {
			do(0, "discard:0")
		}
	}
	_, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "binding_roots") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, "end_turn")
			discardDown(g, do)
			do(1, "summon:0:0:attack")
			do(1, "end_turn")
			do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "binding_roots")))
			do(0, "choose:slot:0")
			do(0, "end_turn")
			discardDown(g, do)
			do(1, "to_battle")
		})
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"attack_locked":true`) {
		t.Fatalf("get_state lacks attack_locked: %s", state)
	}
	legal, _ := call(t, cs, "legal_actions", nil)
	if strings.Contains(legal, "attack:0:") {
		t.Fatalf("the locked Bruiser still attacks: %s", legal)
	}
}
