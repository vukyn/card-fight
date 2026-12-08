package match

import (
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// TestSkipOnlyWindowCoversThirdSummon: a skip-only third-summon window (EFX-078) is auto-skipped
// like a skip-only chain window; one with another option, or another window, is not.
func TestSkipOnlyWindowCoversThirdSummon(t *testing.T) {
	skip := []engine.ChoiceOption{{ID: "skip"}}
	cases := []struct {
		d    *engine.Decision
		want bool
	}{
		{&engine.Decision{Window: engine.ThirdSummonWindow, Options: skip}, true},
		{&engine.Decision{Window: engine.ChainWindow, Options: skip}, true},
		{&engine.Decision{Window: engine.ThirdSummonWindow, Options: []engine.ChoiceOption{{ID: "hand:0"}, {ID: "skip"}}}, false},
		{&engine.Decision{Window: "trap", Options: skip}, false},
		{nil, false},
	}
	for i, c := range cases {
		if got := skipOnlyWindow(c.d); got != c.want {
			t.Fatalf("case %d: skipOnlyWindow = %v, want %v", i, got, c.want)
		}
	}
}
