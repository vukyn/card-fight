package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// activateScript is a per_turn card script whose on_activate runs body.
func activateScript(body string) string {
	return "function on_activate(ctx)\n  " + body + "\nend\n"
}

func TestPayHPAndGrantBinding(t *testing.T) {
	r, l := loadTriggers(t, activateScript(`ctx.pay_hp(2)
  ctx.grant_extra_attack()`), cards.TriggerPerTurn)
	api := &recAPI{}
	r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if !reflect.DeepEqual(api.paid, []int{2}) || api.extra != 1 || l.text() != "" {
		t.Fatalf("paid %v, extra %d, log %q", api.paid, api.extra, l.text())
	}
}

func TestPayHPArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"no args":  `ctx.pay_hp()`,
		"two args": `ctx.pay_hp(1, 2)`,
		"zero":     `ctx.pay_hp(0)`,
		"too big":  `ctx.pay_hp(100)`,
		"fraction": `ctx.pay_hp(1.5)`,
		"string":   `ctx.pay_hp("2")`,
		"negative": `ctx.pay_hp(-1)`,
		"too much": `ctx.pay_hp(2)`, // the engine refuses: HP not above n
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, activateScript(call+"\n  ctx.grant_extra_attack()"), cards.TriggerPerTurn)
			api := &recAPI{}
			if name == "too much" {
				api.payErr = engine.ErrBadPayment
			}
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
			// A refused payment is a script error: the effect stops before its grant.
			if len(api.paid) != 0 || api.extra != 0 || !strings.Contains(l.text(), "pay_hp") {
				t.Fatalf("paid %v, extra %d, log %q", api.paid, api.extra, l.text())
			}
		})
	}
}

// TestPayHPOnlyInActivateAndCast: pay_hp raises in every hook but on_activate and on_cast.
func TestPayHPOnlyInActivateAndCast(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"kill": {"function on_kill(ctx) ctx.pay_hp(1) end\n", cards.TriggerKill, func(r *Runner, api *recAPI) {
			r.OnKill(api, 0, probeAs(cards.TriggerKill))
		}},
		"turn_end": {"function on_turn_end(ctx) ctx.pay_hp(1) end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) {
			r.OnTurnEnd(api, 0, probeAs(cards.TriggerTurnEnd))
		}},
		"destroyed": {"function on_destroyed(ctx) ctx.pay_hp(1) end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) ctx.pay_hp(1) return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn))
		}},
		"on_field": {"function on_field(ctx) ctx.pay_hp(1) return 0 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) {
			r.OnField(api, 0, probeAs(cards.TriggerOnField))
		}},
		"on_attack": {"function on_attack(ctx) ctx.pay_hp(1) return {} end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) {
			r.OnAttack(api, 0, probeAs(cards.TriggerAttack))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if len(api.paid) != 0 || !strings.Contains(l.text(), "pay_hp") {
				t.Fatalf("paid %v, log %q", api.paid, l.text())
			}
		})
	}
	t.Run("on_choice", func(t *testing.T) {
		r, l := load(t, writeScript(t, "s.lua", choiceScript(goOption, `ctx.pay_hp(1)`)), "s.lua")
		api := &recAPI{}
		r.OnChoice(api, 0, probe, "destroyed", "go")
		if len(api.paid) != 0 || !strings.Contains(l.text(), "pay_hp") {
			t.Fatalf("paid %v, log %q", api.paid, l.text())
		}
	})
}

func TestGrantExtraAttackValidated(t *testing.T) {
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"args": {activateScript(`ctx.grant_extra_attack(1)`), cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}},
		"from_graveyard": {activateScript(`ctx.grant_extra_attack()`), cards.TriggerFromGraveyard, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
		}},
		"kill": {"function on_kill(ctx) ctx.grant_extra_attack() end\n", cards.TriggerKill, func(r *Runner, api *recAPI) {
			r.OnKill(api, 0, probeAs(cards.TriggerKill))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) ctx.grant_extra_attack() return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn))
		}},
		"engine refuses": {activateScript(`ctx.grant_extra_attack()`), cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			api.extraErr = engine.ErrBadExtraAttack
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if api.extra != 0 || !strings.Contains(l.text(), "grant_extra_attack") {
				t.Fatalf("extra %d, log %q", api.extra, l.text())
			}
		})
	}
}

// TestOwnerHPReadable: owner_hp works in every hook, can_activate included, and takes no
// argument.
func TestOwnerHPReadable(t *testing.T) {
	gate := "function on_activate(ctx) end\nfunction can_activate(ctx) return ctx.owner_hp() > 2 end\n"
	r, l := loadTriggers(t, gate, cards.TriggerPerTurn)
	card := probeAs(cards.TriggerPerTurn)
	if r.CanActivate(&recAPI{hp: 2}, 0, card) || !r.CanActivate(&recAPI{hp: 3}, 0, card) || l.text() != "" {
		t.Fatalf("gate on owner_hp wrong, log %q", l.text())
	}
	r, l = loadTriggers(t, "function on_field(ctx) return ctx.owner_hp() end\n", cards.TriggerOnField)
	if got := r.OnField(&recAPI{hp: 7}, 0, probeAs(cards.TriggerOnField)); !reflect.DeepEqual(got, engine.FieldBonus{Self: 7}) || l.text() != "" {
		t.Fatalf("on_field owner_hp = %+v, log %q", got, l.text())
	}
	r, l = loadTriggers(t, activateScript(`ctx.owner_hp(1)`), cards.TriggerPerTurn)
	r.OnActivate(&recAPI{}, 0, card, cards.TriggerPerTurn)
	if !strings.Contains(l.text(), "owner_hp") {
		t.Fatalf("owner_hp(1) accepted, log %q", l.text())
	}
}
