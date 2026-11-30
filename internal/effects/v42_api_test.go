package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestRecallOnlyInChoiceOfPerTurnOrCast: ctx.recall is a script error in every hook but on_choice
// of a per_turn or cast decision, and nothing is recalled there.
func TestRecallOnlyInChoiceOfPerTurnOrCast(t *testing.T) {
	body := `ctx.recall(0, 1, "hand")`
	type tc struct {
		src, trigger string
		run          func(r *Runner, api *recAPI)
	}
	cases := map[string]tc{
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
		"graveyard": {"function on_graveyard(ctx) " + body + " end\n", cards.TriggerGraveyard, func(r *Runner, a *recAPI) { r.OnGraveyard(a, 0, probe) }},
		"kill":      {"function on_kill(ctx) " + body + " end\n", cards.TriggerKill, func(r *Runner, a *recAPI) { r.OnKill(a, 0, probe) }},
		"turn_end":  {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, a *recAPI) { r.OnTurnEnd(a, 0, probe) }},
		"per_turn on_activate": {activateScript(body), cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.OnActivate(a, 0, probe, cards.TriggerPerTurn)
		}},
		"on_field":  {"function on_field(ctx) " + body + " return 0 end\n", cards.TriggerOnField, func(r *Runner, a *recAPI) { r.OnField(a, 0, probe) }},
		"on_attack": {"function on_attack(ctx) " + body + " return {} end\n", cards.TriggerAttack, func(r *Runner, a *recAPI) { r.OnAttack(a, 0, probe) }},
		"on_cast":   {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"can_cast":  {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n", cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.CanActivate(a, 0, probe)
		}},
		"choice_options cast": {"function on_cast(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerCast, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, spellCard(), cards.TriggerCast)
		}},
		"on_choice destroyed": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, probe, cards.TriggerDestroyed, "x")
		}},
		"on_choice from_graveyard": {strings.Replace(activateChoice, "%s", body, 1), cards.TriggerFromGraveyard, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, probe, cards.TriggerFromGraveyard, "x")
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			api := &recAPI{}
			c.run(r, api)
			if l.text() == "" || len(api.recalled) != 0 {
				t.Fatalf("recall must raise; log %q recalled %v", l.text(), api.recalled)
			}
		})
	}
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", body, 1), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || !reflect.DeepEqual(api.recalled, []string{"0:1:hand"}) {
		t.Fatalf("cast choice: log %q recalled %v", l.text(), api.recalled)
	}
	r, l = loadTriggers(t, strings.Replace(activateChoice, "%s", `ctx.recall(1, 2, "deck")`, 1), cards.TriggerPerTurn)
	api = &recAPI{}
	r.OnChoice(api, 0, probe, cards.TriggerPerTurn, "x")
	if l.text() != "" || !reflect.DeepEqual(api.recalled, []string{"1:2:deck"}) {
		t.Fatalf("per_turn choice: log %q recalled %v", l.text(), api.recalled)
	}
}

// TestRecallArgsValidated: a bad player, slot, destination or argument count is a script error and
// recalls nothing.
func TestRecallArgsValidated(t *testing.T) {
	for name, body := range map[string]string{
		"player 2":      `ctx.recall(2, 0, "hand")`,
		"player -1":     `ctx.recall(-1, 0, "hand")`,
		"player string": `ctx.recall("0", 0, "hand")`,
		"slot float":    `ctx.recall(0, 1.5, "hand")`,
		"slot string":   `ctx.recall(0, "1", "hand")`,
		"slot nil":      `ctx.recall(0, nil, "hand")`,
		"slot negative": `ctx.recall(0, -1, "hand")`,
		"to other":      `ctx.recall(0, 0, "grave")`,
		"to empty":      `ctx.recall(0, 0, "")`,
		"to upper":      `ctx.recall(0, 0, "Hand")`,
		"to number":     `ctx.recall(0, 0, 1)`,
		"extra arg":     `ctx.recall(0, 0, "hand", 1)`,
		"missing arg":   `ctx.recall(0, 0)`,
		"none":          `ctx.recall()`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, strings.Replace(castChoice, "%s", body, 1), cards.TriggerCast)
			api := &recAPI{}
			r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
			if l.text() == "" || len(api.recalled) != 0 {
				t.Fatalf("must raise; log %q recalled %v", l.text(), api.recalled)
			}
		})
	}
	// An empty slot is the engine's refusal: the engine error becomes a script error.
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", `ctx.recall(0, 0, "deck")`, 1), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || !reflect.DeepEqual(api.recalled, []string{"0:0:deck"}) {
		t.Fatalf("valid call: log %q recalled %v", l.text(), api.recalled)
	}
}

// TestTrapAttackerResult: attacker and draw parse, alone and together.
func TestTrapAttackerResult(t *testing.T) {
	for body, want := range map[string]engine.TrapResult{
		`return { attacker = "deck" }`:                   {AttackerTo: engine.RecallDeck},
		`return { attacker = "hand", draw = 1 }`:         {AttackerTo: engine.RecallHand, Draw: 1},
		`return { draw = 2 }`:                            {Draw: 2},
		`return { draw = 1, attacker_atk = -2 }`:         {Draw: 1, AttackerATK: -2},
		`return { draw = 2, cancel = true }`:             {Draw: 2, Cancel: true},
		`return { draw = 1, ward = "damage" }`:           {Draw: 1, Ward: engine.WardDamage},
		`return { attacker = "hand", attacker_atk = 0 }`: {AttackerTo: engine.RecallHand},
		`return { attacker = "deck", redirect = {} }`:    {AttackerTo: engine.RecallDeck, Redirect: []int{}},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		if got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent); !reflect.DeepEqual(got, want) || l.text() != "" {
			t.Fatalf("%s: %+v log %q", body, got, l.text())
		}
	}
}

// TestTrapAttackerInvalidCombos: attacker with a result that changes or ends the attack voids the
// whole result, draw included; one log line each.
func TestTrapAttackerInvalidCombos(t *testing.T) {
	for name, body := range map[string]string{
		"cancel":       `return { attacker = "hand", cancel = true }`,
		"redirect":     `return { attacker = "deck", redirect = {1} }`,
		"attacker_atk": `return { attacker = "hand", attacker_atk = -1 }`,
		"target_def":   `return { attacker = "hand", target_def = 2 }`,
		"destroy":      `return { attacker = "deck", destroy = "attacker" }`,
		"ward":         `return { attacker = "hand", ward = "destroy" }`,
		"with draw":    `return { attacker = "hand", draw = 1, cancel = true }`,
		"bad value":    `return { attacker = "grave" }`,
		"not string":   `return { attacker = true }`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
		if !reflect.DeepEqual(got, engine.TrapResult{}) || strings.Count(l.text(), "probe") != 1 {
			t.Fatalf("%s: %+v log %q", name, got, l.text())
		}
	}
}

// TestTrapDrawRange: draw is an integer 1..2; anything else voids the result.
func TestTrapDrawRange(t *testing.T) {
	for _, v := range []string{"0", "3", "1.5", "-1", `"1"`, "true"} {
		r, l := loadTrap(t, "function on_trigger(ctx) return { draw = "+v+", attacker_atk = -1 } end")
		got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
		if !reflect.DeepEqual(got, engine.TrapResult{}) || strings.Count(l.text(), "probe") != 1 {
			t.Fatalf("draw %s: %+v log %q", v, got, l.text())
		}
	}
}
