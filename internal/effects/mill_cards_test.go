package effects

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-084: ctx.mill_opp(n) (Lua API v65); Bookworm, Hungry Ghost, Whirlpool (MYT 106-108); a continuous
// spell's opp_turn_start.

func TestMillOppSandbox(t *testing.T) {
	r, l := loadTriggers(t, "function on_destroyed(ctx) ctx.mill_opp(2) end\n", cards.TriggerDestroyed)
	api := &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if !reflect.DeepEqual(api.oppMills, []int{2}) || l.text() != "" {
		t.Fatalf("mills %v, log %q", api.oppMills, l.text())
	}
	r, l = loadTriggers(t, "function on_field(ctx) ctx.mill_opp(1) return 0 end\n", cards.TriggerOnField)
	api = &recAPI{}
	r.OnField(api, 0, probeAs(cards.TriggerOnField))
	if len(api.oppMills) != 0 || !strings.Contains(l.text(), "mill_opp is not allowed in on_field") {
		t.Fatalf("read-only: mills %v, log %q", api.oppMills, l.text())
	}
	r, l = loadTriggers(t, "function on_destroyed(ctx) ctx.mill_opp(6) end\n", cards.TriggerDestroyed)
	api = &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if len(api.oppMills) != 0 || !strings.Contains(l.text(), "mill_opp: n must be an integer from 1 to 5") {
		t.Fatalf("n 6: mills %v, log %q", api.oppMills, l.text())
	}
}

func TestMillCardsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	cases := []struct {
		id, name, vi, rarity, trigger string
		no                            int
	}{
		{"bookworm", "Bookworm", "Mọt Sách", "common", "summoned", 106},
		{"hungry_ghost", "Hungry Ghost", "Ma Đói", "rare", "per_turn", 107},
		{"whirlpool", "Whirlpool", "Xoáy Nước", "rare", "opp_turn_start", 108},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.vi || m.Series.Code != "MYT" || m.No != w.no || m.Rarity != w.rarity || c.Faction != "" || !r.Handles(w.id) {
			t.Errorf("%s identity %+v meta %+v", w.id, c, m)
		}
		if len(c.Effects) != 1 || c.Effects[0].Trigger != w.trigger {
			t.Errorf("%s effects %+v", w.id, c.Effects)
		}
	}
	if w := pool["whirlpool"]; w.Spell != engine.SpellContinuous || w.Continuous.Turns != 3 {
		t.Errorf("whirlpool %q turns %d", w.Spell, w.Continuous.Turns)
	}
}

func TestBookwormMillsThreeOnSummon(t *testing.T) {
	g := spellDuel(t, shipped(t, "bookworm"), nil)
	opp := g.View(0).Opponent
	playHand(t, g, 0, "bookworm", "summon:%d:0:attack")
	v := g.View(0).Opponent
	if v.DeckCount != opp.DeckCount-3 || len(v.Discard) != len(opp.Discard)+3 {
		t.Fatalf("opponent deck %d -> %d, graveyard %d -> %d; want 3 milled", opp.DeckCount, v.DeckCount, len(opp.Discard), len(v.Discard))
	}
}

func TestHungryGhostMillsTwo(t *testing.T) {
	g := spellDuel(t, shipped(t, "hungry_ghost"), nil)
	playHand(t, g, 0, "hungry_ghost", "summon:%d:0:defense")
	opp := g.View(0).Opponent
	mustApply(t, g, 0, "activate:field:0")
	v := g.View(0).Opponent
	if v.DeckCount != opp.DeckCount-2 || len(v.Discard) != len(opp.Discard)+2 {
		t.Fatalf("opponent deck %d -> %d; want 2 milled", opp.DeckCount, v.DeckCount)
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("second activation listed the same turn")
	}
}

func TestWhirlpoolMillsAtOpponentTurnStart(t *testing.T) {
	g := spellDuel(t, shipped(t, "whirlpool"), nil)
	playHand(t, g, 0, "whirlpool", "cast:%d")
	before := g.View(0).Opponent.DeckCount
	evs := mustApply(t, g, 0, "end_turn")
	v := g.View(0)
	// The opponent draws 1 for the turn, then Whirlpool mills 2.
	if v.Opponent.DeckCount != before-3 {
		t.Fatalf("opponent deck %d -> %d, want the draw and 2 milled", before, v.Opponent.DeckCount)
	}
	mills := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvMill && e.Player == 1 })
	draw := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvDraw && e.Player == 1 })
	if mills < 0 || draw < 0 || mills < draw {
		t.Fatalf("mill at %d, draw at %d: want the mill after the opponent's draw", mills, draw)
	}
}
