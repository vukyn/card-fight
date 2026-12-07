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

// TestRedRidingHoodStepNoLeak (CRD-011): while the human's Cô Bé step is open, no MCP result for the
// agent seat names its options (which say whether the hand or deck holds the Huntsman); the decision
// shows as private with no options.
func TestRedRidingHoodStepNoLeak(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	size := engine.DefaultRuleset().DeckMax
	human := []engine.Card{pool["little_red_riding_hood"], pool["huntsman"], pool["huntsman"], pool["huntsman"]}
	human = append(human, slices.Repeat([]engine.Card{{ID: "pad", Name: "Pad", ATK: 1, DEF: 1}}, size-len(human))...)
	bruisers := slices.Repeat([]engine.Card{{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}}, size)
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{human, bruisers}, seed, engine.WithEffects(runner))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		girl := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "little_red_riding_hood" })
		if girl < 0 {
			continue
		}
		for _, action := range []string{fmt.Sprintf("summon:%d:0:attack", girl), "end_turn"} {
			if _, err := applySkip(g, 0, action); err != nil {
				t.Fatal(err)
			}
		}
		for _, action := range []string{"summon:0:0:attack", "to_battle", "attack:0:0"} {
			if _, err := applySkip(g, 1, action); err != nil {
				t.Fatal(err)
			}
		}
		m, cs, _ := connect(t, g)
		hv, _ := m.View(0)
		if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 || len(hv.Decision.Options) < 1 {
			t.Fatalf("decision %+v, want the human's private step", hv.Decision)
		}
		// Cô Bé's own effect text names the Huntsman publicly; what must stay hidden is the huntsman option's card id and the zones.
		leaks := []string{`"huntsman"`, "From hand", "From deck", "Từ tay", "Từ deck", "Bỏ qua", "choose:"}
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
	t.Fatal("no seed with seat 0 first holding Little Red Riding Hood")
}
