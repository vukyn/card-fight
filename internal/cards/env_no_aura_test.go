package cards

import "testing"

// CRD-011: an environment with a per_turn effect may carry no aura.

func TestEnvironmentWithoutAuraLoads(t *testing.T) {
	for name, data := range map[string]string{
		"omitted":  "",
		"empty":    "    environment: {}\n",
		"bare key": "    environment:\n",
		"nulled":   "    environment: ~\n",
	} {
		pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", data, textLine+perTurnEffects)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if e := pool["x"].Environment; e.ATK != 0 || e.DEF != 0 || e.Faction != "" {
			t.Errorf("%s: environment %+v, want no aura", name, e)
		}
	}
}

func TestEnvironmentWithoutAuraOrEffectsFails(t *testing.T) {
	for name, data := range map[string]string{"omitted": "", "empty": "    environment: {}\n"} {
		if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", data, textLine))); err == nil {
			t.Errorf("%s: an environment with neither aura nor effects loaded", name)
		}
	}
}
