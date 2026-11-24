package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestMCPViewCarriesAura: the human fields two Goblin Kings; each counts the other, so the
// agent's get_state shows atk_aura 1 on the opponent's units.
func TestMCPViewCarriesAura(t *testing.T) {
	const text = `+1 ATK cho mỗi "Goblin" trên field của bạn (ngoại trừ bản thân).`
	runner, err := effects.Load("../../data/cards/effects", map[string]cards.CardMeta{
		"goblin_king": {Effect: &cards.Effect{Script: "goblin_king.lua", Text: text, Trigger: cards.TriggerOnField}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckSize: 6}
	human := make([]engine.Card, rs.DeckSize)
	for i := range human {
		human[i] = engine.Card{ID: "goblin_king", Name: "Goblin King", ATK: 8, DEF: 6, Text: text, Trigger: cards.TriggerOnField}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{human, namedDeck(rs.DeckSize, "Agent%02d", "a")}, false, engine.WithEffects(runner))
	mustPlay(t, m, 0, "summon:0:0:attack")
	mustPlay(t, m, 0, "end_turn")
	if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "end_turn", "reason": "r"}); isErr {
		t.Fatalf("agent end_turn: %s", txt)
	}
	mustPlay(t, m, 0, "summon:0:1:attack")
	state, isErr := call(t, cs, "get_state", nil)
	if isErr || strings.Count(state, `"atk_aura":1`) != 2 {
		t.Fatalf("get_state (err %v) = %s", isErr, state)
	}
}

// TestPlayDescriptionGivesFullATK: the play tool tells the agent the same effective-ATK
// formula as its prompt, aura included.
func TestPlayDescriptionGivesFullATK(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "play" {
			if !strings.Contains(tool.Description, "card.atk + atk_bonus + atk_aura") {
				t.Fatalf("play description: %s", tool.Description)
			}
			return
		}
	}
	t.Fatal("no play tool")
}
