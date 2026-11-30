package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

var wardBoth = []string{cards.TriggerAttacked, cards.TriggerOppEffect}

// TestWardScriptServesBothTriggers: one on_trigger / can_trigger serves attacked and opp_effect,
// ctx.trigger tells which (EFX-065).
func TestWardScriptServesBothTriggers(t *testing.T) {
	r, l := loadTrap(t, `function can_trigger(ctx) return ctx.trigger == "attacked" or ctx.trigger == "opp_effect" end
function on_trigger(ctx)
  if ctx.trigger == "attacked" then return { ward = "destroy" } end
  if ctx.trigger == "opp_effect" then return { ward = "damage" } end
  error("trigger " .. tostring(ctx.trigger))
end`, wardBoth...)
	if !r.CanTrigger(&recAPI{}, 0, trapCard, trapEvent) || !r.CanTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink) {
		t.Fatalf("a gate is closed: log %q", l.text())
	}
	if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); got.Ward != engine.WardDestroy {
		t.Fatalf("attacked: %+v log %q", got, l.text())
	}
	if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); got.Ward != engine.WardDamage {
		t.Fatalf("opp_effect: %+v log %q", got, l.text())
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// TestWardResultAttacked: ward alone or with attacker_atk; every other combination is invalid.
func TestWardResultAttacked(t *testing.T) {
	for body, want := range map[string]engine.TrapResult{
		`return { ward = "destroy" }`:                   {Ward: engine.WardDestroy},
		`return { ward = "damage" }`:                    {Ward: engine.WardDamage},
		`return { ward = "damage", attacker_atk = -2 }`: {Ward: engine.WardDamage, AttackerATK: -2},
		`return { ward = "destroy", redirect = {} }`:    {Ward: engine.WardDestroy, Redirect: []int{}},
		`return { ward = "destroy", attacker_atk = 0 }`: {Ward: engine.WardDestroy},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", wardBoth...)
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, want) || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
	for name, body := range map[string]string{
		"cancel":     `return { ward = "destroy", cancel = true }`,
		"redirect":   `return { ward = "destroy", redirect = {1} }`,
		"target_def": `return { ward = "damage", target_def = 2 }`,
		"destroy":    `return { ward = "damage", destroy = "attacker" }`,
		"stance":     `return { ward = "damage", cancel = true, attacker_stance = "defense" }`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", wardBoth...)
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, engine.TrapResult{}) || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s: %+v log %q", name, got, l.text())
		}
	}
}

// TestWardResultOppEffect: ward alone or with negate.
func TestWardResultOppEffect(t *testing.T) {
	for body, want := range map[string]engine.ChainTrapResult{
		`return { ward = "destroy" }`:               {Ward: engine.WardDestroy},
		`return { ward = "damage" }`:                {Ward: engine.WardDamage},
		`return { ward = "damage", negate = true }`: {Ward: engine.WardDamage, Negate: true},
		`return { negate = true }`:                  {Negate: true},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", wardBoth...)
		if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); !reflect.DeepEqual(got, want) || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
	r, l := loadTrap(t, `function on_trigger(ctx) return { ward = "destroy", cancel = true } end`, wardBoth...)
	if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); !reflect.DeepEqual(got, engine.ChainTrapResult{}) || !strings.Contains(l.text(), "probe") {
		t.Fatalf("extra key: %+v log %q", got, l.text())
	}
}

// TestWardResultBadValue: any ward value but "destroy" / "damage" voids the whole result.
func TestWardResultBadValue(t *testing.T) {
	for name, v := range map[string]string{
		"other string": `"turn"`, "number": `1`, "true": `true`, "empty": `""`, "upper": `"Destroy"`,
	} {
		body := "return { ward = " + v + ", attacker_atk = -1, negate = true }"
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end", wardBoth...)
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, engine.TrapResult{}) || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s attacked: %+v log %q", name, got, l.text())
		}
		r, l = loadTrap(t, "function on_trigger(ctx) return { ward = "+v+", negate = true } end", wardBoth...)
		if got := r.OnTriggerChain(&recAPI{}, 0, chainTrapProbe, chainLink); !reflect.DeepEqual(got, engine.ChainTrapResult{}) || !strings.Contains(l.text(), "probe") {
			t.Fatalf("%s opp_effect: %+v log %q", name, got, l.text())
		}
	}
}
