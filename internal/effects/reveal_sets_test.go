package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-063: an opp_summon trap may return { reveal_sets = true }, alone.
func TestSummonTrapRevealSetsResult(t *testing.T) {
	r, l := loadTrap(t, "function on_trigger(ctx) return { reveal_sets = true } end", cards.TriggerOppSummon)
	if got := r.OnTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent); got.Action != engine.SummonTrapRevealSets || l.text() != "" {
		t.Fatalf("%+v log %q", got, l.text())
	}
	for _, body := range []string{
		`return { reveal_sets = false }`,
		`return { reveal_sets = 1 }`,
		`return { reveal_sets = true, summoned = "return" }`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppSummon)
		if got := r.OnTriggerSummon(&recAPI{}, 0, summonTrapCard, oppSummonEvent); got.Action != "" || !strings.Contains(l.text(), "probe") {
			t.Errorf("%s: %+v log %q", body, got, l.text())
		}
	}
}
