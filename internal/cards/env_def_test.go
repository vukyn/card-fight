package cards

import (
	"strings"
	"testing"
)

// EFX-066: an environment may give DEF beside (or instead of) ATK.

func TestEnvironmentDEFLoaded(t *testing.T) {
	for _, c := range []struct {
		data     string
		atk, def int
	}{
		{"    environment: {def: 1, faction: forest}\n", 0, 1},
		{"    environment: {atk: 2, def: 9}\n", 2, 9},
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", c.data, textLine)))
		if err != nil {
			t.Fatalf("%q: %v", c.data, err)
		}
		if e := pool["x"].Environment; e.ATK != c.atk || e.DEF != c.def {
			t.Fatalf("%q: environment %+v", c.data, e)
		}
	}
	// With effects too.
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {def: 1}\n", textLine+perTurnEffects)))
	if err != nil || pool["x"].Environment.DEF != 1 {
		t.Fatalf("with effects: %v %+v", err, pool["x"])
	}
}

func TestEnvironmentDEFValidated(t *testing.T) {
	cases := map[string]string{
		"def 0":                 fieldSpell("environment", "    environment: {def: 0}\n", textLine),
		"def 10":                fieldSpell("environment", "    environment: {def: 10}\n", textLine),
		"def -1 with atk":       fieldSpell("environment", "    environment: {atk: 1, def: -1}\n", textLine),
		"faction only":          fieldSpell("environment", "    environment: {faction: forest}\n", textLine+perTurnEffects),
		"no atk no def":         fieldSpell("environment", "    environment: {faction: forest}\n", textLine),
		"def on equip":          fieldSpell("equip", "    equip: {atk: 1}\n    environment: {def: 1}\n", textLine),
		"sacrifice weight only": fieldSpell("environment", "    environment: {sacrifice_weight: {id: x, weight: 2}}\n", textLine+perTurnEffects),
	}
	for name, yml := range cases {
		_, _, _, err := LoadPool(tokenDir(t, yml))
		if err == nil || !strings.Contains(err.Error(), `card "x"`) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
