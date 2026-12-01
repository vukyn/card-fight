package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestChainTrapResultOppDraw: opp_draw 1..2 is valid alone or with negate / ward.
func TestChainTrapResultOppDraw(t *testing.T) {
	for body, want := range map[string]engine.ChainTrapResult{
		`return { opp_draw = 1 }`:                                  {OppDraw: 1},
		`return { opp_draw = 2 }`:                                  {OppDraw: 2},
		`return { negate = true, opp_draw = 1 }`:                   {Negate: true, OppDraw: 1},
		`return { ward = "damage", opp_draw = 2 }`:                 {Ward: engine.WardDamage, OppDraw: 2},
		`return { negate = true, ward = "destroy", opp_draw = 1 }`: {Negate: true, Ward: engine.WardDestroy, OppDraw: 1},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppEffect)
		if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); !reflect.DeepEqual(got, want) || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
}

// TestChainTrapResultOppDrawInvalid: any other opp_draw value voids the whole result.
func TestChainTrapResultOppDrawInvalid(t *testing.T) {
	for name, v := range map[string]string{
		"zero": `0`, "three": `3`, "negative": `-1`, "fraction": `1.5`, "string": `"1"`, "true": `true`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) return { negate = true, opp_draw = "+v+" } end", cards.TriggerOppEffect)
		if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); !reflect.DeepEqual(got, engine.ChainTrapResult{}) || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s: %+v log %q", name, got, l.text())
		}
	}
}

// TestOppDrawNotAnAttackedKey: an attacked trap result keeps rejecting the key.
func TestOppDrawNotAnAttackedKey(t *testing.T) {
	r, l := loadTrap(t, "function on_trigger(ctx) return { opp_draw = 1 } end", cards.TriggerAttacked)
	if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, engine.TrapResult{}) || !strings.Contains(l.text(), "probe") {
		t.Fatalf("%+v log %q", got, l.text())
	}
}
