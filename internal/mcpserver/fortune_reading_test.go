package mcpserver

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestFortuneReadingAgentCastsThroughMCP: the agent seat casts Fortune Reading through the MCP play
// tool and answers choose:top:<pos>. While its decision is open the human's view carries the three
// revealed cards; afterwards the reveal is gone in both views and the agent's hand grew by one.
func TestFortuneReadingAgentCastsThroughMCP(t *testing.T) {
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
	agentDeck := []engine.Card{pool["fortune_reading"]}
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
		i := slices.IndexFunc(g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == "fortune_reading" })
		if g.Current() != 1 || i < 0 {
			continue
		}
		_, cs, _ := connect(t, g)
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": fmt.Sprintf("cast:%d", i), "reason": "r"}); isErr {
			t.Fatalf("agent cast refused: %s", txt)
		}
		av, hv := g.View(1), g.View(0)
		if av.Decision == nil || av.Decision.Decider != 1 || av.Decision.Private || av.Decision.Step != "pick" {
			t.Fatalf("agent decision %+v, want a public pick", av.Decision)
		}
		if len(hv.Opponent.Revealed) != 3 || len(av.Me.Revealed) != 3 {
			t.Fatalf("human sees %+v, agent %+v, want three revealed cards", hv.Opponent.Revealed, av.Me.Revealed)
		}
		for n, rc := range hv.Opponent.Revealed {
			if rc.Pos != av.Me.Revealed[n].Pos || rc.Card.ID != av.Me.Revealed[n].Card.ID {
				t.Errorf("views disagree at %d: %+v vs %+v", n, rc, av.Me.Revealed[n])
			}
		}
		if hv.Decision == nil || len(hv.Decision.Options) != len(av.Decision.Options) {
			t.Errorf("human sees decision %+v, want the public options", hv.Decision)
		}
		picked := av.Me.Revealed[2]
		handBefore := len(av.Me.Hand)
		answer := fmt.Sprintf("choose:top:%d", picked.Pos)
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": answer, "reason": "r"}); isErr {
			t.Fatalf("agent %s refused: %s", answer, txt)
		}
		av, hv = g.View(1), g.View(0)
		if av.Decision != nil || av.Me.Revealed != nil || hv.Opponent.Revealed != nil {
			t.Errorf("reveal or decision left: %+v %+v %+v", av.Decision, av.Me.Revealed, hv.Opponent.Revealed)
		}
		if len(av.Me.Hand) != handBefore+1 || av.Me.Hand[len(av.Me.Hand)-1].ID != picked.Card.ID {
			t.Errorf("agent hand %d (was %d), last %+v, want %q", len(av.Me.Hand), handBefore, av.Me.Hand[len(av.Me.Hand)-1], picked.Card.ID)
		}
		return
	}
	t.Fatal("no seed puts Fortune Reading in the agent's opening hand")
}
