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

// TestForeignUnitInAgentView (RUL-021): after the human summons Trọng Thủy it stands on the agent's
// field marked `foreign` (the human owns it), and the agent's state names no human hand card.
func TestForeignUnitInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	filler := pool["wandering_scholar"]
	deck := slices.Concat(slices.Repeat([]engine.Card{pool["trong_thuy"]}, 10), slices.Repeat([]engine.Card{filler}, 20))
	_, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "trong_thuy") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:2:attack", handIndexOf(g, "trong_thuy")))
		})
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	var out struct {
		View struct {
			Me struct {
				Field []*struct {
					Card struct {
						ID string `json:"id"`
					} `json:"card"`
					Foreign bool `json:"foreign"`
				} `json:"field"`
			} `json:"me"`
			Opponent struct {
				Field []*struct {
					Foreign bool `json:"foreign"`
				} `json:"field"`
				Hand []engine.Card `json:"hand"`
			} `json:"opponent"`
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatal(err)
	}
	f := out.View.Me.Field
	if len(f) < 3 || f[2] == nil || f[2].Card.ID != "trong_thuy" || !f[2].Foreign {
		t.Fatalf("agent field: %s", state)
	}
	for _, u := range out.View.Opponent.Field {
		if u != nil {
			t.Fatalf("the human's own field should be empty: %s", state)
		}
	}
	if len(out.View.Opponent.Hand) != 0 || strings.Contains(state, "Trọng Thủy") {
		t.Fatalf("hand or Vietnamese text leaks: %s", state)
	}
}
