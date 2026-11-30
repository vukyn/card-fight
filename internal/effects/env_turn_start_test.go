package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// The Runner implements the engine's optional OppTurnStartEffects (EFX-071).
var _ engine.OppTurnStartEffects = (*Runner)(nil)

func TestOppTurnStartHookLoads(t *testing.T) {
	r, l := loadTriggers(t, "function on_opp_turn_start(ctx) ctx.draw(ctx.owner, 1) end\n", cards.TriggerOppTurnStart)
	api := &recAPI{}
	r.OnOppTurnStart(api, 0, probeAs(cards.TriggerOppTurnStart))
	if len(api.calls) != 1 || l.text() != "" {
		t.Fatalf("calls %v, log %q", api.calls, l.text())
	}
}

func TestOppTurnStartHookLoadErrors(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerOppTurnStart}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_turn_start(ctx) end\n"), meta, nil); err == nil || !strings.Contains(err.Error(), "on_opp_turn_start") {
		t.Fatalf("missing hook: err %v", err)
	}
	m := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerTurnStart}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_turn_start(ctx) end\nfunction on_opp_turn_start(ctx) end\n"), m, nil); err == nil {
		t.Fatal("on_opp_turn_start without the trigger loaded")
	}
}

// TestOppTurnStartHookPermissions: Đầu lượt's powers with ctx.trigger opp_turn_start; the
// unit-bound add_atk / add_def / add_counter and offer raise.
func TestOppTurnStartHookPermissions(t *testing.T) {
	run := func(body string) string {
		meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerOppTurnStart}}}}
		r, err := Load(writeScript(t, "s.lua", "function on_opp_turn_start(ctx) "+body+" end\n"), meta, nil)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		l := &logs{}
		r.logf = l.logf
		r.OnOppTurnStart(&recAPI{}, 0, probeAs(cards.TriggerOppTurnStart))
		return l.text()
	}
	for name, body := range map[string]string{
		"draw":    `ctx.draw(0, 1)`,
		"heal":    `ctx.heal(2)`,
		"damage":  `ctx.damage(1)`,
		"getters": `ctx.owner_hp() ctx.max_hp() ctx.max_field() ctx.hand_count() ctx.spell_cards()`,
		"trigger": `if ctx.trigger ~= "opp_turn_start" then error("ctx " .. tostring(ctx.trigger)) end`,
	} {
		if log := run(body); log != "" {
			t.Errorf("allowed %s: %s", name, log)
		}
	}
	for name, body := range map[string]string{
		"offer":       `ctx.offer()`,
		"add_atk":     `ctx.add_atk(1)`,
		"add_def":     `ctx.add_def(1)`,
		"add_counter": `ctx.add_counter("good")`,
	} {
		if log := run(body); log == "" {
			t.Errorf("%s did not raise", name)
		}
	}
}
