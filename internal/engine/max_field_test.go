package engine

import "testing"

// MaxField is the Ruleset's field size, never a constant: a non-default size is what the gate sees.
func TestMaxFieldUsesRuleset(t *testing.T) {
	var seen []int
	f := &gateFake{hookFake: &hookFake{}}
	f.gate = func(api EffectAPI, _ PlayerID, _ Card) bool {
		seen = append(seen, api.MaxField())
		return true
	}
	g := setup(t)
	g.effects = f
	g.rules.MaxField = 5
	g.setField(0, perTurnUnit())
	g.LegalActions(0)
	if len(seen) == 0 {
		t.Fatal("the gate never ran")
	}
	for _, n := range seen {
		if n != 5 {
			t.Fatalf("MaxField %d, want 5", n)
		}
	}
}
