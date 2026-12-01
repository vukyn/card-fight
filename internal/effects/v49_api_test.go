package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// RUL-022 (Lua API v49): ctx.merge(top_slot, material_slot) and the `merged` flag of own_field().

// TestMergeOnlyInCastChoice: ctx.merge is a script error in every hook but on_choice of a cast
// decision, and merges nothing there.
func TestMergeOnlyInCastChoice(t *testing.T) {
	body := `ctx.merge(0, 1)`
	type tc struct {
		src, trigger string
		run          func(r *Runner, api *recAPI)
	}
	cases := map[string]tc{
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
		"on_cast":   {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"can_cast":  {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"per_turn on_activate": {activateScript(body), cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.OnActivate(a, 0, probe, cards.TriggerPerTurn)
		}},
		"choice_options cast": {"function on_cast(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerCast, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, spellCard(), cards.TriggerCast)
		}},
		"on_choice per_turn": {strings.Replace(activateChoice, "%s", body, 1), cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, probe, cards.TriggerPerTurn, "x")
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			api := &recAPI{}
			c.run(r, api)
			if l.text() == "" || len(api.merged) != 0 {
				t.Fatalf("merge must raise; log %q merged %v", l.text(), api.merged)
			}
		})
	}
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", body, 1), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || !slices.Equal(api.merged, []string{"0:1"}) {
		t.Fatalf("cast choice: log %q merged %v", l.text(), api.merged)
	}
}

// TestMergeArgsValidated: a bad argument is a script error and merges nothing.
func TestMergeArgsValidated(t *testing.T) {
	for name, body := range map[string]string{
		"slot float":     `ctx.merge(0.5, 1)`,
		"slot string":    `ctx.merge("0", 1)`,
		"slot nil":       `ctx.merge(nil, 1)`,
		"negative top":   `ctx.merge(-1, 1)`,
		"negative mat":   `ctx.merge(0, -1)`,
		"material float": `ctx.merge(0, 1.5)`,
		"extra arg":      `ctx.merge(0, 1, 2)`,
		"missing arg":    `ctx.merge(0)`,
		"none":           `ctx.merge()`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, strings.Replace(castChoice, "%s", body, 1), cards.TriggerCast)
			api := &recAPI{}
			r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
			if l.text() == "" || len(api.merged) != 0 {
				t.Fatalf("log %q merged %v", l.text(), api.merged)
			}
		})
	}
}

func TestOwnFieldCarriesMerged(t *testing.T) {
	src := `function on_cast(ctx) end
function choice_options(ctx)
  local f = ctx.own_field()
  if not (#f == 2 and f[1].merged == true and f[2].merged == false) then error("own_field merged") end
  return {}
end
function on_choice(ctx, id) end
`
	r, l := loadTriggers(t, src, cards.TriggerCast)
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "a", Merged: true}, {Slot: 1, ID: "b"}}}
	r.ChoiceOptions(api, 0, spellCard(), cards.TriggerCast)
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}
