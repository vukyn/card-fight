package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// TestEffectDrawHiddenFromOpponentMCP: the agent destroys the human's Goblin Scout with
// the real runner; the agent learns that the human drew, never which card.
func TestEffectDrawHiddenFromOpponentMCP(t *testing.T) {
	const text = "draw 1 card."
	runner, err := effects.Load("../../data/cards/effects", map[string]cards.CardMeta{
		"goblin_scout": {Effects: &cards.EffectsMeta{Script: "goblin_scout.lua", Triggers: []string{cards.TriggerGraveyard}}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.Ruleset{StartHP: 30, StartHand: 1, MaxField: 3, DeckMin: 6, DeckMax: 6}
	// Plain names: JSON escapes "<" and ">", which would hide a leak from strings.Contains.
	human := make([]engine.Card, rs.DeckMax)
	for i := range human {
		human[i] = engine.Card{ID: "goblin_scout", Name: fmt.Sprintf("HumanSecret%02d", i), ATK: 2, DEF: 1, Effects: []engine.Effect{{Trigger: "graveyard", Text: text}}}
	}
	agentDeck := namedDeck(rs.DeckMax, "Agent%02d", "a")
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{human, agentDeck}, true, engine.WithEffects(runner))

	play := func(id string) string {
		t.Helper()
		txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"})
		if isErr {
			t.Fatalf("play %s: %s", id, txt)
		}
		return txt
	}
	play("summon:0:0:attack")
	play("end_turn")
	mustPlay(t, m, 0, "summon:0:0:defense")
	mustPlay(t, m, 0, "end_turn")
	call(t, cs, "wait_for_my_turn", nil)
	v, _ := m.View(0)
	victim := v.Me.Field[0].Card.Name
	play("to_battle")
	attack := play("attack:0:0")

	var out struct {
		NewEvents []match.Entry `json:"new_events"`
	}
	if err := json.Unmarshal([]byte(attack), &out); err != nil {
		t.Fatal(err)
	}
	effect, drew := false, false
	for _, e := range out.NewEvents {
		switch {
		case e.Type == engine.EvEffect && e.Player == 0:
			effect = true
			if e.Card == nil || len(e.Card.Effects) != 1 || e.Card.Effects[0].Text != text {
				t.Errorf("effect event card %+v, want the Goblin with its text", e.Card)
			}
		case effect && e.Type == engine.EvDraw && e.Player == 0:
			drew = true
			if e.Card != nil {
				t.Errorf("the human's effect draw shows its card to the agent: %+v", *e.Card)
			}
		}
	}
	if !effect || !drew {
		t.Fatalf("no effect draw in %s", attack)
	}
	if !strings.Contains(attack, victim) {
		t.Fatalf("the destroyed Goblin %q is missing; name check would be vacuous: %s", victim, attack)
	}
	history, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	state, _ := call(t, cs, "get_state", nil)
	hv, _ := m.View(0)
	if len(hv.Me.Hand) == 0 {
		t.Fatal("human hand empty; test vacuous")
	}
	for _, c := range hv.Me.Hand {
		for label, txt := range map[string]string{"play": attack, "history": history, "state": state} {
			if strings.Contains(txt, c.Name) {
				t.Errorf("%s leaks the human's hand card %s", label, c.Name)
			}
		}
	}
}
