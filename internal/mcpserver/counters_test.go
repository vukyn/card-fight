package mcpserver

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

// whelpGame builds a real-data game where the human (seat 0) has a Dragon Whelp in slot 0
// with 2 Trưởng thành counters (two kills on seat 1's victims), a Legendary Dragon in the
// hand or the deck, and is in Main 2 of turn 5. The agent is idle.
func whelpGame(t *testing.T) (*match.Match, *mcp.ClientSession) {
	t.Helper()
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 3
	rs.MaxHand = 10
	ogre := engine.Card{ID: "ogre", Name: "Ogre", ATK: 5, DEF: 5, Printing: "foil"}
	victim := engine.Card{ID: "victim", Name: "Victim", ATK: 1, DEF: 1}
	// The Whelp's Hiến tế 1 is not under test here: drop it so it summons on an empty field.
	whelp := pool["dragon_whelp"]
	whelp.Cost = engine.Cost{}
	deck := []engine.Card{whelp, pool["legendary_dragon"]}
	for len(deck) < 9 {
		deck = append(deck, ogre)
	}
	rs.DeckMin, rs.DeckMax = len(deck), len(deck)
	victims := slices.Repeat([]engine.Card{victim}, len(deck))
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rs, [2][]engine.Card{deck, victims}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		var failed error
		do := func(seat engine.PlayerID, id string) {
			if failed == nil {
				_, failed = applySkip(g, seat, id)
			}
		}
		hand := func(seat engine.PlayerID, id string) int {
			return slices.IndexFunc(g.View(seat).Me.Hand, func(c engine.Card) bool { return c.ID == id })
		}
		do(0, fmt.Sprintf("summon:%d:0:attack", hand(0, "dragon_whelp")))
		do(0, "end_turn")
		for i := range 2 {
			if i > 0 {
				do(0, "end_turn")
			}
			do(1, fmt.Sprintf("summon:%d:0:attack", hand(1, "victim")))
			do(1, "end_turn")
			do(0, "to_battle")
			do(0, "attack:0:0")
			do(0, "end_battle")
		}
		if failed != nil {
			continue
		}
		if u := g.View(0).Me.Field[0]; u == nil || len(u.CounterView) != 1 || u.CounterView[0].Count != 2 {
			continue
		}
		m, cs, _ := connect(t, g)
		return m, cs
	}
	t.Fatal("no seed plays the whelp scenario")
	return nil, nil
}

// TestCountersInAgentView: the agent's view of the human field carries the counters.
func TestCountersInAgentView(t *testing.T) {
	_, cs := whelpGame(t)
	state, _ := call(t, cs, "get_state", nil)
	want := `"counters":[{"kind":"growth","label":"Growth","count":2}]`
	if !strings.Contains(state, want) {
		t.Fatalf("get_state lacks %s:\n%s", want, state)
	}
}

// TestWhelpPrivateStepNoLeak: while the human's Whelp source step is open, no MCP result
// names the Legendary Dragon in hand or deck (the Whelp's own public effect text does).
func TestWhelpPrivateStepNoLeak(t *testing.T) {
	m, cs := whelpGame(t)
	mustPlay(t, m, 0, "activate:field:0")
	hv, _ := m.View(0)
	if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 {
		t.Fatalf("decision %+v, want the human's private step", hv.Decision)
	}
	publicText := "Legendary Dragon from your hand or deck"
	results := func() map[string]string {
		out := map[string]string{}
		for _, tool := range []string{"get_state", "legal_actions"} {
			out[tool], _ = call(t, cs, tool, nil)
		}
		out["history"], _ = call(t, cs, "get_history", map[string]any{"since_turn": 0})
		return out
	}
	for label, txt := range results() {
		txt = strings.ReplaceAll(txt, publicText, "")
		for _, s := range []string{"Legendary Dragon", "legendary_dragon"} {
			if strings.Contains(txt, s) {
				t.Errorf("%s names %q during the private step", label, s)
			}
		}
	}
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"options":[]`) {
		t.Errorf("get_state has no empty options: %s", state)
	}
}
