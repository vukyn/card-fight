package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-083: environment: {lock: larger_side}.

func TestEnvironmentLockOnlyLoads(t *testing.T) {
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {lock: larger_side}\n", textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if e := pool["x"].Environment; e != (engine.EnvStats{Lock: "larger_side"}) {
		t.Fatalf("environment %+v", e)
	}
}

func TestEnvironmentLockUnknownFails(t *testing.T) {
	for _, v := range []string{"smaller_side", `""`} {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {lock: "+v+"}\n", textLine)))
		if err == nil || !strings.Contains(err.Error(), "environment.lock") {
			t.Errorf("lock %s: error %v", v, err)
		}
	}
}

func TestEnvironmentLockWithDroppedKeysFails(t *testing.T) {
	for _, k := range []string{"faction: goblin", "stance: attack", "own_only: true", "heal_bonus: 2", "sacrifice_weight: {id: x, weight: 2}"} {
		if _, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {lock: larger_side, "+k+"}\n", textLine))); err == nil {
			t.Errorf("lock with %s loaded", k)
		}
	}
}

func TestEnvironmentFilterOnlyStillFails(t *testing.T) {
	_, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {faction: goblin}\n", textLine)))
	if err == nil || !strings.Contains(err.Error(), "needs atk and/or def") {
		t.Fatalf("error %v", err)
	}
}
