package mcpserver

import (
	"strings"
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
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckSize: 6}
	human := make([]engine.Card, rs.DeckSize)
	for i := range human {
		human[i] = engine.Card{ID: "battle_mage", Name: "MageCard", ATK: 3, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerPerTurn, Text: "gây 2 sát thương"}}}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{human, namedDeck(rs.DeckSize, "Agent%02d", "a")}, true, engine.WithEffects(runner))

	mustPlay(t, m, 1, "summon:0:0:attack")
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "summon:0:0:defense")
	mustPlay(t, m, 0, "activate:field:0")
	mustPlay(t, m, 0, "end_turn")

	txt, isErr := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if isErr {
		t.Fatalf("get_history: %s", txt)
	}
	i := strings.Index(txt, `"type":"damage"`)
	if i < 0 {
		t.Fatalf("agent history lacks the damage event:\n%s", txt)
	}
	window := txt[max(0, i-200):min(len(txt), i+300)]
	for _, s := range []string{`"player":1`, `"amount":2`, "MageCard"} {
		if !strings.Contains(window, s) {
			t.Errorf("damage event lacks %s: %s", s, window)
		}
	}
}
