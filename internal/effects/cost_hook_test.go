package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// costScript is a per_turn / cast script whose cost runs body.
func costScript(body string) string {
	return "function on_activate(ctx) end\nfunction on_cast(ctx) end\nfunction cost(ctx)\n  " + body + "\nend\n"
}

func TestCostLoadRules(t *testing.T) {
	load := func(src string, triggers ...string) error {
		meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}}}
		_, err := Load(writeScript(t, "s.lua", src), meta, nil)
		return err
	}
	err := load("function on_destroyed(ctx) end\nfunction cost(ctx) end\n", cards.TriggerDestroyed)
	if err == nil || !strings.Contains(err.Error(), "s.lua") || !strings.Contains(err.Error(), "cost") {
		t.Fatalf("cost on a destroyed card: %v", err)
	}
	if err := load("function on_cast(ctx) end\nfunction cost(ctx) end\ncost2 = 1\n", cards.TriggerDestroyed); err == nil {
		t.Fatal("a mismatched script must still fail to load")
	}
	if err := load("function on_destroyed(ctx) end\ncost = 5\n", cards.TriggerDestroyed); err == nil || !strings.Contains(err.Error(), "cost") {
		t.Fatalf("a non-function cost: %v", err)
	}
	for _, tr := range []string{cards.TriggerPerTurn, cards.TriggerFromGraveyard, cards.TriggerCast} {
		hook := "on_activate"
		if tr == cards.TriggerCast {
			hook = "on_cast"
		}
		if err := load("function "+hook+"(ctx) end\nfunction cost(ctx) end\n", tr); err != nil {
			t.Fatalf("cost with %s: %v", tr, err)
		}
	}
}

func TestCostAllowList(t *testing.T) {
	ok := []string{
		`ctx.pay_hp(2)`, `ctx.sacrifice_self()`, `ctx.end_attacks()`, `ctx.free_slots(0)`, `ctx.owner_hp()`,
		`ctx.max_hp()`, `ctx.max_field()`, `ctx.hand_count()`, `ctx.spell_cards()`, `ctx.phase()`, `ctx.grave_cards{}`,
	}
	for _, call := range ok {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, costScript(call), cards.TriggerPerTurn, cards.TriggerCast)
			if !r.Cost(&recAPI{}, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerPerTurn) || l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
		})
	}
	t.Run("skip_battle of a cast", func(t *testing.T) {
		r, l := loadTriggers(t, costScript(`ctx.skip_battle()`), cards.TriggerPerTurn, cards.TriggerCast)
		api := &recAPI{}
		if !r.Cost(api, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerCast) || api.skipped != 1 || l.text() != "" {
			t.Fatalf("skipped %d log %q", api.skipped, l.text())
		}
		api = &recAPI{}
		if r.Cost(api, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerPerTurn) || api.skipped != 0 || !strings.Contains(l.text(), "skip_battle") {
			t.Fatalf("skip_battle in an activation cost: skipped %d log %q", api.skipped, l.text())
		}
	})
	for _, call := range []string{
		`ctx.draw(0, 1)`, `ctx.offer()`, `ctx.damage(1)`, `ctx.heal(1)`, `ctx.summon_token(0, 0, "defense", {id = "rubble_token"})`,
	} {
		t.Run("raises "+call, func(t *testing.T) {
			r, l := loadTriggers(t, costScript(call), cards.TriggerPerTurn, cards.TriggerCast)
			api := &recAPI{}
			if r.Cost(api, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerPerTurn) {
				t.Fatal("a refused call must stop the link")
			}
			if !strings.Contains(l.text(), "cost") || len(api.calls) != 0 || len(api.damaged) != 0 || len(api.healed) != 0 || api.offers != 0 {
				t.Fatalf("log %q api %+v", l.text(), api)
			}
		})
	}
}

func TestCostReturnFalse(t *testing.T) {
	cases := map[string]bool{
		`return false`:               false,
		`return true`:                true,
		`return nil`:                 true,
		`ctx.pay_hp(1)`:              true,
		`ctx.pay_hp(1) return false`: false,
	}
	for body, want := range cases {
		t.Run(body, func(t *testing.T) {
			r, l := loadTriggers(t, costScript(body), cards.TriggerPerTurn, cards.TriggerCast)
			api := &recAPI{}
			if got := r.Cost(api, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerPerTurn); got != want || l.text() != "" {
				t.Fatalf("got %v want %v, log %q", got, want, l.text())
			}
		})
	}
	// A script error also stops the link, and is logged.
	r, l := loadTriggers(t, costScript(`error("boom")`), cards.TriggerPerTurn, cards.TriggerCast)
	if r.Cost(&recAPI{}, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerPerTurn) || !strings.Contains(l.text(), "boom") {
		t.Fatalf("error cost: log %q", l.text())
	}
	// No cost hook: the link goes on.
	r, l = loadTriggers(t, "function on_activate(ctx) end\n", cards.TriggerPerTurn)
	if !r.Cost(&recAPI{}, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn) || l.text() != "" {
		t.Fatalf("no cost hook: log %q", l.text())
	}
}

func TestCostSeesTrigger(t *testing.T) {
	r, l := loadTriggers(t, costScript(`if ctx.trigger ~= "from_graveyard" then error("trigger " .. ctx.trigger) end`), cards.TriggerPerTurn, cards.TriggerCast)
	if !r.Cost(&recAPI{}, 0, probeAs(cards.TriggerPerTurn, cards.TriggerCast), cards.TriggerFromGraveyard) || l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
	var _ engine.CostEffects = r
}
