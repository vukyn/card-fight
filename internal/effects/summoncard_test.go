package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

// probeCard is the card the probe scripts run as.
var probeCard = engine.Card{ID: "probe", Name: "Probe", ATK: 2, DEF: 1, Effects: []engine.Effect{{Trigger: "destroyed"}}}

func TestHasCardBinding(t *testing.T) {
	src := choiceScript(`(function()
    if ctx.has_card("hand", "dragon_whelp") and not ctx.has_card("deck", "dragon_whelp") then
      return `+goOption+`
    end
    return {}
  end)()`, "")
	r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
	api := &recAPI{has: map[string]bool{"hand:dragon_whelp": true}}
	if opts := r.ChoiceOptions(api, 0, probeCard, "destroyed"); len(opts) != 1 || l.text() != "" {
		t.Fatalf("options %+v, log %q", opts, l.text())
	}
	api.has["deck:dragon_whelp"] = true
	if opts := r.ChoiceOptions(api, 0, probeCard, "destroyed"); len(opts) != 0 {
		t.Fatalf("options %+v with a whelp in the deck too", opts)
	}
}

func TestSummonCardBinding(t *testing.T) {
	r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, `ctx.summon_card("deck", "dragon_whelp", 1, "defense")`)), "s.lua")
	api := &recAPI{}
	r.OnChoice(api, 0, probeCard, "destroyed", "go")
	if want := []string{"deck:dragon_whelp:1:defense"}; !reflect.DeepEqual(api.summons, want) || l.text() != "" {
		t.Fatalf("summons %v, log %q", api.summons, l.text())
	}
}

func TestSummonCardArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"three args":   `ctx.summon_card("deck", "dragon_whelp", 1)`,
		"bad zone":     `ctx.summon_card("grave", "dragon_whelp", 1, "attack")`,
		"zone number":  `ctx.summon_card(5, "dragon_whelp", 1, "attack")`,
		"id number":    `ctx.summon_card("deck", 7, 1, "attack")`,
		"slot -1":      `ctx.summon_card("deck", "dragon_whelp", -1, "attack")`,
		"frac slot":    `ctx.summon_card("deck", "dragon_whelp", 1.5, "attack")`,
		"bad stance":   `ctx.summon_card("deck", "dragon_whelp", 1, "x")`,
		"stance numbr": `ctx.summon_card("deck", "dragon_whelp", 1, 1)`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, call)), "s.lua")
			api := &recAPI{}
			r.OnChoice(api, 0, probeCard, "destroyed", "go")
			if len(api.summons) != 0 || !strings.Contains(l.text(), "probe") || !strings.Contains(l.text(), "summon_card") {
				t.Fatalf("summons %v, log %q", api.summons, l.text())
			}
		})
	}
	t.Run("in on_destroyed", func(t *testing.T) {
		src := "function on_destroyed(ctx)\n  ctx.summon_card(\"deck\", \"dragon_whelp\", 1, \"attack\")\nend\n"
		r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
		api := &recAPI{}
		r.OnDestroyed(api, 0, probeCard)
		if len(api.summons) != 0 || !strings.Contains(l.text(), "summon_card") {
			t.Fatalf("summons %v, log %q", api.summons, l.text())
		}
	})
	t.Run("in choice_options", func(t *testing.T) {
		src := choiceScript(`(function() ctx.summon_card("deck", "dragon_whelp", 1, "attack") return `+goOption+` end)()`, "")
		r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
		api := &recAPI{}
		if opts := r.ChoiceOptions(api, 0, probeCard, "destroyed"); len(opts) != 0 || len(api.summons) != 0 || !strings.Contains(l.text(), "summon_card") {
			t.Fatalf("options %+v, summons %v, log %q", opts, api.summons, l.text())
		}
	})
}

func TestHasCardArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"one arg":   `ctx.has_card("hand")`,
		"bad zone":  `ctx.has_card("grave", "dragon_whelp")`,
		"id number": `ctx.has_card("hand", 7)`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, call)), "s.lua")
			r.OnChoice(&recAPI{}, 0, probeCard, "destroyed", "go")
			if !strings.Contains(l.text(), "has_card") {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestSummonCardEngineErrorRaises(t *testing.T) {
	r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, `ctx.summon_card("hand", "dragon_whelp", 0, "attack")`)), "s.lua")
	r.OnChoice(&recAPI{summonErr: engine.ErrBadSummon}, 0, probeCard, "destroyed", "go")
	if got := l.text(); !strings.Contains(got, "summon_card: ") || !strings.Contains(got, engine.ErrBadSummon.Error()) {
		t.Fatalf("log %q", got)
	}
}
