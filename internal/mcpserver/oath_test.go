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

// TestOathStepsNoLeak (EFX-093): while the human's Oath of Two Blades steps are open, no MCP result
// for the agent names their options (whether the hand holds a material, whether the hand or the
// deck holds Knight Commander); each step shows as private with no options.
func TestOathStepsNoLeak(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	free := func(id string) engine.Card {
		c := pool[id]
		c.Cost = engine.Cost{}
		return c
	}
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = 16, 16
	human := []engine.Card{pool["oath_of_two_blades"], free("elite_swordsman"), free("elite_swordsman"), free("dark_knight"), pool["knight_commander"], pool["knight_commander"]}
	human = append(human, slices.Repeat([]engine.Card{{ID: "pad", Name: "Pad", ATK: 1, DEF: 1}}, 16-len(human))...)
	bruisers := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, 16)
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{human, bruisers}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		hand := func() []engine.Card { return g.View(0).Me.Hand }
		count := func(id string) int {
			n := 0
			for _, c := range hand() {
				if c.ID == id {
					n++
				}
			}
			return n
		}
		// The hand holds both Elites, the Dark Knight, the spell and one Commander; the other Commander stays in the deck.
		if count("elite_swordsman") != 2 || count("dark_knight") != 1 || count("oath_of_two_blades") != 1 || count("knight_commander") != 1 {
			continue
		}
		idx := func(id string) int { return slices.IndexFunc(hand(), func(c engine.Card) bool { return c.ID == id }) }
		for _, step := range []struct {
			p  engine.PlayerID
			id string
		}{{0, fmt.Sprintf("summon:%d:0:attack", idx("elite_swordsman"))}, {0, "end_turn"}, {1, "end_turn"}} {
			if _, err := applySkip(g, step.p, step.id); err != nil {
				t.Fatal(err)
			}
		}
		if count("knight_commander") != 1 {
			continue // the turn's draw took the deck's Commander
		}
		if _, err := applySkip(g, 0, fmt.Sprintf("cast:%d", idx("oath_of_two_blades"))); err != nil {
			t.Fatal(err)
		}
		m, cs, _ := connect(t, g)
		assertPrivate := func(stage string, wantOptions []string) {
			t.Helper()
			hv, _ := m.View(0)
			var got []string
			if hv.Decision != nil {
				for _, o := range hv.Decision.Options {
					got = append(got, o.ID)
				}
			}
			if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 || !slices.Equal(got, wantOptions) {
				t.Fatalf("%s: decision %+v, want the human's private step %v", stage, hv.Decision, wantOptions)
			}
			leaks := []string{"Swordsman from your hand", "Swordsman trên tay", "From hand", "From deck", "Từ tay", "Từ deck", "choose:"}
			for _, tool := range []string{"get_state", "legal_actions", "get_history"} {
				var args map[string]any
				if tool == "get_history" {
					args = map[string]any{"since_turn": 0}
				}
				txt, _ := call(t, cs, tool, args)
				for _, s := range leaks {
					if strings.Contains(txt, s) {
						t.Errorf("%s: %s names %q during the human's private step: %s", stage, tool, s, txt)
					}
				}
			}
			state, _ := call(t, cs, "get_state", nil)
			if !strings.Contains(state, `"options":[]`) || !strings.Contains(state, `"private":true`) {
				t.Errorf("%s: get_state lacks a private decision with empty options: %s", stage, state)
			}
		}
		assertPrivate("elite step", []string{"slot:0", "hand"})
		mustPlay(t, m, 0, "choose:slot:0")
		assertPrivate("commander step", []string{"hand", "deck"})
		mustPlay(t, m, 0, "choose:deck")
		return
	}
	t.Fatal("no seed with seat 0 first holding the Oath hand")
}
