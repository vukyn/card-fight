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

// TestWeddingGiftStepNoLeak (EFX-061): while the human's wedding-gift step is open, no MCP result
// for the agent seat names its options (which say whether the hand or deck holds Mi Nuong); the
// decision shows as private with no options.
func TestWeddingGiftStepNoLeak(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	size := engine.DefaultRuleset().DeckMax
	human := []engine.Card{pool["son_tinh"], pool["nine_tusk_elephant"], pool["mi_nuong"], pool["mi_nuong"], pool["mi_nuong"]}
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
		idx := func(id string) int {
			return slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == id })
		}
		groom, gift := idx("son_tinh"), idx("nine_tusk_elephant")
		if groom < 0 || gift < 0 {
			continue
		}
		if _, err := applySkip(g, 0, fmt.Sprintf("summon:%d:0:attack", groom)); err != nil {
			t.Fatal(err)
		}
		gift = idx("nine_tusk_elephant")
		if _, err := applySkip(g, 0, fmt.Sprintf("cast:%d:0", gift)); err != nil {
			t.Fatal(err)
		}
		m, cs, _ := connect(t, g)
		hv, _ := m.View(0)
		if hv.Decision == nil || !hv.Decision.Private || hv.Decision.Decider != 0 || len(hv.Decision.Options) < 1 {
			t.Fatalf("decision %+v, want the human's private step", hv.Decision)
		}
		leaks := []string{"mi_nuong", "From hand", "From deck", "Từ tay", "Từ deck", "Bỏ qua", "choose:"}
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
	t.Fatal("no seed with seat 0 first holding Son Tinh and a gift")
}
