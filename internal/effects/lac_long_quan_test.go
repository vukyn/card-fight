package effects

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// RUL-019: Lạc Long Quân, the first card whose Hiến tế weighs its own matching monsters more.

func TestLacLongQuanData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	c, m := pool["lac_long_quan"], meta["lac_long_quan"]
	if c.Name != "Lac Long Quan" || m.NameVI != "Lạc Long Quân" || m.Series.Code != "MYT" || m.No != 17 ||
		m.Rarity != "legendary" || c.Faction != "lac_hong" || c.ATK != 8 || c.DEF != 7 || !r.Handles("lac_long_quan") {
		t.Fatalf("identity: %+v meta %+v", c, m)
	}
	weight := engine.MatchWeight{Match: engine.Presence{Faction: "lac_hong"}, Weight: 2}
	if c.Cost.Sacrifice != 2 || c.Cost.HP != 0 || c.Cost.Presence != nil || c.Cost.SacrificeMatch != nil ||
		c.Cost.SacrificeAll != nil || c.Cost.SacrificeWeight == nil || *c.Cost.SacrificeWeight != weight {
		t.Fatalf("cost %+v weight %+v", c.Cost, c.Cost.SacrificeWeight)
	}
	if len(c.Effects) != 1 || c.Effects[0].Trigger != cards.TriggerOnField || len(m.Loc.Effects) != 1 ||
		m.Loc.Effects[0].VI != "Mọi quái Phe Lạc Hồng khác trên sân của bạn +1 ATK." ||
		m.Loc.Effects[0].EN != "Every other Lac Hong faction monster on your field gets +1 ATK." ||
		m.Effects.Script != "lac_long_quan.lua" {
		t.Fatalf("effects %+v loc %+v meta %+v", c.Effects, m.Loc.Effects, m.Effects)
	}
	var styles []string
	for _, p := range m.Printings {
		styles = append(styles, p.Style)
		if p.Image != "lac_long_quan.webp" {
			t.Errorf("printing %s image %q, want lac_long_quan.webp", p.Style, p.Image)
		}
	}
	if !slices.Equal(styles, []string{"normal", "foil", "fullart"}) {
		t.Fatalf("printings %v", styles)
	}
}

// TestLacLongQuanGrantsOtherLacHong: +1 ATK to another own Lạc Hồng monster, never to itself or a
// monster of no faction.
func TestLacLongQuanGrantsOtherLacHong(t *testing.T) {
	pool, r := loadReal(t)
	g := auraGame(t, r, auraDeck(pool, "lac_long_quan", "lac_lord"), func(p *play) {
		needHand(p, "lac_long_quan", "lac_lord", "ogre")
		p.summon(0, "lac_long_quan", 0)
		p.nextTurn()
		p.summon(0, "lac_lord", 1)
		p.nextTurn()
		p.summon(0, "ogre", 2)
	})
	if self, lord, ogre := auraAt(g, 0), auraAt(g, 1), auraAt(g, 2); self != 0 || lord != 1 || ogre != 0 {
		t.Fatalf("auras Lac Long Quan %d, Lac Lord %d, Ogre %d; want 0, 1, 0", self, lord, ogre)
	}
}

// TestLacLongQuanSacrificeSets: with its printed cost, one Lạc Hồng monster pays alone; a Lạc Hồng
// monster plus another one is never listed (it has a spare).
func TestLacLongQuanSacrificeSets(t *testing.T) {
	pool, r := loadReal(t)
	d0 := auraDeck(pool, "lac_long_quan", "lac_lord")
	d0[0] = pool["lac_long_quan"] // keeps its Hiến tế
	g := auraGame(t, r, d0, func(p *play) {
		needHand(p, "lac_long_quan", "lac_lord", "ogre")
		p.summon(0, "lac_lord", 0)
		p.nextTurn()
		p.summon(0, "ogre", 1)
		p.nextTurn()
	})
	prefix := fmt.Sprintf("summon:%d:", handIndex(g, "lac_long_quan"))
	sets := map[string]bool{}
	for _, a := range g.LegalActions(0) {
		if strings.HasPrefix(a.ID, prefix) {
			sets[fmt.Sprint(a.Sacrifice)] = true
		}
	}
	if len(sets) != 1 || !sets["[0]"] {
		t.Fatalf("Lac Long Quan sacrifice sets %v, want only [0] (Lac Lord alone)", sets)
	}
}
