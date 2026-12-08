package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-055 card 10, the one faction-less card buildable with today's engine.
func TestWanderingScholarData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, ok := pool["wandering_scholar"]
	if !ok {
		t.Fatal("wandering_scholar is not in the pool")
	}
	m := meta["wandering_scholar"]
	if c.Name != "Wandering Scholar" || m.NameVI != "Học Giả Lang Thang" || m.No != 62 || m.Rarity != "common" || c.Faction != "" ||
		c.ATK != 1 || c.DEF != 1 || c.Cost != (engine.Cost{}) || !r.Handles("wandering_scholar") {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	want := engine.Effect{Trigger: cards.TriggerPerTurn, Text: "Sacrifice this monster, draw 2 cards.", Draws: true}
	if len(c.Effects) != 1 || c.Effects[0] != want {
		t.Fatalf("effects %+v, want %+v", c.Effects, want)
	}
}

// Activating it sacrifices it (no destroy, so no Bị phá) and draws 2 at once, with no decision.
func TestWanderingScholarSacrificesAndDraws(t *testing.T) {
	g := spellDuel(t, shipped(t, "wandering_scholar"), nil)
	playHand(t, g, 0, "wandering_scholar", "summon:%d:0:attack")
	hand := len(g.View(0).Me.Hand)
	evs := mustApply(t, g, 0, "activate:field:0")
	draws, sacrificed := 0, false
	for _, e := range evs {
		switch e.Type {
		case engine.EvDraw:
			if e.Player == 0 {
				draws++
			}
		case engine.EvSacrifice:
			sacrificed = sacrificed || (e.Card != nil && e.Card.ID == "wandering_scholar")
		case engine.EvDestroy:
			t.Fatalf("a sacrifice is not a destroy: %+v", e)
		}
	}
	v := g.View(0)
	if draws != 2 || !sacrificed || len(v.Me.Hand) != hand+2 || v.Me.Field[0] != nil || v.Decision != nil {
		t.Fatalf("draws %d sacrificed %v hand %d (was %d) slot0 %+v decision %+v", draws, sacrificed, len(v.Me.Hand), hand, v.Me.Field[0], v.Decision)
	}
	if n := len(v.Me.Discard); n == 0 || v.Me.Discard[n-1].ID != "wandering_scholar" {
		t.Fatalf("discard %+v, want the Scholar on top", v.Me.Discard)
	}
}
