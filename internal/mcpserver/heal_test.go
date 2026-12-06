package mcpserver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestHealEventInAgentView: the human's Mỗi lượt card pays 2 HP then heals 2; the agent's
// history shows the public heal event, with the human as player, the gain and the card.
func TestHealEventInAgentView(t *testing.T) {
	dir := t.TempDir()
	script := "function on_activate(ctx)\n  ctx.pay_hp(2)\n  ctx.heal(2)\nend\n"
	if err := os.WriteFile(filepath.Join(dir, "healer.lua"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load(dir, map[string]cards.CardMeta{
		"healer": {Effects: &cards.EffectsMeta{Script: "healer.lua", Triggers: []string{cards.TriggerPerTurn}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	human := make([]engine.Card, rs.DeckMax)
	for i := range human {
		human[i] = engine.Card{ID: "healer", Name: "HealerCard", ATK: 2, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerPerTurn, Text: "hồi máu"}}}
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
	if !strings.Contains(txt, `"type":"heal"`) {
		t.Fatalf("agent history lacks the heal event:\n%s", txt)
	}
	i := strings.Index(txt, `"type":"heal"`)
	window := txt[max(0, i-200):min(len(txt), i+300)]
	for _, s := range []string{`"player":0`, `"amount":2`, "HealerCard"} {
		if !strings.Contains(window, s) {
			t.Errorf("heal event lacks %s: %s", s, window)
		}
	}
}
