package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestSovereignDamageInAgentView: the human's card heals 2 and, with the shipped Sylvan
// Sovereign on_heal, deals 2 to the agent; the agent's history shows the effect event (detail
// heal) and the damage event with the agent as player and the source card.
func TestSovereignDamageInAgentView(t *testing.T) {
	shipped, err := os.ReadFile("../../data/cards/effects/sylvan_sovereign.lua")
	if err != nil {
		t.Fatal(err)
	}
	// The shipped on_heal plus a test-only activation that pays then heals, on one card.
	script := string(shipped) + "\nfunction on_activate(ctx)\n  ctx.pay_hp(2)\n  ctx.heal(2)\nend\n"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sovereign.lua"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load(dir, map[string]cards.CardMeta{
		"sovereign": {Effects: &cards.EffectsMeta{Script: "sovereign.lua", Triggers: []string{cards.TriggerPerTurn, cards.TriggerHeal}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	human := make([]engine.Card, rs.DeckMax)
	for i := range human {
		human[i] = engine.Card{ID: "sovereign", Name: "SovereignCard", ATK: 7, DEF: 7, Effects: []engine.Effect{
			{Trigger: cards.TriggerPerTurn, Text: "hồi máu"},
			{Trigger: cards.TriggerHeal, Text: "the opponent loses HP equal to the HP you just healed."},
		}}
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
	var healEffect, damage map[string]any
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if x["type"] == "effect" && x["detail"] == "heal" {
				healEffect = x
			}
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
	if healEffect == nil || damage == nil {
		t.Fatalf("agent history lacks the heal effect or the damage event:\n%s", txt)
	}
	if healEffect["player"] != float64(0) {
		t.Errorf("heal effect player: %v", healEffect)
	}
	card, _ := damage["card"].(map[string]any)
	if card == nil || card["name"] != "SovereignCard" {
		t.Errorf("damage event lacks the source card: %v", damage)
	}
	if damage["player"] != float64(1) || damage["amount"] != float64(2) {
		t.Errorf("damage event player/amount: %v", damage)
	}
}
