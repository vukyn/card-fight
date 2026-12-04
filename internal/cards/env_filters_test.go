package cards

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-011 Enchanted Castle: environment `stance` and `own_only`.

func TestEnvironmentStanceAndOwnOnlyLoad(t *testing.T) {
	data := "    environment: {def: 2, stance: defense, own_only: true}\n"
	pool, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", data, textLine)))
	if err != nil {
		t.Fatal(err)
	}
	if e := pool["x"].Environment; e.DEF != 2 || e.Stance != engine.StanceDefense || !e.OwnOnly {
		t.Fatalf("environment %+v", e)
	}
}

func TestEnvironmentFilterErrors(t *testing.T) {
	for name, tc := range map[string]struct{ data, want string }{
		"bad stance":        {"    environment: {def: 2, stance: sideways}\n", "environment.stance"},
		"stance, no aura":   {"    environment: {stance: defense}\n", "atk and/or def"},
		"own_only, no aura": {"    environment: {own_only: true}\n", "atk and/or def"},
	} {
		_, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", tc.data, textLine)))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err %v, want %q", name, err, tc.want)
		}
	}
	// With effects, a filter alone is still a mistake, not "no aura".
	_, _, _, err := LoadPool(tokenDir(t, fieldSpell("environment", "    environment: {stance: defense}\n", textLine+perTurnEffects)))
	if err == nil {
		t.Error("a stance with no atk/def on an environment with effects loaded")
	}
}
