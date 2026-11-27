package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestCelestialDragonkinData pins the shipped card (RUL-013).
func TestCelestialDragonkinData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["celestial_dragonkin"], meta["celestial_dragonkin"]
	if c.Name != "Celestial Dragonkin" || m.NameVI != "Thiên Long Nhân" || m.No != 44 || m.Rarity != "rare" || c.Faction != "dragon" {
		t.Errorf("identity: %q %q no %d %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
	}
	if c.ATK != 3 || c.DEF != 3 || !c.Flying || len(c.Effects) != 0 {
		t.Errorf("stats %d/%d flying %v effects %+v", c.ATK, c.DEF, c.Flying, c.Effects)
	}
	if p := c.Cost.Presence; p == nil || *p != (engine.Presence{Faction: "dragon"}) || c.Cost.Sacrifice != 0 || c.Cost.HP != 0 {
		t.Errorf("cost %+v", c.Cost)
	}
	if len(m.Printings) != 2 || m.Printings[0].Style != "normal" || m.Printings[1].Style != "foil" || m.Printings[0].Image != "celestial_dragonkin.webp" || m.Printings[1].Image != "celestial_dragonkin.webp" {
		t.Errorf("printings %+v", m.Printings)
	}
}

// TestCelestialDragonkinInGame: it needs a Rồng on the field, then attacks the HP past a monster.
func TestCelestialDragonkinInGame(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "dragon_egg", "celestial_dragonkin", "sprout", "sprout", "sprout"),
		shipped(t, "bulwark", "bulwark", "bulwark", "bulwark", "bulwark"))
	summon := "summon:%d:1:attack"
	if legalHas(g, "summon:"+itoa(handOf(g, 0, "celestial_dragonkin"))+":1:attack") {
		t.Fatalf("summonable with no Rồng on the field: %v", actionIDs(g.LegalActions(0)))
	}
	playHand(t, g, 0, "dragon_egg", "summon:%d:0:defense")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "bulwark", "summon:%d:0:defense")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "celestial_dragonkin", summon)
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	ids := actionIDs(g.LegalActions(0))
	if !slices.Contains(ids, "attack:1:0") || !slices.Contains(ids, "attack:1:direct") {
		t.Fatalf("attacks %v, want a monster target and a direct one", ids)
	}
	if slices.Index(ids, "attack:1:direct") < slices.Index(ids, "attack:1:0") {
		t.Fatalf("direct must be listed after monster targets: %v", ids)
	}
	before := g.View(0).Opponent.HP
	mustApply(t, g, 0, "attack:1:direct")
	if got := g.View(0).Opponent.HP; got != before-3 {
		t.Fatalf("HP %d -> %d, want -3", before, got)
	}
}
