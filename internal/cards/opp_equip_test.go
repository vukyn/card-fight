package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestOppEquipLoaded (EFX-068): target: opponent takes a negative ATK and/or a lock condition.
func TestOppEquipLoaded(t *testing.T) {
	cases := map[string]engine.EquipStats{
		"    equip: {target: opponent, atk: -2}\n":                  {ATK: -2, Opponent: true},
		"    equip: {target: opponent, atk: -9, faction: tay_du}\n": {ATK: -9, Opponent: true, Faction: "tay_du"},
	}
	for data, want := range cases {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", data, err)
		}
		if got := pool["x"].Equip; got != want {
			t.Fatalf("%q: equip = %+v, want %+v", data, got, want)
		}
	}
	data := "    equip: {target: opponent, atk: -2, lock_attack_while: {name: \"Tang Sanzang\"}}\n"
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
	if err != nil {
		t.Fatal(err)
	}
	e := pool["x"].Equip
	if !e.Opponent || e.ATK != -2 || e.LockAttackWhile == nil || *e.LockAttackWhile != (engine.Presence{Name: "Tang Sanzang"}) {
		t.Fatalf("equip %+v", e)
	}
	data = "    equip: {target: opponent, lock_attack_while: {faction: tay_du}}\n"
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine))); err != nil {
		t.Fatalf("lock alone: %v", err)
	}
}

func TestOppEquipInvalid(t *testing.T) {
	cases := map[string]string{
		"    equip: {target: self, atk: 1}\n":                                        "target",
		"    equip: {atk: -2}\n":                                                     "out of range",
		"    equip: {target: opponent, atk: 2}\n":                                    "out of range",
		"    equip: {target: opponent, atk: -10}\n":                                  "out of range",
		"    equip: {target: opponent}\n":                                            "needs",
		"    equip: {target: opponent, atk: -2, def: 1}\n":                           "only",
		"    equip: {target: opponent, atk: -2, undying: 1}\n":                       "only",
		"    equip: {target: opponent, atk: -2, taunt: true}\n":                      "only",
		"    equip: {target: opponent, atk: -2, flying: true}\n":                     "only",
		"    equip: {target: opponent, atk: -2, immune_effect_destroy: true}\n":      "only",
		"    equip: {target: opponent, atk: -2, bonus: {name: A, atk: 1}}\n":         "only",
		"    equip: {atk: 1, lock_attack_while: {name: A}}\n":                        "lock_attack_while",
		"    equip: {target: opponent, lock_attack_while: {name: A, contains: B}}\n": "exactly one",
	}
	for data, want := range cases {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine)))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: err %v, want it to mention %q", data, err, want)
		}
	}
}
