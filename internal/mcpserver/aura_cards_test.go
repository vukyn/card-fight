package mcpserver

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestAuraGrantInAgentView: Tang Sanzang's targeted grant shows in the agent's get_state as
// atk_aura 2 on the human's Sun Wukong, and none on Tang Sanzang itself (EFX-056).
func TestAuraGrantInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	tang, wukong := pool["tang_sanzang"], pool["sun_wukong"]
	wukong.Cost = engine.Cost{} // summoned without its Hiến tế, as in the effects tests
	deck := slices.Repeat([]engine.Card{tang, wukong}, 15)
	_, cs := readyGame(t, deck, func(g *engine.Game) bool {
		return handIndexOf(g, "tang_sanzang") >= 0 && handIndexOf(g, "sun_wukong") >= 0
	},
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "tang_sanzang")))
			do(0, "end_turn")
			do(1, "end_turn")
			do(0, fmt.Sprintf("summon:%d:1:attack", handIndexOf(g, "sun_wukong")))
		})
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	var out struct {
		View struct {
			Opponent struct {
				Field []*struct {
					Card    struct{ ID string } `json:"card"`
					ATKAura int                 `json:"atk_aura"`
				} `json:"field"`
			}
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatal(err)
	}
	f := out.View.Opponent.Field
	if len(f) < 2 || f[0] == nil || f[1] == nil || f[0].Card.ID != "tang_sanzang" || f[1].Card.ID != "sun_wukong" || f[0].ATKAura != 0 || f[1].ATKAura != 2 {
		t.Fatalf("opponent field auras wrong: %s", state)
	}
}
