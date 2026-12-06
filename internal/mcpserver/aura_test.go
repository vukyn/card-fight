package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestMCPViewCarriesAura: both seats field two Goblin Kings; each counts the other, so the
// agent's get_state shows atk_aura 1 on its own units and on the opponent's.
func TestMCPViewCarriesAura(t *testing.T) {
	const text = `+1 ATK for each other Goblin monster on your field.`
	runner, err := effects.Load("../../data/cards/effects", map[string]cards.CardMeta{
		"goblin_king": {Effects: &cards.EffectsMeta{Script: "goblin_king.lua", Triggers: []string{cards.TriggerOnField}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	kings := make([]engine.Card, rs.DeckMax)
	for i := range kings {
		kings[i] = engine.Card{ID: "goblin_king", Name: "Goblin King", Faction: "goblin", ATK: 8, DEF: 6, Effects: []engine.Effect{{Trigger: cards.TriggerOnField, Text: text}}}
	}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{kings, kings}, false, engine.WithEffects(runner))
	agentPlay := func(id string) {
		t.Helper()
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"}); isErr {
			t.Fatalf("agent %s: %s", id, txt)
		}
	}
	for slot := range 2 {
		mustPlay(t, m, 0, fmt.Sprintf("summon:0:%d:attack", slot))
		mustPlay(t, m, 0, "end_turn")
		agentPlay(fmt.Sprintf("summon:0:%d:attack", slot))
		agentPlay("end_turn")
	}
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	var out struct {
		View struct {
			Me, Opponent struct {
				Field []*struct {
					ATKAura int `json:"atk_aura"`
				} `json:"field"`
			}
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatal(err)
	}
	for side, field := range map[string][]*struct {
		ATKAura int `json:"atk_aura"`
	}{"me": out.View.Me.Field, "opponent": out.View.Opponent.Field} {
		if len(field) < 2 || field[0] == nil || field[1] == nil || field[0].ATKAura != 1 || field[1].ATKAura != 1 {
			t.Fatalf("%s field auras wrong: %s", side, state)
		}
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

// TestPlayDescriptionMentionsCast: the play tool lists the cast action id.
func TestPlayDescriptionMentionsCast(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name == "play" {
			if !strings.Contains(tool.Description, "cast:<hand>") || !strings.Contains(tool.Description, "cast:<hand>:<slot>") {
				t.Fatalf("play description: %s", tool.Description)
			}
			return
		}
	}
	t.Fatal("no play tool")
}
