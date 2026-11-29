package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestPhaseEveryHook: ctx.phase() is read-only and answers in every hook, can_cast included.
func TestPhaseEveryHook(t *testing.T) {
	body := `if ctx.phase() ~= "main2" then error("bad phase") end`
	type tc struct {
		src, trigger string
		run          func(r *Runner, a *recAPI)
	}
	cases := map[string]tc{
		"destroyed":    {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
		"turn_end":     {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, a *recAPI) { r.OnTurnEnd(a, 0, probe) }},
		"per_turn":     {activateScript(body), cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.OnActivate(a, 0, probe, cards.TriggerPerTurn) }},
		"on_field":     {"function on_field(ctx) " + body + " return 0 end\n", cards.TriggerOnField, func(r *Runner, a *recAPI) { r.OnField(a, 0, probe) }},
		"on_attack":    {"function on_attack(ctx) " + body + " return {} end\n", cards.TriggerAttack, func(r *Runner, a *recAPI) { r.OnAttack(a, 0, probe) }},
		"on_cast":      {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"can_cast":     {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n", cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.CanActivate(a, 0, probe) }},
		"choice_options": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, probe, cards.TriggerDestroyed)
		}},
		"on_choice": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, probe, cards.TriggerDestroyed, "x")
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			c.run(r, &recAPI{phase: engine.PhaseMain2})
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestPhaseArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.phase(1)`, `ctx.phase("main1")`, `ctx.phase({})`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_destroyed(ctx) "+call+" end\n", cards.TriggerDestroyed)
			r.OnDestroyed(&recAPI{}, 0, probe)
			if !strings.Contains(l.text(), "phase") {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestSkipBattleOnlyInOnCast(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.skip_battle() ctx.skip_battle() end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || api.skipped != 2 {
		t.Fatalf("skipped %d, log %q", api.skipped, l.text())
	}
	call := "ctx.skip_battle()"
	cases := map[string]struct {
		src string
		run func(r *Runner, a *recAPI)
	}{
		"on_choice of a cast": {strings.Replace(castChoice, "%s", call, 1), func(r *Runner, a *recAPI) { r.OnChoice(a, 0, spellCard(), cards.TriggerCast, "x") }},
		"can_cast":            {"function on_cast(ctx) end\nfunction can_cast(ctx) " + call + " return true end\n", func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, cards.TriggerCast)
			a := &recAPI{}
			c.run(r, a)
			if a.skipped != 0 || !strings.Contains(l.text(), "skip_battle") {
				t.Fatalf("skipped %d, log %q", a.skipped, l.text())
			}
		})
	}
	r, l = loadTriggers(t, activateScript(call), cards.TriggerPerTurn)
	a := &recAPI{}
	r.OnActivate(a, 0, probe, cards.TriggerPerTurn)
	if a.skipped != 0 || !strings.Contains(l.text(), "skip_battle") {
		t.Fatalf("on_activate: skipped %d, log %q", a.skipped, l.text())
	}
}

func TestSkipBattleArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.skip_battle(1)`, `ctx.skip_battle(true)`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_cast(ctx) "+call+" end\n", cards.TriggerCast)
			a := &recAPI{}
			r.OnCast(a, 0, spellCard())
			if a.skipped != 0 || !strings.Contains(l.text(), "skip_battle") {
				t.Fatalf("skipped %d, log %q", a.skipped, l.text())
			}
		})
	}
}

func TestPayHPInCastChoiceSandbox(t *testing.T) {
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", "ctx.pay_hp(2)", 1), cards.TriggerCast)
	api := &recAPI{hp: 30}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || len(api.paid) != 1 || api.paid[0] != 2 {
		t.Fatalf("paid %v, log %q", api.paid, l.text())
	}
	// A choice of any other trigger still refuses it.
	src := "function on_activate(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) ctx.pay_hp(2) end\n"
	r, l = loadTriggers(t, src, cards.TriggerPerTurn)
	api = &recAPI{hp: 30}
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if len(api.paid) != 0 || !strings.Contains(l.text(), "pay_hp") {
		t.Fatalf("per_turn choice: paid %v, log %q", api.paid, l.text())
	}
}

// TestGraveCardsEmptyTable: an empty filter lists every monster; each entry carries
// no_special_summon (Knight Commander true, the rest false); unknown keys still raise.
func TestGraveCardsEmptyTable(t *testing.T) {
	pool, _ := loadReal(t)
	commander, ok := pool["knight_commander"]
	if !ok || !commander.NoSpecialSummon {
		t.Fatalf("knight_commander missing or not no_special_summon: %+v", commander)
	}
	body := `local g = ctx.grave_cards{}
if #g ~= 2 then error("want 2 entries") end
if g[1].id ~= "knight_commander" or g[1].no_special_summon ~= true then error("commander flag") end
if g[2].id ~= "goblin" or g[2].no_special_summon ~= false then error("goblin flag") end`
	r, l := loadTriggers(t, "function on_cast(ctx) "+body+" end\n", cards.TriggerCast)
	api := &recAPI{graveCards: []engine.Card{commander, {ID: "goblin", Name: "Goblin"}}}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || len(api.graveMatch) != 1 || api.graveMatch[0] != (engine.Presence{}) {
		t.Fatalf("log %q filters %+v", l.text(), api.graveMatch)
	}
	for _, call := range []string{`ctx.grave_cards{ except = {"A"} }`, `ctx.grave_cards{ kind = "monster" }`} {
		r, l := loadTriggers(t, "function on_cast(ctx) "+call+" end\n", cards.TriggerCast)
		a := &recAPI{}
		r.OnCast(a, 0, spellCard())
		if !strings.Contains(l.text(), "grave_cards") || len(a.graveMatch) != 0 {
			t.Fatalf("%s: log %q calls %d", call, l.text(), len(a.graveMatch))
		}
	}
}
