package effects

import (
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// attackCard is the card the on_attack probe scripts run as.
var attackCard = engine.Card{ID: "probe", Name: "Probe Knight", ATK: 8, DEF: 7, Effects: []engine.Effect{{Trigger: cards.TriggerAttack}}}

// loadAttack loads src as the on_attack script of the card "probe", with one token declared
// so summon_token reaches the read-only check rather than failing on an unknown id.
func loadAttack(t *testing.T, src string) (*Runner, *logs) {
	t.Helper()
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerAttack}}}}
	tokens := map[string]cards.Token{"probe_token": {ID: "probe_token", Name: "Probe con", ATK: 1, DEF: 1, Printings: []cards.Printing{{Style: "normal"}}}}
	r, err := Load(writeScript(t, "s.lua", src), meta, tokens)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

func attackScript(body string) string {
	return "function on_attack(ctx)\n  " + body + "\nend\n"
}

func TestOnAttackReturnsModifier(t *testing.T) {
	for body, want := range map[string]engine.AttackMod{
		`return { target_atk = -2, target_def = -2 }`: {TargetATK: -2, TargetDEF: -2},
		`return { target_atk = -9, target_def = 0 }`:  {TargetATK: -9},
		`return { target_def = -3 }`:                  {TargetDEF: -3},
		`return { target_atk = -1 }`:                  {TargetATK: -1},
		`return {}`:                                   {},
	} {
		r, l := loadAttack(t, attackScript(body))
		api := &recAPI{}
		if got := r.OnAttack(api, 0, attackCard); got != want || l.text() != "" {
			t.Fatalf("%s: OnAttack = %+v, want %+v, log %q", body, got, want, l.text())
		}
	}
	// ctx.trigger names the effect.
	r, l := loadAttack(t, attackScript(`if ctx.trigger ~= "attack" then error("trigger " .. ctx.trigger) end
  return { target_atk = -1 }`))
	if got := r.OnAttack(&recAPI{}, 0, attackCard); got != (engine.AttackMod{TargetATK: -1}) || l.text() != "" {
		t.Fatalf("OnAttack = %+v, log %q", got, l.text())
	}
}

func TestOnAttackBadReturnNoModifier(t *testing.T) {
	for name, body := range map[string]string{
		"error":       `error("x")`,
		"number":      `return -2`,
		"nothing":     `return`,
		"string":      `return { target_atk = "-2" }`,
		"fraction":    `return { target_atk = -1.5 }`,
		"positive":    `return { target_atk = 1 }`,
		"too low":     `return { target_def = -10 }`,
		"extra key":   `return { target_atk = -2, target_def = -2, self = 1 }`,
		"array":       `return { -2, -2 }`,
		"deadline":    `while true do end`,
		"bad partner": `return { target_atk = -2, target_def = 5 }`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadAttack(t, attackScript(body))
			if got := r.OnAttack(&recAPI{}, 0, attackCard); got != (engine.AttackMod{}) || !strings.Contains(l.text(), "probe") {
				t.Fatalf("OnAttack = %+v, log %q", got, l.text())
			}
		})
	}
}

func TestOnAttackReadOnly(t *testing.T) {
	for name, call := range map[string]string{
		"draw":            `ctx.draw(ctx.owner, 1)`,
		"offer":           `ctx.offer()`,
		"summon_token":    `ctx.summon_token(0, 1, "attack", { id = "probe_token" })`,
		"add_atk":         `ctx.add_atk(1)`,
		"add_counter":     `ctx.add_counter("good")`,
		"summon_card":     `ctx.summon_card("hand", "x", 1, "attack")`,
		"has_card":        `ctx.has_card("hand", "x")`,
		"hand_cards":      `ctx.hand_cards({ name = "x" })`,
		"count_own_field": `ctx.count_own_field({ name = "x" })`,
		"sacrifice_self":  `ctx.sacrifice_self()`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadAttack(t, attackScript(call+"\n  return { target_atk = -2 }"))
			api := &recAPI{}
			if got := r.OnAttack(api, 0, attackCard); got != (engine.AttackMod{}) || api.offers != 0 || len(api.calls) != 0 ||
				len(api.summons) != 0 || len(api.atk) != 0 || api.sacrificed != 0 || len(api.counters) != 0 || !strings.Contains(l.text(), name) {
				t.Fatalf("OnAttack = %+v, api %+v, log %q", got, api, l.text())
			}
		})
	}
}

func TestOnAttackLoadRules(t *testing.T) {
	meta := func(trigger string) map[string]cards.CardMeta {
		return map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{trigger}}}}
	}
	if _, err := Load(writeScript(t, "s.lua", "function on_kill(ctx) end\n"), meta(cards.TriggerAttack), nil); err == nil || !strings.Contains(err.Error(), "on_attack") {
		t.Fatalf("attack card with on_kill: err %v", err)
	}
	if _, err := Load(writeScript(t, "s.lua", attackScript("return {}")), meta(cards.TriggerKill), nil); err == nil || !strings.Contains(err.Error(), "on_kill") {
		t.Fatalf("kill card with on_attack: err %v", err)
	}
	var _ engine.Effects = (*Runner)(nil)
}

// TestOnAttackErrorLogRateLimited: a broken on_attack logs at most once per card per
// fieldLogEvery, like on_field.
func TestOnAttackErrorLogRateLimited(t *testing.T) {
	r, l := loadAttack(t, attackScript(`error("broken")`))
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	r.now = func() time.Time { return now }
	for range 3 {
		r.OnAttack(&recAPI{}, 0, attackCard)
	}
	if n := strings.Count(l.text(), "broken"); n != 1 {
		t.Fatalf("%d log lines for 3 failing calls, want 1", n)
	}
}
