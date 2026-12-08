package mcpserver

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-086: the draws label is engine-only card data. No MCP result names it, for a card in the
// agent's hand, on either field or in the history, so a hand card's label never reaches the agent.
func TestDrawsLabelNeverInAgentResults(t *testing.T) {
	rs := engine.Ruleset{StartHP: 30, StartHand: 3, MaxField: 3, DeckMin: 6, DeckMax: 6}
	seer := engine.Card{ID: "seer", Name: "Seer", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerPerTurn, Text: "draw 1 card.", Draws: true}}}
	var decks [2][]engine.Card
	for p := range decks {
		for range rs.DeckMax {
			decks[p] = append(decks[p], seer)
		}
	}
	m, cs, _ := setupGame(t, rs, decks, false)
	mustPlay(t, m, 0, "summon:0:0:defense")
	mustPlay(t, m, 0, "end_turn")
	for _, tool := range []string{"get_state", "legal_actions", "get_history", "my_decklist"} {
		args := map[string]any{}
		if tool == "get_history" {
			args["since_turn"] = 0
		}
		txt, isErr := call(t, cs, tool, args)
		if isErr {
			t.Fatalf("%s: %s", tool, txt)
		}
		if !strings.Contains(txt, "Seer") && tool != "legal_actions" {
			t.Fatalf("%s does not show the card at all: %s", tool, txt)
		}
		if strings.Contains(strings.ToLower(txt), "draws") {
			t.Fatalf("%s leaks the draws label: %s", tool, txt)
		}
	}
}
