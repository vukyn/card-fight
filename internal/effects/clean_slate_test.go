package effects

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-087: ctx.discard_hand(player), Lua API v62, only in on_cast; Clean Slate (MYT 100).

func TestDiscardHandSandbox(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) local n = ctx.discard_hand(1) ctx.draw(1, n) end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if !reflect.DeepEqual(api.handDiscards, []engine.PlayerID{1}) || l.text() != "" {
		t.Fatalf("hand discards %v, log %q", api.handDiscards, l.text())
	}
	r, l = loadTriggers(t, "function on_destroyed(ctx) ctx.discard_hand(0) end\n", cards.TriggerDestroyed)
	api = &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if len(api.handDiscards) != 0 || !strings.Contains(l.text(), "discard_hand is only allowed in on_cast") {
		t.Fatalf("on_destroyed: discards %v, log %q", api.handDiscards, l.text())
	}
	r, l = loadTriggers(t, "function on_cast(ctx) ctx.discard_hand(2) end\n", cards.TriggerCast)
	api = &recAPI{}
	r.OnCast(api, 0, spellCard())
	if len(api.handDiscards) != 0 || !strings.Contains(l.text(), "discard_hand: player must be an integer from 0 to 1") {
		t.Fatalf("bad player: discards %v, log %q", api.handDiscards, l.text())
	}
}

func TestCleanSlateData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["clean_slate"], meta["clean_slate"]
	if c.Name != "Clean Slate" || m.NameVI != "Làm Lại Từ Đầu" || m.Series.Code != "MYT" || m.No != 101 || m.Rarity != "rare" || c.Faction != "" || !r.Handles("clean_slate") {
		t.Fatalf("identity %+v meta %+v", c, m)
	}
	want := []engine.Effect{{Trigger: "cast", Text: "Both players discard their whole hand, then each draws as many cards as they discarded (max 5).", Draws: true}}
	if !c.IsSpell() || c.Spell != engine.SpellInstant || !slices.Equal(c.Effects, want) {
		t.Fatalf("kind %q effects %+v", c.Spell, c.Effects)
	}
}

func TestCleanSlateRefreshesBothHands(t *testing.T) {
	g := spellDuel(t, shipped(t, "clean_slate"), nil)
	me, opp := g.View(0).Me, g.View(0).Opponent
	playHand(t, g, 0, "clean_slate", "cast:%d")
	v := g.View(0)
	mine := len(me.Hand) - 1 // the spell left the hand first
	if len(v.Me.Hand) != min(mine, 5) || len(v.Me.Discard) != len(me.Discard)+1+mine {
		t.Fatalf("caster hand %d -> %d, graveyard %d -> %d; want %d discarded and redrawn", len(me.Hand), len(v.Me.Hand), len(me.Discard), len(v.Me.Discard), mine)
	}
	if v.Opponent.HandCount != min(opp.HandCount, 5) || len(v.Opponent.Discard) != len(opp.Discard)+opp.HandCount {
		t.Fatalf("opponent hand %d -> %d, graveyard %d -> %d", opp.HandCount, v.Opponent.HandCount, len(opp.Discard), len(v.Opponent.Discard))
	}
}

func TestCleanSlateNeedsAnotherCard(t *testing.T) {
	pool, r := loadReal(t)
	d := append([]engine.Card{pool["clean_slate"]}, fillers(9)...)
	alone := rummageGame(t, r, d, 1, 10, func(g *engine.Game) bool {
		h := g.View(0).Me.Hand
		return len(h) == 1 && h[0].ID == "clean_slate"
	})
	if legalHasPrefix(alone, "cast:") {
		t.Fatalf("cast listed with only the spell in hand: %v", actionIDs(alone.LegalActions(0)))
	}
}
