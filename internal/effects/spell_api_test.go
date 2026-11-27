package effects

import (
	"errors"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestSpellCardsEveryHook(t *testing.T) {
	body := `local s = ctx.spell_cards()
if #s ~= 2 or s[1].player ~= 0 or s[1].zone ~= "1" or s[1].id ~= "a" or s[1].name ~= "A" or s[2].zone ~= "env" or s[2].player ~= 1 then error("bad spell_cards") end
s[1].id = "changed"`
	refs := []engine.SpellRef{{Player: 0, Zone: "1", ID: "a", Name: "A"}, {Player: 1, Zone: "env", ID: "b", Name: "B"}}
	api := func() *recAPI { return &recAPI{spellCards: refs} }
	type tc struct {
		src, trigger string
		run          func(r *Runner, a *recAPI)
	}
	cases := map[string]tc{
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
		"graveyard": {"function on_graveyard(ctx) " + body + " end\n", cards.TriggerGraveyard, func(r *Runner, a *recAPI) { r.OnGraveyard(a, 0, probe) }},
		"kill":      {"function on_kill(ctx) " + body + " end\n", cards.TriggerKill, func(r *Runner, a *recAPI) { r.OnKill(a, 0, probe) }},
		"turn_end":  {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, a *recAPI) { r.OnTurnEnd(a, 0, probe) }},
		"per_turn":  {activateScript(body), cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.OnActivate(a, 0, probe, cards.TriggerPerTurn) }},
		"on_field":  {"function on_field(ctx) " + body + " return 0 end\n", cards.TriggerOnField, func(r *Runner, a *recAPI) { r.OnField(a, 0, probe) }},
		"on_attack": {"function on_attack(ctx) " + body + " return {} end\n", cards.TriggerAttack, func(r *Runner, a *recAPI) { r.OnAttack(a, 0, probe) }},
		"on_cast":   {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"can_cast":  {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n", cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.CanActivate(a, 0, probe)
		}},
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
			a := api()
			c.run(r, a)
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
			if a.spellCards[0].ID != "a" {
				t.Fatal("a script write reached the engine's list")
			}
		})
	}
}

// activateChoice is a per_turn / from_graveyard script whose on_choice runs %s.
const activateChoice = `function on_activate(ctx) end
function choice_options(ctx) return {} end
function on_choice(ctx, id)
  %s
end
`

// TestDestroySpellStillRaisesElsewhere: destroy_spell is a script error in every hook except
// on_choice of a cast or a per_turn decision, and nothing is destroyed.
func TestDestroySpellStillRaisesElsewhere(t *testing.T) {
	body := `ctx.destroy_spell(0, "1")`
	type tc struct {
		src, trigger string
		run          func(r *Runner, api *recAPI)
	}
	cases := map[string]tc{
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) { r.OnDestroyed(api, 0, probe) }},
		"graveyard": {"function on_graveyard(ctx) " + body + " end\n", cards.TriggerGraveyard, func(r *Runner, api *recAPI) { r.OnGraveyard(api, 0, probe) }},
		"kill":      {"function on_kill(ctx) " + body + " end\n", cards.TriggerKill, func(r *Runner, api *recAPI) { r.OnKill(api, 0, probe) }},
		"turn_end":  {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) { r.OnTurnEnd(api, 0, probe) }},
		"per_turn":  {activateScript(body), cards.TriggerPerTurn, func(r *Runner, api *recAPI) { r.OnActivate(api, 0, probe, cards.TriggerPerTurn) }},
		"from_graveyard": {activateScript(body), cards.TriggerFromGraveyard, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probe, cards.TriggerFromGraveyard)
		}},
		"on_field":     {"function on_field(ctx) " + body + " return 0 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) { r.OnField(api, 0, probe) }},
		"on_attack":    {"function on_attack(ctx) " + body + " return {} end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) { r.OnAttack(api, 0, probe) }},
		"on_cast":      {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, api *recAPI) { r.OnCast(api, 0, spellCard()) }},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) { r.CanActivate(api, 0, probe) }},
		"can_cast":     {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, api *recAPI) { r.CanCast(api, 0, spellCard()) }},
		"choice_options": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.ChoiceOptions(api, 0, probe, cards.TriggerDestroyed)
		}},
		"on_choice destroyed": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnChoice(api, 0, probe, cards.TriggerDestroyed, "x")
		}},
		"on_choice graveyard": {"function on_graveyard(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + body + " end\n", cards.TriggerGraveyard, func(r *Runner, api *recAPI) {
			r.OnChoice(api, 0, probe, cards.TriggerGraveyard, "x")
		}},
		"on_choice from_graveyard": {strings.Replace(activateChoice, "%s", body, 1), cards.TriggerFromGraveyard, func(r *Runner, api *recAPI) {
			r.OnChoice(api, 0, probe, cards.TriggerFromGraveyard, "x")
		}},
		"choice_options per_turn": {"function on_activate(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.ChoiceOptions(api, 0, probe, cards.TriggerPerTurn)
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			api := &recAPI{}
			c.run(r, api)
			if l.text() == "" || len(api.destroyed) != 0 {
				t.Fatalf("destroy_spell must raise; log %q destroyed %v", l.text(), api.destroyed)
			}
		})
	}
	// Allowed in on_choice of a cast.
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", body, 1), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || len(api.destroyed) != 1 || api.destroyed[0] != "0:1" {
		t.Fatalf("cast choice: log %q destroyed %v", l.text(), api.destroyed)
	}
}

// TestDestroySpellInPerTurnChoice: Lua API v18 allows destroy_spell in on_choice of a per_turn
// decision (an environment's or a field unit's activation).
func TestDestroySpellInPerTurnChoice(t *testing.T) {
	r, l := loadTriggers(t, strings.Replace(activateChoice, "%s", `ctx.destroy_spell(1, "env")`, 1), cards.TriggerPerTurn)
	api := &recAPI{}
	r.OnChoice(api, 0, probe, cards.TriggerPerTurn, "x")
	if l.text() != "" || len(api.destroyed) != 1 || api.destroyed[0] != "1:env" {
		t.Fatalf("per_turn choice: log %q destroyed %v", l.text(), api.destroyed)
	}
	// The engine's refusal still surfaces as a script error.
	r.OnChoice(&recAPI{destroyErr: errors.New("empty zone")}, 0, probe, cards.TriggerPerTurn, "x")
	if !strings.Contains(l.text(), "empty zone") {
		t.Fatalf("engine error: %q", l.text())
	}
}

func TestDestroySpellArgsValidated(t *testing.T) {
	run := func(call string) (*recAPI, string) {
		src := strings.Replace(castChoice, "%s", call, 1)
		r, l := loadTriggers(t, src, cards.TriggerCast)
		api := &recAPI{}
		r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
		return api, l.text()
	}
	for call, want := range map[string]string{
		`ctx.destroy_spell(0, "0")`:   "0:0",
		`ctx.destroy_spell(1, "2")`:   "1:2",
		`ctx.destroy_spell(1, "env")`: "1:env",
	} {
		if api, log := run(call); log != "" || len(api.destroyed) != 1 || api.destroyed[0] != want {
			t.Errorf("%s: log %q destroyed %v", call, log, api.destroyed)
		}
	}
	for _, call := range []string{
		"ctx.destroy_spell()", `ctx.destroy_spell(0)`, `ctx.destroy_spell(0, "0", 1)`,
		`ctx.destroy_spell(2, "0")`, `ctx.destroy_spell(-1, "0")`, `ctx.destroy_spell(0.5, "0")`, `ctx.destroy_spell("0", "0")`,
		`ctx.destroy_spell(0, "")`, `ctx.destroy_spell(0, "3")`, `ctx.destroy_spell(0, "x")`, `ctx.destroy_spell(0, 1)`, `ctx.destroy_spell(0, nil)`,
	} {
		if api, log := run(call); log == "" || len(api.destroyed) != 0 {
			t.Errorf("%s: log %q destroyed %v", call, log, api.destroyed)
		}
	}
	src := strings.Replace(castChoice, "%s", `ctx.destroy_spell(0, "1")`, 1)
	r, l := loadTriggers(t, src, cards.TriggerCast)
	r.OnChoice(&recAPI{destroyErr: errors.New("empty zone")}, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "empty zone") {
		t.Errorf("engine error: %q", l.text())
	}
}
