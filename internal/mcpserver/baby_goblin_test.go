package mcpserver

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestBabyGoblinPrivateStepNoLeak: after the human's Triệu hồi thường of a Baby Goblin, its
// private step is open; the agent learns neither the option labels nor the choose ids (they
// show whether the hand or the deck holds another pup).
func TestBabyGoblinPrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	deck := slices.Repeat([]engine.Card{pool["baby_goblin"]}, 30)
	m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "baby_goblin") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "baby_goblin")))
		})
	assertPrivateStepHidden(t, m, cs, "baby_goblin", []string{"Từ tay", "Từ deck", "Bỏ qua", "choose:"})
}
