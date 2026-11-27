package mcpserver

import (
	"fmt"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestGoblinRallyPrivateStepNoLeak: while the human's Goblin Rally step is open, the agent learns
// neither the option labels nor the choose ids (they show which Goblins the deck holds).
func TestGoblinRallyPrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	var deck []engine.Card
	for range 10 {
		deck = append(deck, pool["goblin_rally"], pool["goblin_scout"], pool["baby_goblin"])
	}
	m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "goblin_rally") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "goblin_rally")))
		})
	assertPrivateStepHidden(t, m, cs, "goblin_rally", []string{"Goblin Scout", "Baby Goblin", "Bỏ qua", "choose:"})
}
