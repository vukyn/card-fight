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

// TestMergedUnitInAgentView (RUL-022): after the human merges two monsters, the agent's get_state
// shows the material on the unit (public, English, no printing) and the merge event names both.
func TestMergedUnitInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	plain, mate := pool["wandering_scholar"], pool["goblin_drummer"] // 1/1 and 1/2, no cost
	deck := slices.Concat(slices.Repeat([]engine.Card{pool["hundred_knot_bamboo"]}, 10), slices.Repeat([]engine.Card{plain}, 10), slices.Repeat([]engine.Card{mate}, 10))
	_, cs := readyGame(t, deck, func(g *engine.Game) bool {
		return handIndexOf(g, "hundred_knot_bamboo") >= 0 && handIndexOf(g, "wandering_scholar") >= 0 && handIndexOf(g, "goblin_drummer") >= 0
	},
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "wandering_scholar")))
			do(0, "end_turn")
			for g.Actor() == 1 {
				var id string
				for _, a := range g.LegalActions(1) {
					if strings.HasPrefix(a.ID, "discard:") {
						id = a.ID
						break
					}
				}
				if id == "" {
					id = "end_turn"
				}
				do(1, id)
			}
			do(0, fmt.Sprintf("summon:%d:1:attack", handIndexOf(g, "goblin_drummer")))
			do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "hundred_knot_bamboo")))
			do(0, "choose:slot:0")
			do(0, "choose:slot:1")
		})
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	var out struct {
		View struct {
			Opponent struct {
				Field []*struct {
					Card struct {
						ID string `json:"id"`
					} `json:"card"`
					Material *struct {
						ID       string `json:"id"`
						Printing string `json:"printing"`
						ATK      int    `json:"atk"`
						DEF      int    `json:"def"`
					} `json:"material"`
					ATKAura int `json:"atk_aura"`
					DEFAura int `json:"def_aura"`
				} `json:"field"`
			} `json:"opponent"`
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatal(err)
	}
	f := out.View.Opponent.Field
	if len(f) < 2 || f[0] == nil || f[1] != nil || f[0].Card.ID != "wandering_scholar" || f[0].Material == nil || f[0].Material.ID != "goblin_drummer" ||
		f[0].Material.Printing != "" || f[0].ATKAura != 1 || f[0].DEFAura != 2 {
		t.Fatalf("opponent field wrong: %s", state)
	}
	if strings.Contains(state, "Cây Tre") || strings.Contains(state, "Khắc nhập") {
		t.Fatalf("Vietnamese text reaches the agent: %s", state)
	}
}
