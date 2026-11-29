package engine_test

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/effects"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// TestPrivateOfferDropsWhenFieldFilledMeanwhile: two offers of one shipped card are queued for
// one owner while a slot is free; answering the first fills the last slot, so the second finds
// the field full when its first (private) step would open. It must not open at all: nothing
// to answer publicly, no open event, so the opponent learns nothing about hand or deck. With one
// slot the engine's placement (WEB-023) skips the slot step and asks only for the stance.
func TestPrivateOfferDropsWhenFieldFilledMeanwhile(t *testing.T) {
	pool, meta, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	runner, err := effects.Load("../../data/cards/effects", meta, tokens)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, card, trigger, step, fill string
		answers                         []string
	}{
		{"dragon egg", "dragon_egg", "destroyed", "source", "dragon_whelp",
			[]string{"choose:hand", "choose:attack"}},
		{"goblin queen", "goblin_queen", "per_turn", "card", "goblin_warrior",
			[]string{"choose:card:goblin_warrior", "choose:attack"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			rules := engine.DefaultRuleset()
			rules.MaxField = 1
			deck := make([]engine.Card, rules.DeckSize)
			for i := range deck {
				deck[i] = pool[c.fill]
			}
			g, err := engine.New(rules, [2][]engine.Card{deck, slices.Clone(deck)}, 1, engine.WithEffects(runner))
			if err != nil {
				t.Fatal(err)
			}
			enginetest.Start(t, g)
			owner := g.Current()
			card := pool[c.card]
			g.QueueStepOfferForTest(owner, card, c.trigger, c.step, true)
			g.QueueStepOfferForTest(owner, card, c.trigger, c.step, true)
			if d := g.View(owner).Decision; d == nil || !d.Private {
				t.Fatalf("first offer did not open: %+v", d)
			}
			var last []engine.Event
			for _, a := range c.answers {
				last = applyOK(t, g, owner, a)
			}
			if d := g.View(owner).Decision; d != nil {
				t.Fatalf("second offer opened on a full field: %+v", d)
			}
			for _, e := range last {
				if e.Type == engine.EvDecision && e.Detail == "open" {
					t.Fatalf("decision opened after the last answer: %+v", e)
				}
			}
		})
	}
}

func applyOK(t *testing.T, g *engine.Game, p engine.PlayerID, id string) []engine.Event {
	t.Helper()
	evts, err := g.Apply(p, id)
	if err != nil {
		t.Fatalf("apply %d %s: %v", p, id, err)
	}
	return evts
}
