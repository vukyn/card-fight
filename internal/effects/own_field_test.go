package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestOwnFieldOnlyInChoiceAndGate(t *testing.T) {
	// Allowed in all three hooks; the table has slot, id, name, def.
	src := `function on_activate(ctx) end
function can_activate(ctx)
  local f = ctx.own_field()
  return #f == 1 and f[1].slot == 3 and f[1].id == "x" and f[1].name == "X" and f[1].def == 4
end
function choice_options(ctx)
  local f = ctx.own_field()
  if #f ~= 1 or f[1].slot ~= 3 or f[1].def ~= 4 then error("options") end
  return {}
end
function on_choice(ctx, id)
  if #ctx.own_field() ~= 1 then error("choice") end
end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 3, ID: "x", Name: "X", DEF: 4}}}
	if !r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn)) {
		t.Fatalf("gate false, log %q", l.text())
	}
	r.ChoiceOptions(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	r.OnChoice(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if l.text() != "" || api.ownFieldCalls != 3 {
		t.Fatalf("log %q calls %d", l.text(), api.ownFieldCalls)
	}

	// can_cast answers too (the spell cast gate).
	rc, lc := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) return #ctx.own_field() == 1 end\n", cards.TriggerCast)
	apic := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "x", Name: "X", DEF: 1}}}
	if !rc.CanCast(apic, 0, spellCard()) || lc.text() != "" || apic.ownFieldCalls != 1 {
		t.Fatalf("can_cast: log %q calls %d", lc.text(), apic.ownFieldCalls)
	}

	// on_cast answers too since v34 (CRD-015, Hung King's Offering reads its own field).
	ro, lo := loadTriggers(t, "function on_cast(ctx) if #ctx.own_field() ~= 1 or #ctx.opp_field() ~= 0 then error(\"cast\") end end\n", cards.TriggerCast)
	apio := &recAPI{ownField: []engine.FieldUnit{{Slot: 2, ID: "x", Name: "X", DEF: 1}}}
	ro.OnCast(apio, 0, spellCard())
	if lo.text() != "" || apio.ownFieldCalls != 1 {
		t.Fatalf("on_cast: log %q calls %d", lo.text(), apio.ownFieldCalls)
	}

	call := "ctx.own_field()"
	card := func(trs ...string) engine.Card { return probeAs(trs...) }
	cases := map[string]struct {
		src      string
		triggers []string
		run      func(r *Runner, api *recAPI)
	}{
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
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.triggers...)
			api := &recAPI{}
			tc.run(r, api)
			if !strings.Contains(l.text(), "own_field is only allowed") || api.ownFieldCalls != 0 {
				t.Fatalf("log %q calls %d", l.text(), api.ownFieldCalls)
			}
		})
	}
}

func TestOwnFieldArgsAndReadOnly(t *testing.T) {
	r, l := loadTriggers(t, "function on_activate(ctx) end\nfunction choice_options(ctx) ctx.own_field(1) return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerPerTurn)
	r.ChoiceOptions(&recAPI{}, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if !strings.Contains(l.text(), "own_field") {
		t.Fatalf("log %q", l.text())
	}
}

// TestOwnFieldReadOnly: the call moves nothing and the result is a copy.
func TestOwnFieldReadOnly(t *testing.T) {
	src := `function on_activate(ctx) end
function choice_options(ctx)
  local f = ctx.own_field()
  f[1].def = 99
  table.remove(f, 1)
  return {}
end
function on_choice(ctx, id) end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	api := &recAPI{ownField: []engine.FieldUnit{{Slot: 1, ID: "x", Name: "X", DEF: 4}}}
	r.ChoiceOptions(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if l.text() != "" || api.ownField[0].DEF != 4 || len(api.slotSacrificed) != 0 || api.sacrificed != 0 || len(api.calls) != 0 {
		t.Fatalf("log %q api %+v", l.text(), api)
	}
}

// TestOwnFieldFaction: each entry carries the unit's faction id, "" for a card with none or a token.
func TestOwnFieldFaction(t *testing.T) {
	src := `function on_activate(ctx) end
function choice_options(ctx)
  local f = ctx.own_field()
  local seen = ""
  for i = 1, #f do seen = seen .. "[" .. f[i].faction .. "]" end
  if seen ~= "[goblin][][]" then error("factions " .. seen) end
  return {}
end
function on_choice(ctx, id) end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	api := &recAPI{ownField: []engine.FieldUnit{
		{Slot: 0, ID: "g", Name: "G", DEF: 1, Faction: "goblin"},
		{Slot: 1, ID: "n", Name: "N", DEF: 1},
		{Slot: 2, ID: "t_token", Name: "T", DEF: 1},
	}}
	r.ChoiceOptions(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// TestFieldReadsInOnActivate (EFX-062, owner decision 2026-12-01): own_field / opp_field answer in
// every on_activate (per_turn, from_graveyard and a spell zone); the hooks that refuse them still do.
func TestFieldReadsInOnActivate(t *testing.T) {
	src := "function on_activate(ctx)\n  if #ctx.own_field() ~= 1 or #ctx.opp_field() ~= 1 then error(\"field\") end\nend\n"
	for _, trigger := range []string{cards.TriggerPerTurn, cards.TriggerFromGraveyard} {
		r, l := loadTriggers(t, src, trigger)
		api := &recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "x", Name: "X", DEF: 1}}, oppField: []engine.FieldUnit{{Slot: 0, ID: "y", Name: "Y", DEF: 1}}}
		r.OnActivate(api, 0, probeAs(trigger), trigger)
		if l.text() != "" || api.ownFieldCalls != 1 {
			t.Errorf("%s: log %q calls %d", trigger, l.text(), api.ownFieldCalls)
		}
	}
	zone := newZoneAPI(0)
	if log := runZoneHook(t, "on_activate", "if #ctx.own_field() ~= 0 or #ctx.opp_field() ~= 0 then error(\"zone\") end", zone); log != "" {
		t.Errorf("spell zone on_activate: log %q", log)
	}
}
