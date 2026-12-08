package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-089: Nightmare Room (MYT 113) adds 1 to each effect damage the opponent takes while it stands.

func TestNightmareRoomData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["nightmare_room"], meta["nightmare_room"]
	if c.Name != "Nightmare Room" || m.NameVI != "Phòng Ác Mộng" || m.Series.Code != "MYT" || m.No != 113 || m.Rarity != "epic" || c.Faction != "" {
		t.Fatalf("identity: %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellContinuous || len(c.Effects) != 0 || r.Handles("nightmare_room") {
		t.Fatalf("kind: %+v (a continuous spell with card data only, no script)", c)
	}
	if c.Continuous != (engine.ContinuousStats{Turns: 5, OppEffectDamageBonus: 1}) {
		t.Fatalf("continuous %+v", c.Continuous)
	}
	if c.Text != "Lasts 5 turns. Each time your opponent takes damage from another effect: they take 1 more." ||
		m.ViResolved.Text != "Tồn tại 5 lượt. Mỗi khi đối thủ nhận sát thương từ hiệu ứng khác: đối thủ nhận thêm 1." {
		t.Fatalf("text %q, vi %q", c.Text, m.ViResolved.Text)
	}
}

// The owner casts the Room, then Volcanic Burst: the 2 HP cost is paid as is, the 5 damage becomes 6.
func TestNightmareRoomRaisesVolcanicBurst(t *testing.T) {
	g := mercDuel(t, shipped(t, "nightmare_room", "volcanic_burst"), nil, 16, 30)
	playHand(t, g, 0, "nightmare_room", "cast:%d")
	evs := playHand(t, g, 0, "volcanic_burst", "cast:%d")
	if v := g.View(0); v.Me.HP != 28 || v.Opponent.HP != 24 {
		t.Fatalf("hp me %d opponent %d; want 28 (cost only) and 24 (5 + 1)", v.Me.HP, v.Opponent.HP)
	}
	var dmg []engine.Event
	for _, e := range evs {
		if e.Type == engine.EvDamage {
			dmg = append(dmg, e)
		}
	}
	if len(dmg) != 2 || dmg[0].Amount != 5 || dmg[0].Card == nil || dmg[0].Card.ID != "volcanic_burst" ||
		dmg[1].Player != 1 || dmg[1].Amount != 1 || dmg[1].Card == nil || dmg[1].Card.ID != "nightmare_room" {
		t.Fatalf("damage events %+v, want 5 from volcanic_burst then 1 from nightmare_room", dmg)
	}
}

// Lua API v68: a script reads ctx.damage's total, the Room's extra included. The probe deals 2
// (3 lost under the Room), then deals what the first call returned: 3 more plus 1, 7 in all.
func TestNightmareRoomDamageReturnSeenByScript(t *testing.T) {
	src := "function on_cast(ctx)\n  local n = ctx.damage(2)\n  ctx.damage(n)\nend\n"
	meta := map[string]cards.CardMeta{"burner": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerCast}}}}
	r, err := Load(writeScript(t, "s.lua", src), meta, nil)
	if err != nil {
		t.Fatal(err)
	}
	room, _ := loadReal(t)
	burner := engine.Card{ID: "burner", Name: "Burner", Type: engine.CardTypeSpell, Spell: engine.SpellInstant,
		Effects: []engine.Effect{{Trigger: cards.TriggerCast, Text: "x"}}}
	rules := engine.DefaultRuleset()
	rules.StartHand, rules.MaxHand = 9, 12
	rules.DeckMin, rules.DeckMax = 10, 10
	var d0 []engine.Card
	for range 5 {
		d0 = append(d0, room["nightmare_room"], burner)
	}
	for seed := int64(1); seed < 500; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, cardsOf(pad, 10)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || handOf(g, 0, "nightmare_room") < 0 || handOf(g, 0, "burner") < 0 {
			continue
		}
		playHand(t, g, 0, "nightmare_room", "cast:%d")
		playHand(t, g, 0, "burner", "cast:%d")
		if hp := g.View(0).Opponent.HP; hp != rules.StartHP-7 {
			t.Fatalf("opponent hp %d, want %d (3, then the returned 3 plus 1)", hp, rules.StartHP-7)
		}
		return
	}
	t.Fatal("no seed deals both cards to the first player")
}
