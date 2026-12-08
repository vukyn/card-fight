package effects

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-075: ctx.heal_opponent(n), Lua API v61, allowed where ctx.heal is.

func TestHealOpponentSandbox(t *testing.T) {
	r, l := loadTriggers(t, "function on_destroyed(ctx) ctx.heal_opponent(2) end\n", cards.TriggerDestroyed)
	api := &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if !reflect.DeepEqual(api.oppHealed, []int{2}) || len(api.healed) != 0 || l.text() != "" {
		t.Fatalf("opp healed %v, own healed %v, log %q", api.oppHealed, api.healed, l.text())
	}

	r, l = loadTriggers(t, "function on_field(ctx) ctx.heal_opponent(1) return 0 end\n", cards.TriggerOnField)
	api = &recAPI{}
	r.OnField(api, 0, probeAs(cards.TriggerOnField))
	if len(api.oppHealed) != 0 || !strings.Contains(l.text(), "heal_opponent is not allowed in on_field") {
		t.Fatalf("read-only hook: opp healed %v, log %q", api.oppHealed, l.text())
	}

	r, l = loadTriggers(t, "function on_destroyed(ctx) ctx.heal_opponent(100) end\n", cards.TriggerDestroyed)
	api = &recAPI{}
	r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
	if len(api.oppHealed) != 0 || !strings.Contains(l.text(), "heal_opponent: n must be an integer from 1 to 99") {
		t.Fatalf("bad n: opp healed %v, log %q", api.oppHealed, l.text())
	}
}

func TestBorrowedLuckData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["borrowed_luck"], meta["borrowed_luck"]
	if c.Name != "Borrowed Luck" || m.NameVI != "Vận May Vay Mượn" || m.Series.Code != "MYT" || m.No != 100 || m.Rarity != "common" || c.Faction != "" || !r.Handles("borrowed_luck") {
		t.Fatalf("identity %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellInstant || !slices.Equal(c.Effects, []engine.Effect{{Trigger: "cast", Text: "Draw 1 card. Your opponent heals 2 HP.", Draws: true}}) {
		t.Fatalf("kind %q effects %+v", c.Spell, c.Effects)
	}
}

func TestBorrowedLuckDrawsAndHealsOpponent(t *testing.T) {
	// StartHP is also the cap, so bring the opponent below full with Ember Imp first (the exact +2 and the
	// cap are pinned in internal/engine TestHealOpponent).
	g := mercDuel(t, shipped(t, "borrowed_luck", "ember_imp"), []engine.Card{ogre}, 16, 30)
	playHand(t, g, 0, "ember_imp", "summon:%d:0:attack")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "activate:field:0") // 1 damage: the opponent is at 29
	opp := g.View(0).Opponent.HP
	hand := len(g.View(0).Me.Hand)
	playHand(t, g, 0, "borrowed_luck", "cast:%d")
	v := g.View(0)
	if len(v.Me.Hand) != hand || v.Opponent.HP != min(opp+2, 30) {
		t.Fatalf("hand %d -> %d, opponent hp %d -> %d; want the spell replaced by a draw and the opponent healed (cap 30)", hand, len(v.Me.Hand), opp, v.Opponent.HP)
	}
}
