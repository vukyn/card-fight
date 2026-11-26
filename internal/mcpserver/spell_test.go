package mcpserver

import (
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
