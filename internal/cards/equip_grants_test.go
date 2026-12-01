package cards

import (
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestEquipDEFAndFlyingLoaded (EFX-061): def and flying: true are grants, alone or together.
func TestEquipDEFAndFlyingLoaded(t *testing.T) {
	cases := map[string]engine.EquipStats{
		"    equip: {def: 3}\n":                       {DEF: 3},
		"    equip: {flying: true}\n":                 {Flying: true},
		"    equip: {atk: 1, def: 9, flying: true}\n": {ATK: 1, DEF: 9, Flying: true},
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
}

func TestEquipDEFOutOfRange(t *testing.T) {
	for _, data := range []string{"    equip: {atk: 1, def: 0}\n", "    equip: {atk: 1, def: 10}\n", "    equip: {atk: 1, def: -1}\n"} {
		if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", data, textLine))); err == nil {
			t.Fatalf("%q loaded", data)
		}
	}
}

func TestEquipFlyingFalseIsNoGrant(t *testing.T) {
	if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("equip", "    equip: {flying: false}\n", textLine))); err == nil {
		t.Fatal("flying: false alone loaded")
	}
}
