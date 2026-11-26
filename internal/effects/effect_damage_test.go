package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

func TestEffectDamageAllowedHooks(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"destroyed": {"function on_destroyed(ctx) ctx.damage(2) end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
		}},
		"graveyard": {"function on_graveyard(ctx) ctx.damage(2) end\n", cards.TriggerGraveyard, func(r *Runner, api *recAPI) {
			r.OnGraveyard(api, 0, probeAs(cards.TriggerGraveyard))
		}},
		"kill": {"function on_kill(ctx) ctx.damage(2) end\n", cards.TriggerKill, func(r *Runner, api *recAPI) {
			r.OnKill(api, 0, probeAs(cards.TriggerKill))
		}},
		"turn_end": {"function on_turn_end(ctx) ctx.damage(2) end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) {
			r.OnTurnEnd(api, 0, probeAs(cards.TriggerTurnEnd))
		}},
		"per_turn": {activateScript(`ctx.damage(2)`), cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if !reflect.DeepEqual(api.damaged, []int{2}) || l.text() != "" {
				t.Fatalf("damaged %v, log %q", api.damaged, l.text())
			}
		})
	}
	t.Run("on_choice", func(t *testing.T) {
		r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, `ctx.damage(2)`)), "s.lua")
		api := &recAPI{}
		r.OnChoice(api, 0, probe, "destroyed", "go")
		if !reflect.DeepEqual(api.damaged, []int{2}) || l.text() != "" {
			t.Fatalf("damaged %v, log %q", api.damaged, l.text())
		}
	})
}

func TestEffectDamageRaisesReadOnly(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"on_field": {"function on_field(ctx) ctx.damage(1) return 0 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) {
			r.OnField(api, 0, probeAs(cards.TriggerOnField))
		}},
		"on_attack": {"function on_attack(ctx) ctx.damage(1) return {} end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) {
			r.OnAttack(api, 0, probeAs(cards.TriggerAttack))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) ctx.damage(1) return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if len(api.damaged) != 0 || !strings.Contains(l.text(), "damage is not allowed in "+name) {
				t.Fatalf("damaged %v, log %q", api.damaged, l.text())
			}
		})
	}
	t.Run("choice_options", func(t *testing.T) {
		src := "function choice_options(ctx) ctx.damage(1) return " + goOption + " end\nfunction on_choice(ctx, id) end\n" +
			"function on_destroyed(ctx) ctx.offer() end\n"
		r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
		api := &recAPI{}
		r.ChoiceOptions(api, 0, probe, "destroyed")
		if len(api.damaged) != 0 || !strings.Contains(l.text(), "damage is not allowed in choice_options") {
			t.Fatalf("damaged %v, log %q", api.damaged, l.text())
		}
	})
}

func TestEffectDamageArgsValidated(t *testing.T) {
	const badValue = "damage: n must be an integer from 1 to 9"
	const badCount = "damage(n) takes exactly 1 arguments"
	for name, tc := range map[string]struct{ call, want string }{
		"zero":     {`ctx.damage(0)`, badValue + ", got 0"},
		"ten":      {`ctx.damage(10)`, badValue + ", got 10"},
		"fraction": {`ctx.damage(1.5)`, badValue + ", got 1.5"},
		"string":   {`ctx.damage("2")`, badValue},
		"missing":  {`ctx.damage()`, badCount},
		"two args": {`ctx.damage(1, 2)`, badCount},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_destroyed(ctx) "+tc.call+" end\n", cards.TriggerDestroyed)
			api := &recAPI{}
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
			if len(api.damaged) != 0 || !strings.Contains(l.text(), tc.want) {
				t.Fatalf("damaged %v, log %q, want %q", api.damaged, l.text(), tc.want)
			}
		})
	}
}

func TestEndAttacksOnlyPerTurnActivate(t *testing.T) {
	r, l := loadTriggers(t, activateScript(`ctx.end_attacks()`), cards.TriggerPerTurn, cards.TriggerFromGraveyard)
	c := probeAs(cards.TriggerPerTurn, cards.TriggerFromGraveyard)
	api := &recAPI{}
	r.OnActivate(api, 0, c, cards.TriggerPerTurn)
	if api.ended != 1 || l.text() != "" {
		t.Fatalf("per_turn: ended %d, log %q", api.ended, l.text())
	}
	r.OnActivate(api, 0, c, cards.TriggerFromGraveyard)
	if api.ended != 1 || !strings.Contains(l.text(), "end_attacks is only allowed for a per_turn effect") {
		t.Fatalf("from_graveyard: ended %d, log %q", api.ended, l.text())
	}
	for name, tc := range map[string]struct {
		src, trigger string
		run          func(r *Runner, api *recAPI)
	}{
		"destroyed": {"function on_destroyed(ctx) ctx.end_attacks() end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
		}},
		"turn_end": {"function on_turn_end(ctx) ctx.end_attacks() end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) {
			r.OnTurnEnd(api, 0, probeAs(cards.TriggerTurnEnd))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) ctx.end_attacks() return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn))
		}},
	} {
		r, l := loadTriggers(t, tc.src, tc.trigger)
		a := &recAPI{}
		tc.run(r, a)
		if a.ended != 0 || !strings.Contains(l.text(), "end_attacks is only allowed") {
			t.Errorf("%s: ended %d, log %q", name, a.ended, l.text())
		}
	}
}

func TestAttackedReadableInGate(t *testing.T) {
	src := "function on_activate(ctx) end\nfunction can_activate(ctx) return not ctx.attacked end\n"
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	c := probeAs(cards.TriggerPerTurn)
	if !r.CanActivate(&recAPI{attacked: false}, 0, c) {
		t.Error("gate refused a unit that did not attack")
	}
	if r.CanActivate(&recAPI{attacked: true}, 0, c) {
		t.Error("gate allowed a unit that attacked")
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}
