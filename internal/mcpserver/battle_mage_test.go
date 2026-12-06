package mcpserver

import (
	"encoding/json"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestBattleMageDamageInAgentView: the human's Battle Mage deals 2 effect damage; the
// agent's history shows the public damage event with the agent as player and the card.
func TestBattleMageDamageInAgentView(t *testing.T) {
	runner, err := effects.Load("../../data/cards/effects", map[string]cards.CardMeta{
		"battle_mage": {Effects: &cards.EffectsMeta{Script: "battle_mage.lua", Triggers: []string{cards.TriggerPerTurn}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	human := make([]engine.Card, rs.DeckMax)
	for i := range human {
		human[i] = engine.Card{ID: "battle_mage", Name: "MageCard", ATK: 3, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerPerTurn, Text: "gây 2 sát thương"}}}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{human, namedDeck(rs.DeckMax, "Agent%02d", "a")}, true, engine.WithEffects(runner))

	mustPlay(t, m, 1, "summon:0:0:attack")
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "summon:0:0:defense")
	mustPlay(t, m, 0, "activate:field:0")
	mustPlay(t, m, 0, "end_turn")

	txt, isErr := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if isErr {
		t.Fatalf("get_history: %s", txt)
	}
	var history any
	if err := json.Unmarshal([]byte(txt), &history); err != nil {
		t.Fatalf("history is not JSON: %v\n%s", err, txt)
	}
	var damage map[string]any
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if x["type"] == "damage" {
				damage = x
			}
			for _, child := range x {
				walk(child)
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(history)
	if damage == nil {
		t.Fatalf("agent history lacks the damage event:\n%s", txt)
	}
	card, _ := damage["card"].(map[string]any)
	if card == nil || card["name"] != "MageCard" {
		t.Errorf("damage event lacks the source card: %v", damage)
	}
	if damage["player"] != float64(1) || damage["amount"] != float64(2) {
		t.Errorf("damage event player/amount: %v", damage)
	}
}
