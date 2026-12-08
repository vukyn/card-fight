package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-089: Nightmare Room (MYT 111) adds 1 to each effect damage the opponent takes while it stands.

func TestNightmareRoomData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["nightmare_room"], meta["nightmare_room"]
	if c.Name != "Nightmare Room" || m.NameVI != "Phòng Ác Mộng" || m.Series.Code != "MYT" || m.No != 111 || m.Rarity != "epic" || c.Faction != "" {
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
