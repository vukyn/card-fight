package mcpserver

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-016 task 4: the two private steps of the Tây Du decision cards.

// TestJadeEmperorPrivateStepNoLeak: while the human's Jade Emperor step is open, the agent learns
// neither the option labels nor the choose ids (they show which of Erlang Shen / Nezha the hand and deck hold).
func TestJadeEmperorPrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	jade := pool["jade_emperor"]
	jade.Cost = engine.Cost{} // summoned without its Hiến tế, as in the effects tests
	var deck []engine.Card
	for range 5 {
		deck = append(deck, jade)
	}
	for range 25 {
		deck = append(deck, pool["nezha"])
	}
	m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "jade_emperor") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "jade_emperor")))
		})
	assertPrivateStepHidden(t, m, cs, "jade_emperor", []string{`"Nezha từ tay"`, `"Nezha từ deck"`, "hand:nezha", "deck:nezha", "Bỏ qua", "choose:"})
}

// TestWhiteBoneDemonPrivateStepNoLeak: the same for the Demon's summon / skip step, which would
// show that the deck holds another copy.
func TestWhiteBoneDemonPrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	var deck []engine.Card
	for range 15 {
		deck = append(deck, pool["white_bone_demon"], pool["nezha"])
	}
	m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "white_bone_demon") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "white_bone_demon")))
			do(0, "end_turn")
			for slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == "discard:0" }) {
				do(0, "discard:0")
			}
			do(1, "summon:0:0:attack")
			do(1, "to_battle")
			do(1, "attack:0:0")
		})
	assertPrivateStepHidden(t, m, cs, "white_bone_demon", []string{"Triệu hồi White Bone Demon từ deck", "Bỏ qua", "choose:"})
}
