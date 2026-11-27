package effects

import (
	"errors"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestPayHPInOnCast(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.pay_hp(3) end\n", cards.TriggerCast)
	api := &recAPI{hp: 30}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || len(api.paid) != 1 || api.paid[0] != 3 {
		t.Fatalf("paid %v, log %q", api.paid, l.text())
	}
	// A refusal from the engine (HP too low) is a script error and pays nothing.
	api = &recAPI{hp: 3, payErr: errors.New("hp too low")}
	r.OnCast(api, 0, spellCard())
	if len(api.paid) != 0 || !strings.Contains(l.text(), "pay_hp") {
		t.Fatalf("paid %v, log %q", api.paid, l.text())
	}
}

func TestPayHPRaisesInCastChoice(t *testing.T) {
	src := strings.Replace(castChoice, "%s", "ctx.pay_hp(1)", 1)
	r, l := loadTriggers(t, src, cards.TriggerCast)
	api := &recAPI{hp: 30}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if len(api.paid) != 0 || !strings.Contains(l.text(), "pay_hp") {
		t.Fatalf("paid %v, log %q", api.paid, l.text())
	}
}

func TestPayHPRaisesInCanCast(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) ctx.pay_hp(1) return true end\n", cards.TriggerCast)
	api := &recAPI{hp: 30}
	if r.CanCast(api, 0, spellCard()) || len(api.paid) != 0 || !strings.Contains(l.text(), "pay_hp") {
		t.Fatalf("paid %v, log %q", api.paid, l.text())
	}
}

func TestAddCounterSlotInCastChoice(t *testing.T) {
	src := strings.Replace(castChoice, "%s", `ctx.add_counter("growth", 0)`, 1)
	r, l := loadTriggers(t, src, cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || len(api.counterAt) != 1 || api.counterAt[0] != "growth:0" {
		t.Fatalf("counterAt %v, log %q", api.counterAt, l.text())
	}
	// The two-arg form never reached the source-unit AddCounter path.
	if len(api.counters) != 0 {
		t.Fatalf("counters %v", api.counters)
	}
}

func TestAddCounterSlotArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"negative slot": `ctx.add_counter("growth", -1)`,
		"fraction slot": `ctx.add_counter("growth", 1.5)`,
		"string slot":   `ctx.add_counter("growth", "0")`,
		"unknown kind":  `ctx.add_counter("nope", 0)`,
		"three args":    `ctx.add_counter("growth", 0, 1)`,
		"one arg":       `ctx.add_counter("growth")`,
		"no args":       `ctx.add_counter()`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, strings.Replace(castChoice, "%s", call, 1), cards.TriggerCast)
			api := &recAPI{}
			r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
			if !strings.Contains(l.text(), "add_counter") || len(api.counterAt)+len(api.counters) != 0 {
				t.Fatalf("log %q counterAt %v counters %v", l.text(), api.counterAt, api.counters)
			}
		})
	}
	// An empty slot is refused by the engine: a script error.
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", `ctx.add_counter("growth", 2)`, 1), cards.TriggerCast)
	api := &recAPI{addCounterAtErr: errors.New("empty slot")}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "add_counter: empty slot") || len(api.counterAt) != 0 {
		t.Fatalf("log %q counterAt %v", l.text(), api.counterAt)
	}
}

func TestAddCounterSlotRaisesOutsideCastChoice(t *testing.T) {
	call := `ctx.add_counter("growth", 0)`
	cases := map[string]struct {
		src      string
		triggers []string
		run      func(r *Runner, api *recAPI, c engine.Card)
	}{
		"on_kill": {"function on_kill(ctx) " + call + " end\n", []string{cards.TriggerKill},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnKill(api, 0, c) }},
		"on_turn_end": {"function on_turn_end(ctx) " + call + " end\n", []string{cards.TriggerTurnEnd},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnTurnEnd(api, 0, c) }},
		"on_cast": {"function on_cast(ctx) " + call + " end\n", []string{cards.TriggerCast},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnCast(api, 0, spellCard()) }},
		"on_choice per_turn": {"function on_activate(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + call + " end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnChoice(api, 0, c, cards.TriggerPerTurn, "x") }},
		"can_cast": {"function on_cast(ctx) end\nfunction can_cast(ctx) " + call + " return true end\n", []string{cards.TriggerCast},
			func(r *Runner, api *recAPI, c engine.Card) { r.CanCast(api, 0, spellCard()) }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.triggers...)
			api := &recAPI{}
			tc.run(r, api, probeAs(tc.triggers...))
			if !strings.Contains(l.text(), "add_counter") || len(api.counterAt) != 0 {
				t.Fatalf("log %q counterAt %v", l.text(), api.counterAt)
			}
		})
	}
}

func TestOwnFieldInCanCast(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) return #ctx.own_field() > 0 end\n", cards.TriggerCast)
	if r.CanCast(&recAPI{}, 0, spellCard()) || l.text() != "" {
		t.Fatalf("empty field must be false, log %q", l.text())
	}
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "x", Name: "X", DEF: 1}}}
	if !r.CanCast(api, 0, spellCard()) || l.text() != "" {
		t.Fatalf("one unit must be true, log %q", l.text())
	}
}
