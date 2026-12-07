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

// eliteGame plays the human (seat 0) through: an Ogre on turn 1, then on turn 3 the evolution
// card (`evolved`) sacrificing the Ogre, in slot 0. The agent keeps a strong Bruiser on its
// field. `prepare` runs on the human's turn 3 after the summon; `ok` filters seeds.
func eliteGame(t *testing.T, evolved string, prepare func(do func(engine.PlayerID, string)), ok func(g *engine.Game) bool, attackEvolved bool) (*match.Match, *mcp.ClientSession) {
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
	ogre := engine.Card{ID: "ogre", Name: "Ogre", ATK: 1, DEF: 1, Printing: "foil"}
	bruiser := engine.Card{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}
	deck := []engine.Card{pool[evolved], pool["squire"], pool["squire"], pool["squire"], pool["squire"]}
	for len(deck) < 10 {
		deck = append(deck, ogre)
	}
	rs.DeckMin, rs.DeckMax = len(deck), len(deck)
	agentDeck := slices.Repeat([]engine.Card{bruiser}, len(deck))
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rs, [2][]engine.Card{deck, agentDeck}, seed, engine.WithEffects(runner))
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
		do(0, fmt.Sprintf("summon:%d:0:defense", hand(0, "ogre")))
		do(0, "end_turn")
		do(1, fmt.Sprintf("summon:%d:0:attack", hand(1, "bruiser")))
		do(1, "end_turn")
		if failed != nil || hand(0, evolved) < 0 {
			continue
		}
		do(0, fmt.Sprintf("summon:%d:0:defense:0", hand(0, evolved)))
		if prepare != nil {
			prepare(do)
		}
		if attackEvolved {
			do(0, "end_turn")
			do(1, "to_battle")
			do(1, "attack:0:0")
		}
		if failed != nil || (ok != nil && !ok(g)) {
			continue
		}
		m, cs, _ := connect(t, g)
		return m, cs
	}
	t.Fatal("no seed plays the scenario")
	return nil, nil
}

// TestDarkKnightExtraAttacksInAgentView: the agent's view of the human field carries extra_attacks.
func TestDarkKnightExtraAttacksInAgentView(t *testing.T) {
	_, cs := eliteGame(t, "dark_knight", func(do func(engine.PlayerID, string)) {
		do(0, "activate:field:0")
	}, nil, false)
	state, _ := call(t, cs, "get_state", nil)
	if !strings.Contains(state, `"extra_attacks":1`) {
		t.Fatalf("get_state lacks extra_attacks:\n%s", state)
	}
}

// TestElitePrivateStepNoLeak: while the human Elite's source step is open, no MCP result names a
// Squire in hand or deck (only the public card text and the public graveyard may).
func TestElitePrivateStepNoLeak(t *testing.T) {
	m, cs := eliteGame(t, "elite_swordsman", nil, func(g *engine.Game) bool {
		v := g.View(0)
		if v.Decision == nil || !v.Decision.Private || v.Decision.Decider != 0 {
			return false
		}
		return slices.ContainsFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == "squire" })
	}, true)
	hv, _ := m.View(0)
	if hv.Decision == nil || !hv.Decision.Private {
		t.Fatalf("decision %+v, want the human's private step", hv.Decision)
	}
	publicText := "Squire"
	for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
		args := map[string]any(nil)
		if tool == "get_history" {
			args = map[string]any{"since_turn": 0}
		}
		txt, _ := call(t, cs, tool, args)
		// strip only the Elite's public effect text; no Squire is in any graveyard here
		txt = strings.ReplaceAll(txt, "Special Summon 1 Squire from your hand, graveyard or deck.", "")
		for _, s := range []string{publicText, "squire"} {
			if strings.Contains(txt, s) {
				t.Errorf("%s names %q during the private step: %s", tool, s, txt)
			}
		}
	}
}

// TestDarkElfReviveInAgentView: the human's Dark Elf comes back from the graveyard; the agent's
// history shows the `summon` with from "grave" (a public move, the graveyard is public).
func TestDarkElfReviveInAgentView(t *testing.T) {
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
	rs.MaxHand = 1
	deck := slices.Repeat([]engine.Card{pool["dark_elf"]}, 10)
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
		var failed error
		do := func(seat engine.PlayerID, id string) {
			if failed == nil {
				_, failed = applySkip(g, seat, id)
			}
		}
		do(0, "end_turn")
		for failed == nil && len(g.View(0).Me.Hand) > rs.MaxHand {
			do(0, "discard:0")
		}
		do(1, "end_turn")
		for failed == nil && len(g.View(1).Me.Hand) > rs.MaxHand {
			do(1, "discard:0")
		}
		do(0, "activate:grave:0")
		do(0, "choose:slot:0") // several free slots: the public slot decision
		if failed != nil {
			continue
		}
		_, cs, _ := connect(t, g)
		hist, _ := call(t, cs, "get_history", map[string]any{"since_turn": 0})
		if !strings.Contains(hist, `"from":"grave"`) || !strings.Contains(hist, `"summon"`) {
			t.Fatalf("history lacks the grave summon:\n%s", hist)
		}
		state, _ := call(t, cs, "get_state", nil)
		if !strings.Contains(state, "Dark Elf") {
			t.Fatalf("state lacks Dark Elf on the human field:\n%s", state)
		}
		return
	}
	t.Fatal("no seed plays the scenario")
}
