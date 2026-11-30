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

// TestZoneCountersInAgentView (EFX-062): the human's Divine Crossbow enters with 1 Bolt, and the
// agent's get_state shows it as a public zone counter with the English label, on the opponent's
// spell row. Nothing Vietnamese reaches the agent (the Lẫy label stays in the UI).
func TestZoneCountersInAgentView(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	deck := slices.Repeat([]engine.Card{pool["divine_crossbow"]}, 30)
	_, cs := readyGame(t, deck, func(g *engine.Game) bool {
		return handIndexOf(g, "divine_crossbow") >= 0
	},
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "divine_crossbow")))
		})
	state, isErr := call(t, cs, "get_state", nil)
	if isErr {
		t.Fatalf("get_state: %s", state)
	}
	var out struct {
		View struct {
			Opponent struct {
				Spells []*struct {
					Card struct {
						ID string `json:"id"`
					} `json:"card"`
					Counters []struct {
						Kind  string `json:"kind"`
						Label string `json:"label"`
						Count int    `json:"count"`
					} `json:"counters"`
					TurnsLeft int `json:"turns_left"`
				} `json:"spells"`
			} `json:"opponent"`
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(state), &out); err != nil {
		t.Fatal(err)
	}
	s := out.View.Opponent.Spells
	if len(s) == 0 || s[0] == nil || s[0].Card.ID != "divine_crossbow" || len(s[0].Counters) != 1 ||
		s[0].Counters[0].Kind != "bolt" || s[0].Counters[0].Label != "Bolt" || s[0].Counters[0].Count != 1 || s[0].TurnsLeft != 0 {
		t.Fatalf("opponent spell row wrong: %s", state)
	}
	if strings.Contains(state, "Lẫy") || strings.Contains(state, "Nỏ Thần") {
		t.Fatalf("Vietnamese text reaches the agent: %s", state)
	}
}
