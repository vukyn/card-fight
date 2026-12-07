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

// TestLuckyRummagePrivateNoLeak: while the human decides which card Lucky Rummage discards, the agent
// sees the decision with no options, and no MCP result names a card in the human's hand.
func TestLuckyRummagePrivateNoLeak(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	fixtureCards(meta)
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
	rs.DeckMin, rs.DeckMax = len(deck), len(deck)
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
		if _, err := applySkip(g, 0, fmt.Sprintf("cast:%d", i)); err != nil {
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

// TestLuckyRummageAgentCastsThroughMCP: the agent seat casts Lucky Rummage through the MCP play tool
// (cast:<idx>, then choose:<id>). While the agent decides, the human's view carries the decision
// with no options and names none of the agent's hand cards.
func TestLuckyRummageAgentCastsThroughMCP(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	fixtureCards(meta)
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
	rs.DeckMin, rs.DeckMax = len(agentDeck), len(agentDeck)
	humanDeck := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, len(agentDeck))
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rs, [2][]engine.Card{humanDeck, agentDeck}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 {
			if _, err := applySkip(g, 0, "end_turn"); err != nil {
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

// agentFieldSpellGame returns a game where the agent (seat 1) holds the shipped cards in ids
// plus plain monsters, on its own turn in Main 1. The human's deck is all one monster.
func agentFieldSpellGame(t *testing.T, ids ...string) *engine.Game {
	t.Helper()
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	fixtureCards(meta)
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	rs := engine.DefaultRuleset()
	rs.StartHand = 9
	rs.MaxHand = 12
	var agentDeck []engine.Card
	for _, id := range ids {
		agentDeck = append(agentDeck, pool[id])
	}
	for len(agentDeck) < 14 {
		agentDeck = append(agentDeck, engine.Card{ID: "twig", Name: "Twig", ATK: 1, DEF: 1})
	}
	rs.DeckMin, rs.DeckMax = len(agentDeck), len(agentDeck)
	humanDeck := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, len(agentDeck))
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rs, [2][]engine.Card{humanDeck, agentDeck}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 {
			if _, err := applySkip(g, 0, "end_turn"); err != nil {
				t.Fatal(err)
			}
		}
		if g.Current() == 1 && agentHandIdx(g, "twig") >= 0 && !slices.ContainsFunc(ids, func(id string) bool { return agentHandIdx(g, id) < 0 }) {
			return g
		}
	}
	t.Fatal("no seed gives the agent the turn")
	return nil
}

func agentHandIdx(g *engine.Game, id string) int {
	return slices.IndexFunc(g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

// TestAgentCastsEquipThroughMCP: the agent seat summons a monster and casts Iron Sword on it with
// `play cast:<hand>:<slot>`; the human's view shows the equip and the extra ATK.
func TestAgentCastsEquipThroughMCP(t *testing.T) {
	g := agentFieldSpellGame(t, "iron_sword")
	_, cs, _ := connect(t, g)
	play := func(id string) {
		t.Helper()
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"}); isErr {
			t.Fatalf("%s refused: %s", id, txt)
		}
	}
	play(fmt.Sprintf("summon:%d:0:attack", agentHandIdx(g, "twig")))
	if !slices.ContainsFunc(g.LegalActions(1), func(a engine.Action) bool {
		return a.ID == fmt.Sprintf("cast:%d:0", agentHandIdx(g, "iron_sword"))
	}) {
		t.Fatalf("equip cast not legal: %+v", g.LegalActions(1))
	}
	play(fmt.Sprintf("cast:%d:0", agentHandIdx(g, "iron_sword")))
	hv := g.View(0)
	if hv.Opponent.Spells[0] == nil || hv.Opponent.Spells[0].Card.ID != "iron_sword" || hv.Opponent.Spells[0].EquipTo != 0 {
		t.Fatalf("human view spells %+v", hv.Opponent.Spells)
	}
	if u := hv.Opponent.Field[0]; u.Card.ATK+u.ATKBonus+u.ATKAura != 3 {
		t.Fatalf("equipped ATK %+v, want 1+2", u)
	}
}

// TestGustPublicDecision: Gust's decision is public, so the human (not the decider) sees the
// same option ids and labels (from the caster's side) as the agent.
func TestGustPublicDecision(t *testing.T) {
	g := agentFieldSpellGame(t, "iron_sword", "gust")
	_, cs, _ := connect(t, g)
	play := func(id string) {
		t.Helper()
		if txt, isErr := call(t, cs, "play", map[string]any{"action_id": id, "reason": "r"}); isErr {
			t.Fatalf("%s refused: %s", id, txt)
		}
	}
	if slices.ContainsFunc(g.LegalActions(1), func(a engine.Action) bool {
		return strings.HasPrefix(a.ID, fmt.Sprintf("cast:%d", agentHandIdx(g, "gust")))
	}) {
		t.Fatal("gust castable with no spell on the field")
	}
	play(fmt.Sprintf("summon:%d:0:attack", agentHandIdx(g, "twig")))
	play(fmt.Sprintf("cast:%d:0", agentHandIdx(g, "iron_sword")))
	play(fmt.Sprintf("cast:%d", agentHandIdx(g, "gust")))
	av, hv := g.View(1).Decision, g.View(0).Decision
	if av == nil || hv == nil || av.Private || hv.Private || av.Decider != 1 || hv.Decider != 1 {
		t.Fatalf("agent %+v human %+v, want one public decision decided by seat 1", av, hv)
	}
	if len(av.Options) != 1 || av.Options[0].ID != "p1:0" || av.Options[0].Label != "Iron Sword (của bạn)" {
		t.Fatalf("agent options %+v", av.Options)
	}
	if fmt.Sprint(av.Options) != fmt.Sprint(hv.Options) {
		t.Fatalf("human options %+v differ from agent's %+v", hv.Options, av.Options)
	}
	play("choose:p1:0")
	if v := g.View(0); v.Opponent.Spells[0] != nil || v.Opponent.Field[0].ATKAura != 0 {
		t.Fatalf("equip not destroyed: %+v", v.Opponent.Spells)
	}
}
