package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

func TestHealAllowedHooks(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"destroyed": {"function on_destroyed(ctx) ctx.heal(2) end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
		}},
		"graveyard": {"function on_graveyard(ctx) ctx.heal(2) end\n", cards.TriggerGraveyard, func(r *Runner, api *recAPI) {
			r.OnGraveyard(api, 0, probeAs(cards.TriggerGraveyard))
		}},
		"kill": {"function on_kill(ctx) ctx.heal(2) end\n", cards.TriggerKill, func(r *Runner, api *recAPI) {
			r.OnKill(api, 0, probeAs(cards.TriggerKill))
		}},
		"turn_end": {"function on_turn_end(ctx) ctx.heal(2) end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) {
			r.OnTurnEnd(api, 0, probeAs(cards.TriggerTurnEnd))
		}},
		"per_turn": {activateScript(`ctx.heal(2)`), cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}},
		"from_graveyard": {activateScript(`ctx.heal(2)`), cards.TriggerFromGraveyard, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if !reflect.DeepEqual(api.healed, []int{2}) || l.text() != "" {
				t.Fatalf("healed %v, log %q", api.healed, l.text())
			}
		})
	}
	t.Run("on_choice", func(t *testing.T) {
		r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, `ctx.heal(2)`)), "s.lua")
		api := &recAPI{}
		r.OnChoice(api, 0, probe, "destroyed", "go")
		if !reflect.DeepEqual(api.healed, []int{2}) || l.text() != "" {
			t.Fatalf("healed %v, log %q", api.healed, l.text())
		}
	})
}

func TestHealRaisesInReadOnlyHooks(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"on_field": {"function on_field(ctx) ctx.heal(1) return 0 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) {
			r.OnField(api, 0, probeAs(cards.TriggerOnField))
		}},
		"on_attack": {"function on_attack(ctx) ctx.heal(1) return {} end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) {
			r.OnAttack(api, 0, probeAs(cards.TriggerAttack))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) ctx.heal(1) return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if len(api.healed) != 0 || !strings.Contains(l.text(), "heal is not allowed in "+name) {
				t.Fatalf("healed %v, log %q", api.healed, l.text())
			}
		})
	}
	t.Run("choice_options", func(t *testing.T) {
		src := "function choice_options(ctx) ctx.heal(1) return " + goOption + " end\nfunction on_choice(ctx, id) end\n" +
			"function on_destroyed(ctx) ctx.offer() end\n"
		r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
		api := &recAPI{}
		r.ChoiceOptions(api, 0, probe, "destroyed")
		if len(api.healed) != 0 || !strings.Contains(l.text(), "heal is not allowed in choice_options") {
			t.Fatalf("healed %v, log %q", api.healed, l.text())
		}
	})
}

func TestHealArgsValidated(t *testing.T) {
	const badValue = "heal: n must be an integer from 1 to 99"
	const badCount = "heal(n) takes exactly 1 arguments"
	for name, tc := range map[string]struct{ call, want string }{
		"zero":     {`ctx.heal(0)`, badValue},
		"too big":  {`ctx.heal(100)`, badValue},
		"fraction": {`ctx.heal(1.5)`, badValue},
		"string":   {`ctx.heal("2")`, badValue},
		"missing":  {`ctx.heal()`, badCount},
		"two args": {`ctx.heal(1, 2)`, badCount},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_destroyed(ctx) "+tc.call+" end\n", cards.TriggerDestroyed)
			api := &recAPI{}
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
			if len(api.healed) != 0 || !strings.Contains(l.text(), tc.want) {
				t.Fatalf("healed %v, log %q, want %q", api.healed, l.text(), tc.want)
			}
		})
	}
}

func TestMaxHPEveryHook(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"destroyed": {"function on_destroyed(ctx) ctx.heal(ctx.max_hp() - 28) end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) return ctx.max_hp() == 30 end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			if !r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn)) {
				t.Error("can_activate did not see max_hp 30")
			}
		}},
		"on_field": {"function on_field(ctx) return ctx.max_hp() - 29 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) {
			if b := r.OnField(api, 0, probeAs(cards.TriggerOnField)); b.Self != 1 {
				t.Errorf("on_field saw bonus %+v", b)
			}
		}},
		"on_attack": {"function on_attack(ctx) return { target_atk = -(ctx.max_hp() - 29) } end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) {
			if m := r.OnAttack(api, 0, probeAs(cards.TriggerAttack)); m.TargetATK != -1 {
				t.Errorf("on_attack saw mod %+v", m)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{maxHP: 30}
			tc.run(r, api)
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
			if name == "destroyed" && !reflect.DeepEqual(api.healed, []int{2}) {
				t.Fatalf("healed %v", api.healed)
			}
		})
	}
	t.Run("choice_options", func(t *testing.T) {
		src := "function choice_options(ctx) if ctx.max_hp() == 30 then return " + goOption + " end return {} end\nfunction on_choice(ctx, id) end\n" +
			"function on_destroyed(ctx) ctx.offer() end\n"
		r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
		api := &recAPI{maxHP: 30}
		if got := r.ChoiceOptions(api, 0, probe, "destroyed"); len(got) != 1 || l.text() != "" {
			t.Fatalf("options %v, log %q", got, l.text())
		}
	})
}
