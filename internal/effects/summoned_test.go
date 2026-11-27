package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

func TestSummonedHookLoads(t *testing.T) {
	r, l := loadTriggers(t, "function on_summoned(ctx) ctx.draw(ctx.owner, 1) end\n", cards.TriggerSummoned)
	api := &recAPI{}
	r.OnSummoned(api, 0, probeAs(cards.TriggerSummoned))
	if len(api.calls) != 1 || l.text() != "" {
		t.Fatalf("calls %v, log %q", api.calls, l.text())
	}
}

func TestSummonedHookLoadErrors(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerSummoned}}}}
	for name, tc := range map[string]struct{ src, want string }{
		"missing hook": {"function on_destroyed(ctx) end\n", "on_summoned"},
		"extra hook":   {"function on_summoned(ctx) end\nfunction on_kill(ctx) end\n", "on_kill"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(writeScript(t, "s.lua", tc.src), meta, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err %v, want %q", err, tc.want)
			}
		})
	}
	t.Run("summoned hook on a card without the trigger", func(t *testing.T) {
		m := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerDestroyed}}}}
		_, err := Load(writeScript(t, "s.lua", "function on_destroyed(ctx) end\nfunction on_summoned(ctx) end\n"), m, nil)
		if err == nil {
			t.Fatal("want a load error")
		}
	})
}

func TestSummonedHookPermissions(t *testing.T) {
	tokens := map[string]cards.Token{"t_token": {ID: "t_token", Name: "T"}}
	run := func(body string) (*recAPI, string) {
		meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerSummoned}}}}
		r, err := Load(writeScript(t, "s.lua", "function on_summoned(ctx) "+body+" end\n"), meta, tokens)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		l := &logs{}
		r.logf = l.logf
		api := &recAPI{}
		r.OnSummoned(api, 0, probeAs(cards.TriggerSummoned))
		return api, l.text()
	}
	for name, body := range map[string]string{
		"offer":        `ctx.offer()`,
		"draw":         `ctx.draw(0, 1)`,
		"summon_token": `ctx.summon_token(0, 0, "attack", {id = "t_token"})`,
		"heal":         `ctx.heal(2)`,
		"damage":       `ctx.damage(2)`,
		"getters":      `ctx.owner_hp() ctx.max_hp() ctx.max_field() ctx.hand_count() ctx.spell_cards()`,
	} {
		t.Run("allowed "+name, func(t *testing.T) {
			if _, log := run(body); log != "" {
				t.Fatalf("log %q", log)
			}
		})
	}
	for name, body := range map[string]string{
		"add_atk":        `ctx.add_atk(1)`,
		"add_counter":    `ctx.add_counter("good")`,
		"pay_hp":         `ctx.pay_hp(1)`,
		"sacrifice":      `ctx.sacrifice(0)`,
		"sacrifice_self": `ctx.sacrifice_self()`,
		"summon_card":    `ctx.summon_card("hand", "x", 0, "attack")`,
		"summon_self":    `ctx.summon_self(0, "attack")`,
	} {
		t.Run("raises "+name, func(t *testing.T) {
			if _, log := run(body); log == "" {
				t.Fatalf("no error logged")
			}
		})
	}
}

func TestSummonedOfferQueues(t *testing.T) {
	r, l := loadTriggers(t, "function on_summoned(ctx) ctx.offer{ step = \"a\" } end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerSummoned)
	api := &recAPI{}
	r.OnSummoned(api, 0, probeAs(cards.TriggerSummoned))
	if api.offers != 1 || l.text() != "" {
		t.Fatalf("offers %d, log %q", api.offers, l.text())
	}
}
