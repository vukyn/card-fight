package cards

import (
	"reflect"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// shippedEquip loads the shipped pool and checks one faction equip's card data and printings.
func shippedEquip(t *testing.T, id, name, nameVI, rarity, text string, no int, equip engine.EquipStats) {
	t.Helper()
	pool, meta, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, ok := pool[id]
	if !ok {
		t.Fatalf("%s is not in the pool", id)
	}
	m := meta[id]
	if c.Name != name || m.NameVI != nameVI || m.No != no || m.Rarity != rarity || c.Faction != equip.Faction {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if !c.IsSpell() || c.Spell != engine.SpellEquip || !reflect.DeepEqual(c.Equip, equip) || c.Text != text || len(c.Effects) != 0 {
		t.Fatalf("spell %q equip %+v text %q effects %+v", c.Spell, c.Equip, c.Text, c.Effects)
	}
	img := id + ".webp"
	if len(m.Printings) != 3 || m.Printings[0] != (Printing{Style: "normal", Image: img}) || m.Printings[1] != (Printing{Style: "foil", Image: img}) || m.Printings[2] != (Printing{Style: "fullart", Image: img}) {
		t.Fatalf("printings %+v, want normal, foil and fullart with image %s", m.Printings, img)
	}
}

func TestDragonScaleArmorLoaded(t *testing.T) {
	shippedEquip(t, "dragon_scale_armor", "Dragon Scale Armor", "Giáp Vảy Rồng", "rare",
		"Equip only to a Dragon monster. The equipped monster has Undying (1).", 7,
		engine.EquipStats{Undying: 1, Faction: "dragon"})
}

func TestGoblinAxeLoaded(t *testing.T) {
	shippedEquip(t, "goblin_axe", "Goblin Axe", "Rìu Goblin", "common",
		"Equip only to a Goblin monster. The equipped monster gets +2 ATK for each other Goblin monster on your field (max +4).", 20,
		engine.EquipStats{Faction: "goblin", PerAlly: &engine.EquipPerAlly{Faction: "goblin", ATK: 2, Max: 4}})
}
