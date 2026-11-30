package effects

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// fieldCard is the card the on_field probe scripts run as.
var fieldCard = engine.Card{ID: "probe", Name: "Probe King", ATK: 8, DEF: 6, Effects: []engine.Effect{{Trigger: cards.TriggerOnField}}}

// loadField loads src as the on_field script of the card "probe".
func loadField(t *testing.T, src string) (*Runner, *logs) {
	t.Helper()
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerOnField}}}}
	r, err := Load(writeScript(t, "s.lua", src), meta, nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

func fieldScript(body string) string {
	return "function on_field(ctx)\n  " + body + "\nend\n"
}

func TestOnFieldReturnsBonus(t *testing.T) {
	r, l := loadField(t, fieldScript(`return ctx.count_own_field({ contains = "Goblin", exclude_self = true })`))
	api := &recAPI{count: 2}
	if got := r.OnField(api, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 2}) || l.text() != "" {
		t.Fatalf("OnField = %+v, log %q", got, l.text())
	}
	if want := []string{"|Goblin|true"}; !reflect.DeepEqual(api.countArgs, want) {
		t.Fatalf("count args %v, want %v", api.countArgs, want)
	}
	r, _ = loadField(t, fieldScript(`return ctx.count_own_field({ name = "Goblin Queen" })`))
	api = &recAPI{count: 1}
	if got := r.OnField(api, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 1}) || api.countArgs[0] != "Goblin Queen||false" {
		t.Fatalf("OnField = %+v, args %v (exclude_self must default to false)", got, api.countArgs)
	}
}

func TestOnFieldErrorCountsZero(t *testing.T) {
	for name, body := range map[string]string{
		"error":     `error("x")`,
		"string":    `return "2"`,
		"fraction":  `return 1.5`,
		"negative":  `return -1`,
		"too big":   `return 100`,
		"nothing":   `return`,
		"deadline":  `while true do end`,
		"nil table": `return ctx.count_own_field(nil)`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadField(t, fieldScript(body))
			if got := r.OnField(&recAPI{count: 3}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) || !strings.Contains(l.text(), "probe") {
				t.Fatalf("OnField = %+v, log %q", got, l.text())
			}
		})
	}
}

func TestOnFieldReadOnly(t *testing.T) {
	for name, call := range map[string]string{
		"draw":         `ctx.draw(ctx.owner, 1)`,
		"offer":        `ctx.offer()`,
		"summon_token": `ctx.summon_token(0, 1, "attack", { id = "probe_token" })`,
		"add_atk":      `ctx.add_atk(1)`,
		"summon_card":  `ctx.summon_card("hand", "x", 1, "attack")`,
		"has_card":     `if ctx.has_card("hand", "x") then return 7 end`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadField(t, fieldScript(call+"\n  return 5"))
			api := &recAPI{}
			if got := r.OnField(api, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) || api.offers != 0 || len(api.calls) != 0 || len(api.summons) != 0 || !strings.Contains(l.text(), name) {
				t.Fatalf("OnField = %+v, api %+v, log %q", got, api, l.text())
			}
		})
	}
}

func TestCountOwnFieldArgsValidated(t *testing.T) {
	long := strings.Repeat("G", 41)
	for name, call := range map[string]string{
		"no args":           `ctx.count_own_field()`,
		"not a table":       `ctx.count_own_field("Goblin")`,
		"both":              `ctx.count_own_field({ name = "A", contains = "B" })`,
		"neither":           `ctx.count_own_field({ exclude_self = true })`,
		"empty contains":    `ctx.count_own_field({ contains = "" })`,
		"too long":          `ctx.count_own_field({ name = "` + long + `" })`,
		"name not a string": `ctx.count_own_field({ name = 1 })`,
		"unknown faction":   `ctx.count_own_field({ faction = "nope" })`,
		"faction and name":  `ctx.count_own_field({ faction = "goblin", name = "A" })`,
		"exclude not bool":  `ctx.count_own_field({ contains = "G", exclude_self = 1 })`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadField(t, fieldScript("return "+call))
			api := &recAPI{count: 2}
			if got := r.OnField(api, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) || len(api.countArgs) != 0 || !strings.Contains(l.text(), "count_own_field") {
				t.Fatalf("OnField = %+v, args %v, log %q", got, api.countArgs, l.text())
			}
		})
	}
	t.Run("unknown faction names it", func(t *testing.T) {
		r, l := loadField(t, fieldScript(`return ctx.count_own_field({ faction = "nope" })`))
		r.OnField(&recAPI{count: 2}, 0, fieldCard)
		if !strings.Contains(l.text(), `unknown faction "nope"`) {
			t.Fatalf("log %q", l.text())
		}
	})
	t.Run("faction alone is valid", func(t *testing.T) {
		r, l := loadField(t, fieldScript(`return ctx.count_own_field({ faction = "goblin" })`))
		api := &recAPI{count: 2}
		if got := r.OnField(api, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 2}) || l.text() != "" || len(api.countArgs) != 1 {
			t.Fatalf("OnField = %+v, args %v, log %q", got, api.countArgs, l.text())
		}
	})
	t.Run("outside on_field", func(t *testing.T) {
		r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, `ctx.count_own_field({ contains = "G" })`)), "s.lua")
		api := &recAPI{}
		r.OnChoice(api, 0, probe, "destroyed", "go")
		if len(api.countArgs) != 0 || !strings.Contains(l.text(), "count_own_field") {
			t.Fatalf("args %v, log %q", api.countArgs, l.text())
		}
	})
}

func TestOnFieldLoadRules(t *testing.T) {
	meta := func(trigger string) map[string]cards.CardMeta {
		return map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{trigger}}}}
	}
	if _, err := Load(writeScript(t, "s.lua", "function on_destroyed(ctx) end\n"), meta(cards.TriggerOnField), nil); err == nil || !strings.Contains(err.Error(), "on_field") {
		t.Fatalf("on_field card with on_destroyed: err %v", err)
	}
	if _, err := Load(writeScript(t, "s.lua", fieldScript("return 0")), meta(cards.TriggerDestroyed), nil); err == nil || !strings.Contains(err.Error(), "on_destroyed") {
		t.Fatalf("destroyed card with on_field: err %v", err)
	}
	var _ engine.FieldEffects = (*Runner)(nil)
}

// TestOnFieldErrorLogRateLimited: on_field runs on every ATK read (every view, every
// battle), so a broken script logs at most once per card per fieldLogEvery, not per call.
func TestOnFieldErrorLogRateLimited(t *testing.T) {
	r, l := loadField(t, fieldScript(`error("broken")`))
	now := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	r.now = func() time.Time { return now }
	for range 5 {
		if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) {
			t.Fatalf("OnField = %+v", got)
		}
	}
	if n := strings.Count(l.text(), "broken"); n != 1 {
		t.Fatalf("%d log lines for 5 failing calls, want 1:\n%s", n, l.text())
	}
	now = now.Add(fieldLogEvery - time.Second)
	r.OnField(&recAPI{}, 0, fieldCard)
	if n := strings.Count(l.text(), "broken"); n != 1 {
		t.Fatalf("%d log lines inside the window, want 1", n)
	}
	now = now.Add(2 * time.Second)
	r.OnField(&recAPI{}, 0, fieldCard)
	if n := strings.Count(l.text(), "broken"); n != 2 {
		t.Fatalf("%d log lines after the window, want 2", n)
	}
	// Another card has its own window.
	other := fieldCard
	other.ID = "probe2"
	r.scripts["probe2"] = r.scripts["probe"]
	r.OnField(&recAPI{}, 0, other)
	if n := strings.Count(l.text(), "broken"); n != 3 {
		t.Fatalf("%d log lines after another card failed, want 3", n)
	}
}

// TestOnFieldTableReturn: on_field may return { self = n, others = m }, both 0-99 integers;
// any other table shape counts 0 and is logged with the card id.
func TestOnFieldTableReturn(t *testing.T) {
	r, l := loadField(t, fieldScript(`return { self = 1, others = 2 }`))
	if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Self: 1, Others: 2}) || l.text() != "" {
		t.Fatalf("OnField = %+v, log %q", got, l.text())
	}
	r, l = loadField(t, fieldScript(`return { self = 0, others = 99 }`))
	if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{Others: 99}) || l.text() != "" {
		t.Fatalf("OnField = %+v, log %q", got, l.text())
	}
	for name, body := range map[string]string{
		"empty":          `return {}`,
		"no others":      `return { self = 1 }`,
		"no self":        `return { others = 1 }`,
		"extra key":      `return { self = 1, others = 1, more = 1 }`,
		"array":          `return { 1, 2 }`,
		"others string":  `return { self = 1, others = "1" }`,
		"others frac":    `return { self = 1, others = 0.5 }`,
		"others too big": `return { self = 1, others = 100 }`,
		"self negative":  `return { self = -1, others = 1 }`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadField(t, fieldScript(body))
			if got := r.OnField(&recAPI{}, 0, fieldCard); !reflect.DeepEqual(got, engine.FieldBonus{}) || !strings.Contains(l.text(), "probe") {
				t.Fatalf("OnField = %+v, log %q", got, l.text())
			}
		})
	}
}
