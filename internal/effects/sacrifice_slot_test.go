package effects

import (
	"errors"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const sacSlotScript = `function on_activate(ctx) end
function choice_options(ctx) return {} end
function on_choice(ctx, id)
  local def = ctx.sacrifice(2)
  if def ~= 5 then error("def " .. tostring(def)) end
end
`

func TestSacrificeSlotOnlyInPerTurnChoice(t *testing.T) {
	// Allowed: on_choice of a per_turn decision; the printed DEF comes back.
	r, l := loadTriggers(t, sacSlotScript, cards.TriggerPerTurn)
	api := &recAPI{sacrificeDEF: 5}
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if l.text() != "" || len(api.slotSacrificed) != 1 || api.slotSacrificed[0] != 2 {
		t.Fatalf("log %q sacrificed %v", l.text(), api.slotSacrificed)
	}
	// An engine refusal is a script error.
	api = &recAPI{sacrificeSlotErr: errors.New("empty")}
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if !strings.Contains(l.text(), "sacrifice: empty") {
		t.Fatalf("log %q", l.text())
	}

	call := "ctx.sacrifice(1)"
	card := func(trs ...string) engine.Card { return probeAs(trs...) }
	cases := map[string]struct {
		src      string
		triggers []string
		run      func(r *Runner, api *recAPI)
	}{
		"on_activate": {"function on_activate(ctx) " + call + " end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI) {
				r.OnActivate(api, 0, card(cards.TriggerPerTurn), cards.TriggerPerTurn)
			}},
		"choice_options": {"function on_activate(ctx) end\nfunction choice_options(ctx) " + call + " return {} end\nfunction on_choice(ctx, id) end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI) {
				r.ChoiceOptions(api, 0, card(cards.TriggerPerTurn), cards.TriggerPerTurn)
			}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + call + " return true end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI) { r.CanActivate(api, 0, card(cards.TriggerPerTurn)) }},
		"on_destroyed": {"function on_destroyed(ctx) " + call + " end\n", []string{cards.TriggerDestroyed},
			func(r *Runner, api *recAPI) { r.OnDestroyed(api, 0, card(cards.TriggerDestroyed)) }},
		"on_graveyard": {"function on_graveyard(ctx) " + call + " end\n", []string{cards.TriggerGraveyard},
			func(r *Runner, api *recAPI) { r.OnGraveyard(api, 0, card(cards.TriggerGraveyard)) }},
		"on_kill": {"function on_kill(ctx) " + call + " end\n", []string{cards.TriggerKill},
			func(r *Runner, api *recAPI) { r.OnKill(api, 0, card(cards.TriggerKill)) }},
		"on_turn_end": {"function on_turn_end(ctx) " + call + " end\n", []string{cards.TriggerTurnEnd},
			func(r *Runner, api *recAPI) { r.OnTurnEnd(api, 0, card(cards.TriggerTurnEnd)) }},
		"on_field": {"function on_field(ctx) " + call + " return 0 end\n", []string{cards.TriggerOnField},
			func(r *Runner, api *recAPI) { r.OnField(api, 0, card(cards.TriggerOnField)) }},
		"on_attack": {"function on_attack(ctx) " + call + " return {} end\n", []string{cards.TriggerAttack},
			func(r *Runner, api *recAPI) { r.OnAttack(api, 0, card(cards.TriggerAttack)) }},
		"on_choice of from_graveyard": {"function on_activate(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + call + " end\n", []string{cards.TriggerFromGraveyard},
			func(r *Runner, api *recAPI) {
				r.OnChoice(api, 0, card(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard, "x")
			}},
		"on_choice of destroyed": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + call + " end\n", []string{cards.TriggerDestroyed},
			func(r *Runner, api *recAPI) {
				r.OnChoice(api, 0, card(cards.TriggerDestroyed), cards.TriggerDestroyed, "x")
			}},
		"on_choice of graveyard": {"function on_graveyard(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + call + " end\n", []string{cards.TriggerGraveyard},
			func(r *Runner, api *recAPI) {
				r.OnChoice(api, 0, card(cards.TriggerGraveyard), cards.TriggerGraveyard, "x")
			}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.triggers...)
			api := &recAPI{}
			tc.run(r, api)
			if !strings.Contains(l.text(), "sacrifice is only allowed") || len(api.slotSacrificed) != 0 {
				t.Fatalf("log %q sacrificed %v", l.text(), api.slotSacrificed)
			}
		})
	}
}

func TestSacrificeSlotArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"no arg":     `ctx.sacrifice()`,
		"two args":   `ctx.sacrifice(1, 2)`,
		"string":     `ctx.sacrifice("1")`,
		"nil":        `ctx.sacrifice(nil)`,
		"fraction":   `ctx.sacrifice(1.5)`,
		"negative":   `ctx.sacrifice(-1)`,
		"huge":       `ctx.sacrifice(1000)`,
		"boolean":    `ctx.sacrifice(true)`,
		"table":      `ctx.sacrifice({})`,
		"nan":        `ctx.sacrifice(0/0)`,
		"infinity":   `ctx.sacrifice(1/0)`,
		"neg zero-1": `ctx.sacrifice(-0.5)`,
	} {
		t.Run(name, func(t *testing.T) {
			src := "function on_activate(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + call + " end\n"
			r, l := loadTriggers(t, src, cards.TriggerPerTurn)
			api := &recAPI{}
			r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
			// The specific error text proves ctx.sacrifice exists and rejects the call itself,
			// not just that the script failed somewhere.
			got := l.text()
			if !strings.Contains(got, "sacrifice(slot) takes exactly") && !strings.Contains(got, "sacrifice: slot must be") {
				t.Fatalf("log %q lacks the sacrifice(slot) argument error", got)
			}
			if !strings.Contains(got, "on_choice") || len(api.slotSacrificed) != 0 {
				t.Fatalf("log %q sacrificed %v", l.text(), api.slotSacrificed)
			}
		})
	}
}
