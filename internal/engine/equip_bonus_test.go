package engine

import "testing"

// TestEquipBonusByName: an equip's bonus adds only to the unit whose card name matches (EFX-056).
func TestEquipBonusByName(t *testing.T) {
	g := setup(t)
	wukong := &Unit{Card: Card{ID: "w", Name: "Sun Wukong", ATK: 3, DEF: 1}, Stance: StanceAttack}
	bajie := &Unit{Card: Card{ID: "b", Name: "Zhu Bajie", ATK: 3, DEF: 1}, Stance: StanceAttack}
	g.setField(0, wukong, bajie)
	staff := Card{ID: "staff", Name: "Staff", Type: CardTypeSpell, Spell: SpellEquip,
		Equip: EquipStats{ATK: 2, Bonus: &EquipBonus{Name: "Sun Wukong", ATK: 2}}, Text: "t"}
	g.equipOn(0, 0, 0, staff)
	g.equipOn(0, 1, 1, staff)
	if got := g.effectiveATK(0, 0); got != 7 {
		t.Fatalf("Sun Wukong atk = %d, want 7", got)
	}
	if got := g.effectiveATK(0, 1); got != 5 {
		t.Fatalf("Zhu Bajie atk = %d, want 5", got)
	}
	for i, want := range []int{4, 2} {
		v := g.View(0).Me.Field[i]
		if v.ATKAura != want {
			t.Errorf("slot %d atk_aura = %d, want %d", i, v.ATKAura, want)
		}
	}
}
