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

// readyGame builds seat 0 (the human) with deck0 and seat 1 with a Bruiser deck, over a seed
// where seat 0 starts and ok holds for its opening hand, runs moves, and connects the MCP
// client. It reports the match and the agent's session.
// fixtureCards makes the synthetic cards the tests deal known to the runner: an option naming a card
// that is in neither the pool nor the tokens is dropped (WEB-024).
func fixtureCards(meta map[string]cards.CardMeta) {
	for _, id := range []string{"bruiser", "twig", "zqsecret1", "zqsecret2", "zqsecret3", "zqsecret4", "zqsecret5", "zqsecret6", "zqsecret7", "zqsecret8", "zqsecret9", "hcard1", "hcard2", "hcard3", "hcard4", "hcard5", "hcard6", "hcard7", "hcard8", "hcard9"} {
		meta[id] = cards.CardMeta{}
	}
}

func readyGame(t *testing.T, deck0 []engine.Card, ok func(g *engine.Game) bool, moves func(g *engine.Game, do func(seat engine.PlayerID, id string))) (*match.Match, *mcp.ClientSession) {
	t.Helper()
	_, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	fixtureCards(meta)
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	bruisers := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, len(deck0))
	rules := engine.DefaultRuleset()
	rules.DeckMin, rules.DeckMax = len(deck0), len(deck0)
	for seed := int64(1); seed < 400; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{deck0, bruisers}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || !ok(g) {
			continue
		}
		moves(g, func(seat engine.PlayerID, id string) {
			t.Helper()
			if _, err := applySkip(g, seat, id); err != nil {
				t.Fatalf("apply %d %s: %v", seat, id, err)
			}
		})
		m, cs, _ := connect(t, g)
		return m, cs
	}
	t.Fatal("no seed")
	return nil, nil
}

func handIndexOf(g *engine.Game, id string) int {
	return slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

// assertPrivateStepHidden checks the shared shape: the human's private step has options, no MCP
// result for the agent names any of leaks, and get_state shows a private decision with none.
func assertPrivateStepHidden(t *testing.T, m *match.Match, cs *mcp.ClientSession, source string, leaks []string) {
	t.Helper()
	hv, _ := m.View(0)
	if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 || hv.Decision.Card.ID != source || len(hv.Decision.Options) == 0 {
		t.Fatalf("decision %+v, want the human's private %s step with options", hv.Decision, source)
	}
	for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
		var args map[string]any
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, _ := call(t, cs, tool, args)
		for _, s := range leaks {
			if strings.Contains(txt, s) {
				t.Errorf("%s names %q during the human's private step: %s", tool, s, txt)
			}
		}
	}
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"options":[]`) || !strings.Contains(state, `"private":true`) {
		t.Errorf("get_state lacks a private decision with empty options: %s", state)
	}
}

// TestKnightsPagePrivateStepNoLeak: while the human's Knight's Page step is open, the agent
// learns neither the option labels nor the choose ids (they show the deck holds a Squire).
func TestKnightsPagePrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	var deck []engine.Card
	for range 15 {
		deck = append(deck, pool["knights_page"], pool["squire"])
	}
	m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "knights_page") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "knights_page")))
			do(0, "end_turn")
			for slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == "discard:0" }) {
				do(0, "discard:0")
			}
			do(1, "summon:0:0:attack")
			do(1, "to_battle")
			do(1, "attack:0:0")
		})
	assertPrivateStepHidden(t, m, cs, "knights_page", []string{"Tấn công, ô", "Phòng thủ, ô", "Bỏ qua", "choose:"})
}

// TestDragonMatriarchPrivateStepNoLeak: the same for the Matriarch's step, whose options name
// the zones that hold a Dragon Egg.
func TestDragonMatriarchPrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	matriarch := pool["dragon_matriarch"]
	matriarch.Cost = engine.Cost{} // summoned without its Hiến tế, as in the effects tests
	var deck []engine.Card
	for range 5 {
		deck = append(deck, matriarch)
	}
	for range 25 {
		deck = append(deck, pool["dragon_egg"])
	}
	m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "dragon_matriarch") >= 0 },
		func(g *engine.Game, do func(engine.PlayerID, string)) {
			do(0, fmt.Sprintf("summon:%d:0:attack", handIndexOf(g, "dragon_matriarch")))
			do(0, "end_turn")
			for slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == "discard:0" }) {
				do(0, "discard:0")
			}
			do(1, "end_turn")
			do(0, "activate:field:0")
		})
	assertPrivateStepHidden(t, m, cs, "dragon_matriarch", []string{"Từ tay, ô", "Từ deck, ô", "Bỏ qua", "choose:"})
}

// TestGoblinVillagePrivateStepNoLeak: the human's Goblin Village summon step is private. With a
// Goblin in hand the agent learns neither its name nor the choose ids; with none in hand the step
// still opens (only Bỏ qua for the human) and the agent sees the same empty private decision.
func TestGoblinVillagePrivateStepNoLeak(t *testing.T) {
	pool, _, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	cast := func(g *engine.Game, do func(engine.PlayerID, string)) {
		do(0, fmt.Sprintf("cast:%d", handIndexOf(g, "goblin_village")))
		do(0, "activate:env")
		do(0, "choose:summon")
	}
	t.Run("goblin in hand", func(t *testing.T) {
		var deck []engine.Card
		for range 15 {
			deck = append(deck, pool["goblin_village"], pool["goblin_scout"])
		}
		m, cs := readyGame(t, deck, func(g *engine.Game) bool {
			return handIndexOf(g, "goblin_village") >= 0 && handIndexOf(g, "goblin_scout") >= 0
		}, cast)
		assertPrivateStepHidden(t, m, cs, "goblin_village", []string{"Goblin Scout", "goblin_scout", "choose:"})
	})
	t.Run("no goblin in hand", func(t *testing.T) {
		var deck []engine.Card
		for range 15 {
			deck = append(deck, pool["goblin_village"], pool["slime"])
		}
		m, cs := readyGame(t, deck, func(g *engine.Game) bool { return handIndexOf(g, "goblin_village") >= 0 }, cast)
		hv, _ := m.View(0)
		if hv.Decision == nil || len(hv.Decision.Options) != 1 || hv.Decision.Options[0].ID != "skip" {
			t.Fatalf("human decision %+v, want only Bỏ qua", hv.Decision)
		}
		assertPrivateStepHidden(t, m, cs, "goblin_village", []string{"choose:"})
	})
}
