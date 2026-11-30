package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

func TestEquipBonusLoaded(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {atk: 2, bonus: {name: \"Sun Wukong\", atk: 2}}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	want := engine.EquipStats{ATK: 2, Bonus: &engine.EquipBonus{Name: "Sun Wukong", ATK: 2}}
	got := pool["x"].Equip
	if got.ATK != want.ATK || got.Bonus == nil || *got.Bonus != *want.Bonus {
		t.Fatalf("equip = %+v", got)
	}
}

func TestEquipBonusRejected(t *testing.T) {
	long := strings.Repeat("a", 41)
	cases := map[string]string{
		"atk 0":       "    equip: {atk: 2, bonus: {name: A, atk: 0}}\n",
		"atk 10":      "    equip: {atk: 2, bonus: {name: A, atk: 10}}\n",
		"no name":     "    equip: {atk: 2, bonus: {atk: 2}}\n",
		"no atk":      "    equip: {atk: 2, bonus: {name: A}}\n",
		"long name":   "    equip: {atk: 2, bonus: {name: " + long + ", atk: 2}}\n",
		"bonus alone": "    equip: {bonus: {name: A, atk: 2}}\n",
	}
	for name, data := range cases {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
		if err == nil {
			t.Errorf("%s: loaded", name)
			continue
		}
		if name == "bonus alone" && !strings.Contains(err.Error(), "needs equip: {atk}") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
