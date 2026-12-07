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

// EFX-080: the agent's state shows a negated unit as "negated": true and the side Royal Edict
// covers as "no_battle_damage": true; the history carries the public negate_monsters event.

func plainDeck(n int) []engine.Card {
	d := make([]engine.Card, n)
	for i := range d {
		d[i] = engine.Card{ID: "grunt", Name: "Grunt", ATK: 2, DEF: 1, Taunt: true}
	}
	return d
}

// TestSilencingSealInAgentView: the agent's Silencing Seal negates the human's unit; the agent pays 4 HP.
func TestSilencingSealInAgentView(t *testing.T) {
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	agent := make([]engine.Card, rs.DeckMax)
	for i := range agent {
		agent[i] = engine.Card{ID: "silencing_seal", Name: "Silencing Seal", Type: engine.CardTypeSpell, Spell: engine.SpellContinuous, Text: "x",
			Continuous: engine.ContinuousStats{Turns: 3, CastHP: 4, NegateMonsters: true}}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{plainDeck(rs.DeckMax), agent}, true)
	mustPlay(t, m, 1, "cast:0")
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "summon:0:0:attack")

	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	if !strings.Contains(state, `"negated":true`) || !strings.Contains(state, `"hp":26`) {
		t.Fatalf("agent state lacks the negated unit or the paid HP:\n%s", state)
	}
	if strings.Contains(state, `"no_battle_damage"`) {
		t.Fatalf("no_battle_damage without a Royal Edict:\n%s", state)
	}
}

// TestRoyalEdictInAgentView: the agent casts Royal Edict on the human's field.
func TestRoyalEdictInAgentView(t *testing.T) {
	dir := t.TempDir()
	script := "function can_cast(ctx) return #ctx.opp_field() > 0 end\nfunction on_cast(ctx) ctx.negate_opponent_monsters() end\n"
	if err := os.WriteFile(filepath.Join(dir, "royal_edict.lua"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load(dir, map[string]cards.CardMeta{
		"royal_edict": {Effects: &cards.EffectsMeta{Script: "royal_edict.lua", Triggers: []string{cards.TriggerCast}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	agent := make([]engine.Card, rs.DeckMax)
	for i := range agent {
		agent[i] = engine.Card{ID: "royal_edict", Name: "Royal Edict", Type: engine.CardTypeSpell, Spell: engine.SpellInstant,
			Effects: []engine.Effect{{Trigger: cards.TriggerCast, Text: "negate"}}}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{plainDeck(rs.DeckMax), agent}, true, engine.WithEffects(runner))
	mustPlay(t, m, 1, "end_turn")
	mustPlay(t, m, 0, "summon:0:0:attack")
	mustPlay(t, m, 0, "end_turn")
	mustPlay(t, m, 1, "cast:0")

	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	if !strings.Contains(state, `"negated":true`) || !strings.Contains(state, `"no_battle_damage":true`) {
		t.Fatalf("agent state lacks the negation:\n%s", state)
	}
	hist, isErr := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if isErr || !strings.Contains(hist, `"type":"negate_monsters"`) || !strings.Contains(hist, "Royal Edict") {
		t.Fatalf("agent history lacks negate_monsters:\n%s", hist)
	}
}
