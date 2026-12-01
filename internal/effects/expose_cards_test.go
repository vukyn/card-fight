package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-063: My Chau and Fiery Golden Eyes through the real runner.

// handSet plays seat's first hand card with this id as set:<idx>.
func (p *play) handSet(seat engine.PlayerID, id string) {
	i := slices.IndexFunc(p.g.View(seat).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	if i < 0 && p.err == nil {
		p.err = fmt.Errorf("no %s in seat %d's hand", id, seat)
	}
	p.do(seat, fmt.Sprintf("set:%d", i))
}

func TestMyChauExposesOwnSets(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["my_chau"], pool["vine_trap"]}, cardsOf(ogre, 10)...)
	g := elfGame(t, r, d0, cardsOf(ogre, 12), 30, func(p *play) {
		needHand(p, "my_chau", "vine_trap")
		p.handSet(0, "vine_trap")
	}, always)
	if s := g.View(1).Opponent.Spells[0]; s == nil || s.Card.ID != "" {
		t.Fatalf("set card visible before My Chau: %+v", s)
	}
	i := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "my_chau" })
	evs := mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:defense", i))
	if s := g.View(1).Opponent.Spells[0]; s.Card.ID != "vine_trap" || !s.Exposed || !s.FaceDown {
		t.Fatalf("not exposed: %+v", s)
	}
	var logged bool
	for _, e := range engine.ViewEvents(evs, 1) {
		logged = logged || (e.Type == engine.EvExpose && e.Card != nil && e.Card.ID == "vine_trap")
	}
	if !logged {
		t.Fatalf("no expose event: %+v", evs)
	}
}

func TestMyChauLeavesPearl(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnDestroyed(api, 0, pool["my_chau"])
	if !slices.Contains(api.placed, "token:pearl_token:") {
		t.Fatalf("placed %v", api.placed)
	}
	if b := r.OnField(&recAPI{}, 0, pool["my_chau"]); b.Self != 0 || b.Others != 0 {
		t.Fatalf("aura %+v", b)
	}
}

func TestFieryGoldenEyesRevealsSummonerSets(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["vine_trap"]}, cardsOf(ogre, 11)...)
	d1 := append([]engine.Card{pool["fiery_golden_eyes"]}, cardsOf(ogre, 11)...)
	g := elfGame(t, r, d0, d1, 30, func(p *play) {
		needHand(p, "vine_trap")
		p.handSet(0, "vine_trap")
		p.do(0, "end_turn")
		if !slices.ContainsFunc(p.g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == "fiery_golden_eyes" }) && p.err == nil {
			p.err = fmt.Errorf("no eyes in hand")
		}
		p.handSet(1, "fiery_golden_eyes")
		p.do(1, "end_turn")
		p.summon(0, "ogre", 0)
	}, func(g *engine.Game) bool { return legalHas2(g, 1, "choose:trap:0") })
	mustApply(t, g, 1, "choose:trap:0")
	if s := g.View(1).Opponent.Spells[0]; s.Card.ID != "vine_trap" || !s.Exposed || !s.FaceDown {
		t.Fatalf("not revealed: %+v", s)
	}
}

// The gate stays closed while the opponent has no face-down card.
func TestFieryGoldenEyesGate(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["fiery_golden_eyes"]
	none := &recAPI{spellCards: []engine.SpellRef{{Player: 0, Zone: "0", FaceDown: true}}}
	if r.CanTriggerSummon(none, 0, card, engine.SummonInfo{}) {
		t.Fatal("opened on its owner's own face-down card")
	}
	some := &recAPI{spellCards: []engine.SpellRef{{Player: 1, Zone: "1", FaceDown: true}}}
	if !r.CanTriggerSummon(some, 0, card, engine.SummonInfo{}) {
		t.Fatal("closed with an opponent's face-down card")
	}
}

func legalHas2(g *engine.Game, seat engine.PlayerID, id string) bool {
	for _, a := range g.LegalActions(seat) {
		if a.ID == id {
			return true
		}
	}
	return false
}
