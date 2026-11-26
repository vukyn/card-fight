package mcpserver

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestLuckyRummagePrivateNoLeak: while the human decides which card Lục túi discards, the agent
// sees the decision with no options, and no MCP result names a card in the human's hand.
func TestLuckyRummagePrivateNoLeak(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 5
	rs.MaxHand = 10
	deck := []engine.Card{pool["lucky_rummage"]}
	for i := 1; i <= 9; i++ {
		deck = append(deck, engine.Card{ID: fmt.Sprintf("zqsecret%d", i), Name: fmt.Sprintf("Zqname%d", i), ATK: 1, DEF: 1})
	}
	rs.DeckSize = len(deck)
	agentDeck := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, len(deck))
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rs, [2][]engine.Card{deck, agentDeck}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		i := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "lucky_rummage" })
		if i < 0 {
			continue
		}
		if _, err := g.Apply(0, fmt.Sprintf("cast:%d", i)); err != nil {
			t.Fatal(err)
		}
		hv := g.View(0)
		if hv.Decision == nil || !hv.Decision.Private || len(hv.Decision.Options) == 0 {
			t.Fatalf("decision %+v, want the human's private options", hv.Decision)
		}
		_, cs, _ := connect(t, g)
		state, _ := call(t, cs, "get_state", nil)
		if !strings.Contains(state, `"options":[]`) || !strings.Contains(state, `"private":true`) {
			t.Fatalf("agent's decision view lacks private + empty options:\n%s", state)
		}
		for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
			var args map[string]any
			if tool == "get_history" {
				args = map[string]any{"since_turn": 0}
			}
			txt, _ := call(t, cs, tool, args)
			for _, c := range hv.Me.Hand {
				if strings.HasPrefix(c.ID, "zqsecret") && (strings.Contains(txt, c.ID) || strings.Contains(txt, c.Name)) {
					t.Errorf("%s names human hand card %s during the private step: %s", tool, c.ID, txt)
				}
			}
			if strings.Contains(txt, "choose:zqsecret") {
				t.Errorf("%s lists the human's choose ids: %s", tool, txt)
			}
		}
		return
	}
	t.Fatal("no seed plays the scenario")
}

// TestLuckyRummageAgentCastsThroughMCP: the agent seat casts Lục túi through the MCP play tool
// (cast:<idx>, then choose:<id>). While the agent decides, the human's view carries the decision
// with no options and names none of the agent's hand cards.
func TestLuckyRummageAgentCastsThroughMCP(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 5
	rs.MaxHand = 10
	agentDeck := []engine.Card{pool["lucky_rummage"]}
	for i := 1; i <= 9; i++ {
		agentDeck = append(agentDeck, engine.Card{ID: fmt.Sprintf("zqsecret%d", i), Name: fmt.Sprintf("Zqname%d", i), ATK: 1, DEF: 1})
	}
	rs.DeckSize = len(agentDeck)
	humanDeck := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, len(agentDeck))
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rs, [2][]engine.Card{humanDeck, agentDeck}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 {
			if _, err := g.Apply(0, "end_turn"); err != nil {
				t.Fatal(err)
			}
		}
		i := slices.IndexFunc(g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == "lucky_rummage" })
		if g.Current() != 1 || i < 0 {
			continue
		}
		_, cs, _ := connect(t, g)
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": fmt.Sprintf("cast:%d", i), "reason": "r"}); isErr {
			t.Fatalf("agent cast refused: %s", txt)
		}
		av := g.View(1)
		if av.Decision == nil || av.Decision.Decider != 1 || !av.Decision.Private || len(av.Decision.Options) == 0 {
			t.Fatalf("agent decision %+v, want its private options", av.Decision)
		}
		hv := g.View(0)
		if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 1 || len(hv.Decision.Options) != 0 {
			t.Fatalf("human sees decision %+v, want private with no options", hv.Decision)
		}
		raw, err := json.Marshal(hv)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"options":[]`) {
			t.Errorf("human view lacks options: []:\n%s", raw)
		}
		for _, c := range av.Me.Hand {
			if strings.HasPrefix(c.ID, "zqsecret") && (strings.Contains(string(raw), c.ID) || strings.Contains(string(raw), c.Name)) {
				t.Errorf("human view names agent hand card %s: %s", c.ID, raw)
			}
		}
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": "choose:" + av.Decision.Options[0].ID, "reason": "r"}); isErr {
			t.Fatalf("agent choose refused: %s", txt)
		}
		if g.View(1).Decision != nil {
			t.Fatalf("decision still open after the choice: %+v", g.View(1).Decision)
		}
		return
	}
	t.Fatal("no seed plays the scenario")
}
