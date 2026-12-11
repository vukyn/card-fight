package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-040: Heavenly Soldier follows a Tây Du summon down from the hand (engine rule, card data).
// CRD-041: its Xuống mộ takes any Phe Tây Du card but itself from the deck (heavenly_soldier.lua).

func TestHeavenlySoldierGraveyardSearchesTayDu(t *testing.T) {
	pool, r := loadReal(t)
	soldier := pool["heavenly_soldier"]
	api := &recAPI{private: true, deck: []engine.Card{pool["peach_of_immortality"], soldier, pool["tang_sanzang"]}}
	r.OnGraveyard(api, 0, soldier)
	if api.offers != 1 {
		t.Fatalf("offers %d, want 1", api.offers)
	}
	opts := r.ChoiceOptions(api, 0, soldier, cards.TriggerGraveyard)
	ids := make([]string, 0, len(opts))
	for _, o := range opts {
		ids = append(ids, o.ID)
	}
	// Every Tây Du card of the deck (any kind) except another Heavenly Soldier, plus skip.
	if !slices.Equal(ids, []string{"card:peach_of_immortality", "card:tang_sanzang", "skip"}) {
		t.Fatalf("options %v", ids)
	}
	if len(api.deckFilters) == 0 || api.deckKinds[0] != "card" || api.deckFilters[0] != (engine.DeckFilter{Faction: "tay_du"}) {
		t.Fatalf("deck query kinds %v filters %+v, want card + faction tay_du", api.deckKinds, api.deckFilters)
	}
	r.OnChoice(api, 0, soldier, cards.TriggerGraveyard, "card:peach_of_immortality")
	r.OnChoice(api, 0, soldier, cards.TriggerGraveyard, "card:heavenly_soldier")
	if !slices.Equal(api.searched, []string{"peach_of_immortality"}) {
		t.Fatalf("searched %v, want the Peach only", api.searched)
	}
	// With no Tây Du card left in the deck the step still opens, with skip only.
	empty := &recAPI{private: true}
	r.OnGraveyard(empty, 0, soldier)
	if opts := r.ChoiceOptions(empty, 0, soldier, cards.TriggerGraveyard); empty.offers != 1 || len(opts) != 1 || opts[0].ID != "skip" {
		t.Fatalf("offers %d options %+v, want one step with skip only", empty.offers, opts)
	}
}

// TestHeavenlySoldierInGame: the shipped cards end to end. Tang lands, the Soldier in the hand is
// asked and comes down (its Hiện diện is not paid again); sacrificed later, its Xuống mộ takes the second Tang (a Tây Du card) from the deck.
func TestHeavenlySoldierInGame(t *testing.T) {
	pool, r := loadReal(t)
	big := engine.Card{ID: "big", Name: "Big", ATK: 7, DEF: 7, Cost: engine.Cost{Sacrifice: 1}}
	d0 := fill([]engine.Card{free(pool, "tang_sanzang"), pool["heavenly_soldier"], big, free(pool, "tang_sanzang")}, ogre, 10)
	g := auraGame(t, r, d0, func(p *play) {
		needHand(p, "tang_sanzang", "heavenly_soldier", "big")
		// The second Tang must still be in the deck for the search.
		tangs := 0
		for _, c := range p.g.View(0).Me.Hand {
			if c.ID == "tang_sanzang" {
				tangs++
			}
		}
		if p.err == nil && tangs > 1 {
			p.err = fmt.Errorf("both Tangs in hand")
		}
		p.summon(0, "tang_sanzang", 0)
		if p.err == nil {
			d := p.g.View(0).Decision
			if d == nil || d.Trigger != engine.FollowSummonKeyword || d.Card.ID != "heavenly_soldier" || !d.Private {
				p.err = fmt.Errorf("decision %+v, want the follow question", d)
			}
		}
		p.do(0, "choose:follow:1:attack")
		if p.err == nil && (p.g.View(0).Me.Field[1] == nil || p.g.View(0).Me.Field[1].Card.ID != "heavenly_soldier") {
			p.err = fmt.Errorf("soldier not on slot 1")
		}
		p.nextTurn()
		p.do(0, fmt.Sprintf("summon:%d:1:attack:1", handIndex(p.g, "big")))
		if p.err == nil {
			d := p.g.View(0).Decision
			if d == nil || d.Trigger != cards.TriggerGraveyard || d.Card.ID != "heavenly_soldier" || !d.Private {
				p.err = fmt.Errorf("decision %+v, want the Soldier's Xuống mộ search", d)
			}
		}
		p.do(0, "choose:card:tang_sanzang")
	})
	if handIndex(g, "tang_sanzang") < 0 {
		t.Fatalf("Tang not searched: hand %v", g.View(0).Me.Hand)
	}
	if v := g.View(1).Decision; v != nil {
		t.Fatalf("decision left open %+v", v)
	}
}
