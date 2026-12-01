package mcpserver

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestDenHungInAgentView (EFX-066): the human's Hung Temple shuffles a graveyard Lạc Hồng monster
// back into the deck. The agent reads the public pick with its options, then the grave_to_deck
// event naming the card, and never a human hand card or Vietnamese text.
func TestDenHungInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	deck := slices.Concat(slices.Repeat([]engine.Card{pool["den_hung"]}, 5), slices.Repeat([]engine.Card{pool["mai_an_tiem"]}, 5), slices.Repeat([]engine.Card{pool["wandering_scholar"]}, 20))
	m, cs := readyGame(t, deck, func(g *engine.Game) bool {
		return handIndexOf(g, "den_hung") >= 0 && handIndexOf(g, "mai_an_tiem") >= 0
	}, func(g *engine.Game, do func(engine.PlayerID, string)) {
		do(0, fmt.Sprintf("summon:%d:0:defense", handIndexOf(g, "mai_an_tiem")))
		do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "den_hung")))
		do(0, "end_turn")
		do(1, "summon:0:0:attack")
		do(1, "to_battle")
		do(1, "attack:0:0")
		do(1, "end_turn")
		do(0, "activate:env")
	})
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	var out struct {
		View struct {
			Decision *struct {
				Options []struct {
					ID   string `json:"id"`
					Card string `json:"card"`
				} `json:"options"`
			} `json:"decision"`
			Opponent struct {
				Hand []engine.Card `json:"hand"`
			} `json:"opponent"`
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatal(err)
	}
	d := out.View.Decision
	if d == nil || len(d.Options) != 1 || d.Options[0].ID != "mai_an_tiem" || d.Options[0].Card != "mai_an_tiem" {
		t.Fatalf("decision: %s", state)
	}
	if len(out.View.Opponent.Hand) != 0 || strings.Contains(state, "Đền Hùng") {
		t.Fatalf("hand or Vietnamese text leaks: %s", state)
	}
	mustPlay(t, m, 0, "choose:mai_an_tiem")
	history, isErr := call(t, cs, "get_history", map[string]any{"since_turn": 0})
	if isErr {
		t.Fatalf("get_history: %s", history)
	}
	if !strings.Contains(history, `"grave_to_deck"`) || !strings.Contains(history, "Mai An Tiem") {
		t.Fatalf("no grave_to_deck event naming the card: %s", history)
	}
	if strings.Contains(history, "Đền Hùng") || strings.Contains(history, "Mai An Tiêm") {
		t.Fatalf("Vietnamese text leaks: %s", history)
	}
}
