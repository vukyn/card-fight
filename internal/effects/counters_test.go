package effects

import (
	"errors"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// loadTriggers loads src as the script of the card "probe", which lists triggers.
func loadTriggers(t *testing.T, src string, triggers ...string) (*Runner, *logs) {
	t.Helper()
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}}}
	r, err := Load(writeScript(t, "s.lua", src), meta, nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

// probeAs is the probe card listing triggers.
func probeAs(triggers ...string) engine.Card {
	c := probe
	c.Effects = nil
	for _, tr := range triggers {
		c.Effects = append(c.Effects, engine.Effect{Trigger: tr})
	}
	return c
}

func TestCounterArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"counter number":      `ctx.counter(1)`,
		"counter unknown":     `ctx.counter("rage")`,
		"counter no arg":      `ctx.counter()`,
		"counter two args":    `ctx.counter("good", "evil")`,
		"add_counter number":  `ctx.add_counter(2)`,
		"add_counter unknown": `ctx.add_counter("Growth")`,
		"add_counter nil":     `ctx.add_counter(nil)`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_kill(ctx)\n  "+call+"\nend\n", cards.TriggerKill)
			api := &recAPI{}
			r.OnKill(api, 0, probeAs(cards.TriggerKill))
			if !strings.Contains(l.text(), "on_kill") || len(api.counters) != 0 {
				t.Fatalf("log %q counters %v", l.text(), api.counters)
			}
		})
	}
}

func TestCounterAndAddCounterWork(t *testing.T) {
	src := `function on_kill(ctx)
  if ctx.counter("growth") ~= 1 then error("counter before: " .. ctx.counter("growth")) end
  ctx.add_counter("growth")
  if ctx.counter("growth") ~= 2 then error("counter after") end
end
function on_turn_end(ctx)
  ctx.add_counter("good")
end
`
	r, l := loadTriggers(t, src, cards.TriggerKill, cards.TriggerTurnEnd)
	api := &recAPI{counters: map[string]int{"growth": 1}}
	r.OnKill(api, 0, probeAs(cards.TriggerKill, cards.TriggerTurnEnd))
	r.OnTurnEnd(api, 0, probeAs(cards.TriggerKill, cards.TriggerTurnEnd))
	if l.text() != "" || api.counters["growth"] != 2 || api.counters["good"] != 1 {
		t.Fatalf("log %q counters %v", l.text(), api.counters)
	}

	// An engine refusal is a script error.
	api = &recAPI{counters: map[string]int{"growth": 1}, addCounterErr: errors.New("nope")}
	r.OnKill(api, 0, probeAs(cards.TriggerKill, cards.TriggerTurnEnd))
	if !strings.Contains(l.text(), "add_counter: nope") {
		t.Fatalf("log %q", l.text())
	}
}

func TestAddCounterRaisesOutsideKillAndTurnEnd(t *testing.T) {
	cases := map[string]struct {
		src      string
		triggers []string
		run      func(r *Runner, api *recAPI, c engine.Card)
	}{
		"on_destroyed": {"function on_destroyed(ctx) ctx.add_counter(\"good\") end\n", []string{cards.TriggerDestroyed},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnDestroyed(api, 0, c) }},
		"on_activate": {"function on_activate(ctx) ctx.add_counter(\"good\") end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnActivate(api, 0, c, cards.TriggerPerTurn) }},
		"on_choice": {"function on_activate(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) ctx.add_counter(\"good\") end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnChoice(api, 0, c, cards.TriggerPerTurn, "x") }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.triggers...)
			api := &recAPI{}
			tc.run(r, api, probeAs(tc.triggers...))
			if !strings.Contains(l.text(), "add_counter is only allowed") || len(api.counters) != 0 {
				t.Fatalf("log %q counters %v", l.text(), api.counters)
			}
		})
	}
}

func TestSacrificeSelfOnlyInOnChoice(t *testing.T) {
	src := `function on_activate(ctx) ctx.sacrifice_self() end
function choice_options(ctx) return {} end
function on_choice(ctx, id) ctx.sacrifice_self() end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn, cards.TriggerFromGraveyard)
	api := &recAPI{}
	// EFX-055: a per_turn activation may sacrifice its unit directly; a graveyard activation may not.
	r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if l.text() != "" || api.sacrificed != 1 {
		t.Fatalf("per_turn: log %q sacrificed %d", l.text(), api.sacrificed)
	}
	api = &recAPI{}
	r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
	if !strings.Contains(l.text(), "sacrifice_self is only allowed") || api.sacrificed != 0 {
		t.Fatalf("from_graveyard: log %q sacrificed %d", l.text(), api.sacrificed)
	}
	l.lines = nil
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if l.text() != "" || api.sacrificed != 1 {
		t.Fatalf("log %q sacrificed %d", l.text(), api.sacrificed)
	}
	// An engine refusal is a script error.
	api = &recAPI{sacrificeErr: errors.New("gone")}
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if !strings.Contains(l.text(), "sacrifice_self: gone") {
		t.Fatalf("log %q", l.text())
	}
}

func TestCanActivate(t *testing.T) {
	gate := func(body string) string {
		return "function on_activate(ctx) end\nfunction can_activate(ctx)\n  " + body + "\nend\n"
	}
	card := probeAs(cards.TriggerPerTurn)
	r, l := loadTriggers(t, gate(`return ctx.counter("growth") >= 2`), cards.TriggerPerTurn)
	if r.CanActivate(&recAPI{counters: map[string]int{"growth": 1}}, 0, card) {
		t.Fatal("1 growth: activatable")
	}
	if !r.CanActivate(&recAPI{counters: map[string]int{"growth": 2}}, 0, card) || l.text() != "" {
		t.Fatalf("2 growth: not activatable, log %q", l.text())
	}

	for name, body := range map[string]string{
		"number":       `return 1`,
		"nil":          `return`,
		"error":        `error("broken")`,
		"deadline":     `while true do end`,
		"draw":         `ctx.draw(0, 1) return true`,
		"free_slots":   `ctx.free_slots(0) return true`,
		"summon_token": `ctx.summon_token(0, 0, "attack", {id = "probe_token"}) return true`,
		"offer":        `ctx.offer() return true`,
		"add_counter":  `ctx.add_counter("good") return true`,
		"add_atk":      `ctx.add_atk(1) return true`,
		"sacrifice":    `ctx.sacrifice_self() return true`,
		"count":        `ctx.count_own_field({ name = "X" }) return true`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, gate(body), cards.TriggerPerTurn)
			api := &recAPI{}
			if r.CanActivate(api, 0, card) {
				t.Fatal("activatable")
			}
			if !strings.Contains(l.text(), `"probe"`) || !strings.Contains(l.text(), "can_activate") {
				t.Fatalf("log %q", l.text())
			}
			if len(api.calls) != 0 || api.offers != 0 || len(api.counters) != 0 {
				t.Fatalf("gate acted: %+v", api)
			}
		})
	}

	// No can_activate: always activatable.
	r, _ = loadTriggers(t, "function on_activate(ctx) end\n", cards.TriggerPerTurn)
	if !r.CanActivate(&recAPI{}, 0, card) {
		t.Fatal("no gate: not activatable")
	}
	var _ engine.ActivationGate = (*Runner)(nil)
}

func TestCanActivateNeedsPerTurn(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "gate.lua", Triggers: []string{cards.TriggerKill}}}}
	_, err := Load(writeScript(t, "gate.lua", "function on_kill(ctx) end\nfunction can_activate(ctx) return true end\n"), meta, nil)
	if err == nil || !strings.Contains(err.Error(), "gate.lua") || !strings.Contains(err.Error(), "can_activate") {
		t.Fatalf("err %v", err)
	}
	meta["probe"].Effects.Script = "gate2.lua"
	meta["probe"].Effects.Triggers = []string{cards.TriggerPerTurn}
	_, err = Load(writeScript(t, "gate2.lua", "function on_activate(ctx) end\ncan_activate = 1\n"), meta, nil)
	if err == nil || !strings.Contains(err.Error(), "can_activate") {
		t.Fatalf("non-function can_activate: err %v", err)
	}
}

func TestAttackedOnlyInTurnEndAndGate(t *testing.T) {
	src := `function on_turn_end(ctx)
  if ctx.attacked ~= true then error("attacked " .. tostring(ctx.attacked)) end
end
function on_kill(ctx)
  if ctx.attacked ~= nil then error("attacked visible in on_kill") end
end
`
	r, l := loadTriggers(t, src, cards.TriggerTurnEnd, cards.TriggerKill)
	c := probeAs(cards.TriggerTurnEnd, cards.TriggerKill)
	r.OnTurnEnd(&recAPI{attacked: true}, 0, c)
	r.OnKill(&recAPI{attacked: true}, 0, c)
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
	r.OnTurnEnd(&recAPI{attacked: false}, 0, c)
	if !strings.Contains(l.text(), "attacked false") {
		t.Fatalf("log %q", l.text())
	}
}

func TestTurnEndCannotOffer(t *testing.T) {
	r, l := loadTriggers(t, "function on_turn_end(ctx) ctx.offer() end\n", cards.TriggerTurnEnd)
	api := &recAPI{}
	r.OnTurnEnd(api, 0, probeAs(cards.TriggerTurnEnd))
	if api.offers != 0 || !strings.Contains(l.text(), "offer is only allowed") {
		t.Fatalf("offers %d log %q", api.offers, l.text())
	}
}

func TestSelfSlotInChoiceHooks(t *testing.T) {
	src := `function on_activate(ctx)
  if ctx.self_slot ~= nil then error("self_slot in on_activate") end
end
function choice_options(ctx)
  return {{ id = "s" .. tostring(ctx.self_slot), label = "x", label_en = "x" }}
end
function on_choice(ctx, id)
  if ctx.self_slot ~= 2 then error("self_slot " .. tostring(ctx.self_slot)) end
end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	c := probeAs(cards.TriggerPerTurn)
	r.OnActivate(&recAPI{selfSlot: 2}, 0, c, cards.TriggerPerTurn)
	opts := r.ChoiceOptions(&recAPI{selfSlot: 2}, 0, c, cards.TriggerPerTurn)
	r.OnChoice(&recAPI{selfSlot: 2}, 0, c, cards.TriggerPerTurn, "s2")
	if l.text() != "" || len(opts) != 1 || opts[0].ID != "s2" {
		t.Fatalf("log %q opts %v", l.text(), opts)
	}
	// -1 is nil.
	opts = r.ChoiceOptions(&recAPI{selfSlot: -1}, 0, c, cards.TriggerPerTurn)
	if len(opts) != 1 || opts[0].ID != "snil" {
		t.Fatalf("opts %v", opts)
	}
}
