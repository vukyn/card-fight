package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// The Runner implements the engine's optional TurnStartEffects (EFX-050).
var _ engine.TurnStartEffects = (*Runner)(nil)

func TestTurnStartHookLoads(t *testing.T) {
	r, l := loadTriggers(t, "function on_turn_start(ctx) ctx.draw(ctx.owner, 1) end\n", cards.TriggerTurnStart)
	api := &recAPI{}
	r.OnTurnStart(api, 0, probeAs(cards.TriggerTurnStart))
	if len(api.calls) != 1 || l.text() != "" {
		t.Fatalf("calls %v, log %q", api.calls, l.text())
	}
}

func TestTurnStartHookLoadErrors(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerTurnStart}}}}
	for name, tc := range map[string]struct{ src, want string }{
		"missing hook": {"function on_turn_end(ctx) end\n", "on_turn_start"},
		"extra hook":   {"function on_turn_start(ctx) end\nfunction on_kill(ctx) end\n", "on_kill"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(writeScript(t, "s.lua", tc.src), meta, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v, want %q", err, tc.want)
			}
		})
	}
	t.Run("turn_start hook on a card without the trigger", func(t *testing.T) {
		m := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerDestroyed}}}}
		if _, err := Load(writeScript(t, "s.lua", "function on_destroyed(ctx) end\nfunction on_turn_start(ctx) end\n"), m, nil); err == nil {
			t.Fatal("want a load error")
		}
	})
}

// TestTurnStartHookPermissions: Cuối lượt's powers (owner decision 2026-11-28): draw, summon_token,
// add_counter, heal, damage and the getters; offer and the rest raise. ctx.trigger is turn_start
// and there is no ctx.attacked.
func TestTurnStartHookPermissions(t *testing.T) {
	tokens := map[string]cards.Token{"t_token": {ID: "t_token", Name: "T"}}
	run := func(body string) string {
		meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerTurnStart}}}}
		r, err := Load(writeScript(t, "s.lua", "function on_turn_start(ctx) "+body+" end\n"), meta, tokens)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		l := &logs{}
		r.logf = l.logf
		r.OnTurnStart(&recAPI{}, 0, probeAs(cards.TriggerTurnStart))
		return l.text()
	}
	for name, body := range map[string]string{
		"draw":         `ctx.draw(0, 1)`,
		"summon_token": `ctx.summon_token(0, 0, "attack", {id = "t_token"})`,
		"add_counter":  `ctx.add_counter("good")`,
		"heal":         `ctx.heal(2)`,
		"damage":       `ctx.damage(1)`,
		"getters":      `ctx.owner_hp() ctx.max_hp() ctx.max_field() ctx.hand_count() ctx.spell_cards() ctx.counter("good")`,
		"trigger":      `if ctx.trigger ~= "turn_start" or ctx.attacked ~= nil then error("ctx " .. tostring(ctx.trigger)) end`,
	} {
		t.Run("allowed "+name, func(t *testing.T) {
			if log := run(body); log != "" {
				t.Fatalf("log %q", log)
			}
		})
	}
	for name, body := range map[string]string{
		"offer":              `ctx.offer()`,
		"add_atk":            `ctx.add_atk(1)`,
		"pay_hp":             `ctx.pay_hp(1)`,
		"sacrifice":          `ctx.sacrifice(0)`,
		"sacrifice_self":     `ctx.sacrifice_self()`,
		"summon_card":        `ctx.summon_card("hand", "x", 0, "attack")`,
		"summon_self":        `ctx.summon_self(0, "attack")`,
		"grant_extra_attack": `ctx.grant_extra_attack()`,
		"end_attacks":        `ctx.end_attacks()`,
		"lock_attack":        `ctx.lock_attack(0)`,
		"destroy_spell":      `ctx.destroy_spell(0, "0")`,
	} {
		t.Run("raises "+name, func(t *testing.T) {
			if log := run(body); log == "" {
				t.Fatalf("no error logged")
			}
		})
	}
}
