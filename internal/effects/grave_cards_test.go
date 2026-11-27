package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestGraveCardsEveryHook: ctx.grave_cards{} reads the owner's public graveyard in every hook,
// can_cast and the other read-only ones included (EFX-049), and returns a fresh {id, name} list.
func TestGraveCardsEveryHook(t *testing.T) {
	body := `local g = ctx.grave_cards{ faction = "dragon" }
if #g ~= 1 or g[1].id ~= "egg" or g[1].name ~= "Egg" then error("bad grave_cards") end
g[1].id = "changed"`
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
			a := &recAPI{graveCards: []engine.Card{{ID: "egg", Name: "Egg"}}}
			c.run(r, a)
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
			if len(a.graveMatch) != 1 || a.graveMatch[0] != (engine.Presence{Faction: "dragon"}) {
				t.Fatalf("filters %+v", a.graveMatch)
			}
			if a.graveCards[0].ID != "egg" {
				t.Fatal("a script write reached the engine's list")
			}
		})
	}
}

func TestGraveCardsArgsValidated(t *testing.T) {
	for _, call := range []string{
		`ctx.grave_cards()`,
		`ctx.grave_cards("dragon")`,
		`ctx.grave_cards{}`,
		`ctx.grave_cards{ name = "A", faction = "dragon" }`,
		`ctx.grave_cards{ faction = "nope" }`,
		`ctx.grave_cards{ except = {"A"} }`,
		`ctx.grave_cards{ name = "" }`,
	} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_destroyed(ctx) "+call+" end\n", cards.TriggerDestroyed)
			a := &recAPI{}
			r.OnDestroyed(a, 0, probe)
			if !strings.Contains(l.text(), "grave_cards") || len(a.graveMatch) != 0 {
				t.Fatalf("log %q, calls %d", l.text(), len(a.graveMatch))
			}
		})
	}
	// name and contains pass straight through.
	r, l := loadTriggers(t, `function on_destroyed(ctx) ctx.grave_cards{ name = "Dragon Egg" } ctx.grave_cards{ contains = "Dragon" } end`+"\n", cards.TriggerDestroyed)
	a := &recAPI{}
	r.OnDestroyed(a, 0, probe)
	if l.text() != "" || len(a.graveMatch) != 2 || a.graveMatch[0].Name != "Dragon Egg" || a.graveMatch[1].Contains != "Dragon" {
		t.Fatalf("log %q filters %+v", l.text(), a.graveMatch)
	}
}
