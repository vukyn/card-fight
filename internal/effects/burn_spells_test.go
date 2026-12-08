package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-088: ctx.damage in on_cast ships Fireball (BAS 71) and Volcanic Burst (MYT 98).

func TestBurnSpellsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	for _, w := range []struct {
		id, name, vi, series, rarity, text string
		no                                 int
	}{
		{"fireball", "Fireball", "Hoả Cầu", "BAS", "common", "Deal 3 damage to your opponent.", 71},
		{"volcanic_burst", "Volcanic Burst", "Núi Lửa Phun", "MYT", "rare", "Pay 2 HP: deal 5 damage to your opponent.", 98},
	} {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.vi || m.Series.Code != w.series || m.No != w.no || m.Rarity != w.rarity || c.Faction != "" || !r.Handles(w.id) ||
			!c.IsSpell() || c.Spell != engine.SpellInstant {
			t.Errorf("%s identity: %+v meta %+v", w.id, c, m)
		}
		if !slices.Equal(c.Effects, []engine.Effect{{Trigger: engine.TriggerCast, Text: w.text}}) {
			t.Errorf("%s effects %+v", w.id, c.Effects)
		}
	}
}

func TestFireballDeals3(t *testing.T) {
	g := spellDuel(t, shipped(t, "fireball"), nil)
	me, opp := g.View(0).Me.HP, g.View(0).Opponent.HP
	playHand(t, g, 0, "fireball", "cast:%d")
	if v := g.View(0); v.Opponent.HP != opp-3 || v.Me.HP != me {
		t.Fatalf("hp me %d -> %d, opponent %d -> %d; want 3 to the opponent", me, v.Me.HP, opp, v.Opponent.HP)
	}
}

func TestVolcanicBurstPays2Deals5(t *testing.T) {
	g := mercDuel(t, shipped(t, "volcanic_burst"), nil, 16, 30)
	playHand(t, g, 0, "volcanic_burst", "cast:%d")
	if v := g.View(0); v.Me.HP != 28 || v.Opponent.HP != 25 {
		t.Fatalf("hp me %d opponent %d; want 28 and 25", v.Me.HP, v.Opponent.HP)
	}
	// At 2 HP it cannot be cast: the cost never kills its caster.
	g = mercDuel(t, shipped(t, "volcanic_burst"), nil, 16, 2)
	if legalHasPrefix(g, "cast:") {
		t.Fatalf("cast listed at 2 HP: %v", actionIDs(g.LegalActions(0)))
	}
}
