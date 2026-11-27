package effects

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// TestGrantExtraAttackSlotInCastChoice: grant_extra_attack(slot) reaches GrantExtraAttackAt in a
// cast spell's choice, never the source-unit path (EFX-035).
func TestGrantExtraAttackSlotInCastChoice(t *testing.T) {
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", `ctx.grant_extra_attack(2)`, 1), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || !slices.Equal(api.extraAt, []int{2}) || api.extra != 0 {
		t.Fatalf("extraAt %v extra %d log %q", api.extraAt, api.extra, l.text())
	}
}

func TestGrantExtraAttackSlotArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"negative": `ctx.grant_extra_attack(-1)`,
		"fraction": `ctx.grant_extra_attack(1.5)`,
		"string":   `ctx.grant_extra_attack("0")`,
		"two args": `ctx.grant_extra_attack(0, 1)`,
		"no arg":   `ctx.grant_extra_attack()`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, strings.Replace(castChoice, "%s", call, 1), cards.TriggerCast)
			api := &recAPI{}
			r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
			if !strings.Contains(l.text(), "grant_extra_attack") || len(api.extraAt) != 0 || api.extra != 0 {
				t.Fatalf("log %q extraAt %v extra %d", l.text(), api.extraAt, api.extra)
			}
		})
	}
	// An engine refusal (an empty slot) is a script error.
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", `ctx.grant_extra_attack(1)`, 1), cards.TriggerCast)
	api := &recAPI{extraAtErr: errors.New("empty slot")}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "grant_extra_attack: empty slot") || len(api.extraAt) != 0 {
		t.Fatalf("log %q extraAt %v", l.text(), api.extraAt)
	}
}

func TestGrantExtraAttackSlotRaisesOutsideCastChoice(t *testing.T) {
	call := `ctx.grant_extra_attack(0)`
	cases := map[string]struct {
		src      string
		triggers []string
		run      func(r *Runner, api *recAPI, c engine.Card)
	}{
		"on_cast": {"function on_cast(ctx) " + call + " end\n", []string{cards.TriggerCast},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnCast(api, 0, spellCard()) }},
		"per_turn activate": {"function on_activate(ctx) " + call + " end\n", []string{cards.TriggerPerTurn},
			func(r *Runner, api *recAPI, c engine.Card) { r.OnActivate(api, 0, c, cards.TriggerPerTurn) }},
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
			if !strings.Contains(l.text(), "grant_extra_attack") || len(api.extraAt) != 0 || api.extra != 0 {
				t.Fatalf("log %q extraAt %v extra %d", l.text(), api.extraAt, api.extra)
			}
		})
	}
}
