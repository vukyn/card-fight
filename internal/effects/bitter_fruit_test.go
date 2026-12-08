package effects

import (
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-090: Bitter Fruit (MYT 101) turns the opponent's heals into damage while it stands.

func TestBitterFruitData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["bitter_fruit"], meta["bitter_fruit"]
	if c.Name != "Bitter Fruit" || m.NameVI != "Trái Đắng" || m.Series.Code != "MYT" || m.No != 102 || m.Rarity != "rare" || c.Faction != "" {
		t.Fatalf("identity: %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellContinuous || len(c.Effects) != 0 || r.Handles("bitter_fruit") {
		t.Fatalf("kind: %+v (a continuous spell with card data only, no script)", c)
	}
	if c.Continuous != (engine.ContinuousStats{Turns: 5, OppHealToDamage: true}) {
		t.Fatalf("continuous %+v", c.Continuous)
	}
	if c.Text != "Lasts 5 turns. While this card is on the field, each time your opponent heals HP, they lose that much HP instead." ||
		m.ViResolved.Text != "Tồn tại 5 lượt. Khi lá này trên sân, mỗi lần đối thủ hồi HP, họ mất số HP đó thay vì hồi." {
		t.Fatalf("text %q, vi %q", c.Text, m.ViResolved.Text)
	}
}

// The owner casts Fireball, then Borrowed Luck: its "opponent heals 2" costs the opponent 2.
func TestBitterFruitTurnsBorrowedLuckIntoDamage(t *testing.T) {
	g := spellDuel(t, shipped(t, "bitter_fruit", "fireball", "borrowed_luck"), nil)
	playHand(t, g, 0, "bitter_fruit", "cast:%d")
	playHand(t, g, 0, "fireball", "cast:%d")
	opp := g.View(0).Opponent.HP
	evs := playHand(t, g, 0, "borrowed_luck", "cast:%d")
	if got := g.View(0).Opponent.HP; got != opp-2 {
		t.Fatalf("opponent hp %d -> %d, want 2 lost", opp, got)
	}
	var dmg []engine.Event
	for _, e := range evs {
		switch e.Type {
		case engine.EvHeal:
			t.Fatalf("heal event %+v under Bitter Fruit", e)
		case engine.EvDamage:
			dmg = append(dmg, e)
		}
	}
	if len(dmg) != 1 || dmg[0].Player != 1 || dmg[0].Amount != 2 || dmg[0].Card == nil || dmg[0].Card.ID != "bitter_fruit" {
		t.Fatalf("damage events %+v, want 2 to seat 1 from bitter_fruit", dmg)
	}
}

// The owner's own heals stay heals.
func TestBitterFruitOwnHealStays(t *testing.T) {
	g := mercDuel(t, shipped(t, "bitter_fruit", "volcanic_burst", "forest_rain"), nil, 16, 30)
	playHand(t, g, 0, "bitter_fruit", "cast:%d")
	playHand(t, g, 0, "volcanic_burst", "cast:%d") // pays 2
	playHand(t, g, 0, "forest_rain", "cast:%d")
	if v := g.View(0); v.Me.HP != 30 || v.Opponent.HP != 25 {
		t.Fatalf("hp me %d opponent %d; want 30 (healed back) and 25", v.Me.HP, v.Opponent.HP)
	}
}
