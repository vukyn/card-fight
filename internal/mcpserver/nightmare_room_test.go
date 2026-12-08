package mcpserver

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-089: the agent's Nightmare Room raises the human's own effect damage; the agent's history
// carries the base and the extra as two public damage events, each naming its card.
func TestNightmareRoomDamageInAgentView(t *testing.T) {
	dir := t.TempDir()
	script := "function on_controller_turn_start(ctx)\n  ctx.lose_hp(2)\nend\n"
	if err := os.WriteFile(filepath.Join(dir, "pain.lua"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load(dir, map[string]cards.CardMeta{
		"pain": {Effects: &cards.EffectsMeta{Script: "pain.lua", Triggers: []string{cards.TriggerControllerTurnStart}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	human := make([]engine.Card, rs.DeckMax)
	for i := range human {
		human[i] = engine.Card{ID: "pain", Name: "PainCard", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerControllerTurnStart, Text: "mất máu"}}}
	}
	agent := make([]engine.Card, rs.DeckMax)
	for i := range agent {
		agent[i] = engine.Card{ID: "nightmare_room", Name: "Nightmare Room", Type: engine.CardTypeSpell, Spell: engine.SpellContinuous, Text: "x",
			Continuous: engine.ContinuousStats{Turns: 5, OppEffectDamageBonus: 1}}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{human, agent}, true, engine.WithEffects(runner))

	mustPlay(t, m, 1, "cast:0")
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "summon:0:0:defense")
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "end_turn") // the human's next turn starts: 2 lost, then 1 more

	txt, isErr := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if isErr {
		t.Fatalf("get_history: %s", txt)
	}
	var history []struct {
		Player engine.PlayerID `json:"player"`
		Type   string          `json:"type"`
		Amount int             `json:"amount"`
		Card   *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"card"`
	}
	if err := json.Unmarshal([]byte(txt), &history); err != nil {
		t.Fatalf("history: %v\n%s", err, txt)
	}
	var got []string
	for _, e := range history {
		if e.Type == "damage" && e.Card != nil {
			got = append(got, fmt.Sprintf("%d:%d:%s", e.Player, e.Amount, e.Card.Name))
		}
	}
	if want := []string{"0:2:PainCard", "0:1:Nightmare Room"}; !slices.Equal(got, want) {
		t.Fatalf("damage events in the agent's history %v, want %v", got, want)
	}
	if v, _ := m.View(1); v.Opponent.HP != 27 {
		t.Errorf("human hp %d in the agent's view, want 27", v.Opponent.HP)
	}
}
