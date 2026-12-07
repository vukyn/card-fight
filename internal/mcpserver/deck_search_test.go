package mcpserver

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestDeckSearchStepNoLeak (EFX-058): while the human's Cao Lo search step is open, no MCP result
// for the agent seat names the options (which say whether the deck holds the Nỏ Thần); the
// decision shows as private with no options.
func TestDeckSearchStepNoLeak(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	size := engine.DefaultRuleset().DeckMax
	human := append(slices.Repeat([]engine.Card{pool["cao_lo"]}, size/2), slices.Repeat([]engine.Card{pool["divine_crossbow"]}, size-size/2)...)
	bruisers := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, size)
	for seed := int64(1); seed < 500; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{human, bruisers}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		hand := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "cao_lo" })
		if hand < 0 {
			continue
		}
		if _, err := applySkip(g, 0, "summon:"+string(rune('0'+hand))+":0:attack"); err != nil {
			t.Fatal(err)
		}
		m, cs, _ := connect(t, g)
		hv, _ := m.View(0)
		if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 || len(hv.Decision.Options) != 2 {
			t.Fatalf("decision %+v, want the human's private step with take and skip", hv.Decision)
		}
		leaks := []string{"card:divine_crossbow", "Nỏ Thần", "Take Divine Crossbow", "Lấy", "Bỏ qua", "choose:"}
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
		return
	}
	t.Fatal("no seed with seat 0 first holding Cao Lo")
}
