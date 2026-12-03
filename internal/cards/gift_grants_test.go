package cards

import (
	"strings"
	"testing"
)

// CRD-022: equip data water_immune is a grant of its own, and an equip may list Tiêu diệt (kill).
func TestEquipWaterImmuneLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {water_immune: true}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if e := pool["x"].Equip; !e.WaterImmune {
		t.Fatalf("equip %+v", e)
	}
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {target: opponent, atk: -1, water_immune: true}\n", textLine))); err == nil || !strings.Contains(err.Error(), "only") {
		t.Fatalf("an opponent equip took water_immune: %v", err)
	}
}

func TestShippedWeddingGifts(t *testing.T) {
	pool, _, _, err := LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	el, ro, ho := pool["nine_tusk_elephant"], pool["nine_spur_rooster"], pool["nine_mane_horse"]
	if !el.Equip.WaterImmune || el.Equip.ImmuneEffectDestroy {
		t.Fatalf("elephant %+v", el.Equip)
	}
	if !ro.Equip.ImmuneEffectDestroy || !ro.HasTrigger(TriggerKill) || !ro.HasTrigger(TriggerEquipAttached) {
		t.Fatalf("rooster %+v %+v", ro.Equip, ro.Effects)
	}
	if ho.Equip.WaterImmune || ho.Equip.ImmuneEffectDestroy || !ho.HasTrigger(TriggerEquipAttached) {
		t.Fatalf("horse %+v %+v", ho.Equip, ho.Effects)
	}
	for _, c := range []string{"nine_tusk_elephant", "nine_spur_rooster", "nine_mane_horse"} {
		if e := pool[c].Equip; e.ATK != 2 || e.DEF != 2 || e.Faction != "lac_hong" {
			t.Fatalf("%s base %+v", c, e)
		}
	}
}
