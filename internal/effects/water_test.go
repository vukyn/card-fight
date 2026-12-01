package effects

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// RUL-020 (Lua API v48): ctx.water_level() reads the Mực nước everywhere; raise_water / lower_water
// act where draw is allowed and raise a script error in the read-only hooks.

func (a *recAPI) Water() int { return a.waterLevel }

func (a *recAPI) RaiseWater(n int) (int, error) {
	a.waterCalls = append(a.waterCalls, fmt.Sprintf("raise:%d", n))
	a.waterLevel = min(a.waterLevel+n, engine.MaxWater)
	return a.waterLevel, nil
}

func (a *recAPI) LowerWater(n int) (int, error) {
	a.waterCalls = append(a.waterCalls, fmt.Sprintf("lower:%d", n))
	a.waterLevel = max(a.waterLevel-n, 0)
	return a.waterLevel, nil
}

// waterHook is one hook of the sandbox: how to build a script that runs a body in it, how the Runner
// calls it, and whether a draw (so a Mực nước move) is allowed there.
type waterHook struct {
	src     func(body string) string
	trigger string
	run     func(r *Runner, a *recAPI)
	moves   bool
}

func waterHooks() map[string]waterHook {
	fn := func(name, ret string) func(string) string {
		return func(body string) string { return "function " + name + "(ctx) " + body + " " + ret + " end\n" }
	}
	choice := func(body string) string {
		return "function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + body + " end\n"
	}
	return map[string]waterHook{
		"destroyed":  {fn("on_destroyed", ""), cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probeAs(cards.TriggerDestroyed)) }, true},
		"graveyard":  {fn("on_graveyard", ""), cards.TriggerGraveyard, func(r *Runner, a *recAPI) { r.OnGraveyard(a, 0, probeAs(cards.TriggerGraveyard)) }, true},
		"kill":       {fn("on_kill", ""), cards.TriggerKill, func(r *Runner, a *recAPI) { r.OnKill(a, 0, probeAs(cards.TriggerKill)) }, true},
		"summoned":   {fn("on_summoned", ""), cards.TriggerSummoned, func(r *Runner, a *recAPI) { r.OnSummoned(a, 0, probeAs(cards.TriggerSummoned)) }, true},
		"turn_end":   {fn("on_turn_end", ""), cards.TriggerTurnEnd, func(r *Runner, a *recAPI) { r.OnTurnEnd(a, 0, probeAs(cards.TriggerTurnEnd)) }, true},
		"turn_start": {fn("on_turn_start", ""), cards.TriggerTurnStart, func(r *Runner, a *recAPI) { r.OnTurnStart(a, 0, probeAs(cards.TriggerTurnStart)) }, true},
		"per_turn": {fn("on_activate", ""), cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.OnActivate(a, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}, true},
		"on_cast": {fn("on_cast", ""), cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }, true},
		"on_choice": {choice, cards.TriggerDestroyed, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, probeAs(cards.TriggerDestroyed), cards.TriggerDestroyed, "x")
		}, true},
		"on_field":  {fn("on_field", "return 0"), cards.TriggerOnField, func(r *Runner, a *recAPI) { r.OnField(a, 0, probeAs(cards.TriggerOnField)) }, false},
		"on_attack": {fn("on_attack", "return {}"), cards.TriggerAttack, func(r *Runner, a *recAPI) { r.OnAttack(a, 0, probeAs(cards.TriggerAttack)) }, false},
		"on_heal":   {fn("on_heal", ""), cards.TriggerHeal, func(r *Runner, a *recAPI) { r.OnHeal(a, 0, probeAs(cards.TriggerHeal), 1) }, false},
		"can_cast": {func(body string) string {
			return "function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n"
		}, cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }, false},
		"can_activate": {func(body string) string {
			return "function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n"
		}, cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.CanActivate(a, 0, probeAs(cards.TriggerPerTurn)) }, false},
		"choice_options": {func(body string) string {
			return "function on_destroyed(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n"
		}, cards.TriggerDestroyed, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, probeAs(cards.TriggerDestroyed), cards.TriggerDestroyed)
		}, false},
		"cost": {func(body string) string {
			return "function on_activate(ctx) end\nfunction cost(ctx) " + body + " return true end\n"
		}, cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.Cost(a, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn) }, false},
	}
}

func TestWaterLevelReadsEveryHook(t *testing.T) {
	for name, h := range waterHooks() {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, h.src("local w = ctx.water_level() if w ~= 3 then error('level ' .. tostring(w)) end"), h.trigger)
			h.run(r, &recAPI{waterLevel: 3})
			if l.text() != "" {
				t.Fatalf("water_level raised: %s", l.text())
			}
		})
	}
}

// raise_water / lower_water act exactly where draw does, on_choice included.
func TestWaterMovesFollowDrawAllowList(t *testing.T) {
	for name, h := range waterHooks() {
		for _, call := range []string{"ctx.raise_water(2)", "ctx.lower_water(1)"} {
			t.Run(name+"/"+call, func(t *testing.T) {
				r, l := loadTriggers(t, h.src(call), h.trigger)
				api := &recAPI{waterLevel: 2}
				h.run(r, api)
				if h.moves && (l.text() != "" || len(api.waterCalls) != 1) {
					t.Fatalf("calls %v log %q", api.waterCalls, l.text())
				}
				if !h.moves && (len(api.waterCalls) != 0 || !strings.Contains(l.text(), "not allowed")) {
					t.Fatalf("want a script error; calls %v log %q", api.waterCalls, l.text())
				}
			})
		}
	}
}

func TestWaterMoveArgumentsValidated(t *testing.T) {
	for _, body := range []string{
		"ctx.raise_water()", "ctx.raise_water(0)", "ctx.raise_water(6)", "ctx.raise_water(1.5)", `ctx.raise_water("1")`,
		"ctx.raise_water(1, 2)", "ctx.lower_water(0)", "ctx.lower_water(-1)", "ctx.lower_water(6)", "ctx.lower_water()",
		"ctx.water_level(1)",
	} {
		r, l := loadTriggers(t, "function on_turn_start(ctx) "+body+" end\n", cards.TriggerTurnStart)
		api := &recAPI{}
		r.OnTurnStart(api, 0, probeAs(cards.TriggerTurnStart))
		if len(api.waterCalls) != 0 || l.text() == "" {
			t.Errorf("%s: calls %v log %q", body, api.waterCalls, l.text())
		}
	}
}

func TestWaterMoveReturnsNewLevelAndClamps(t *testing.T) {
	r, l := loadTriggers(t, `function on_turn_start(ctx)
  local up = ctx.raise_water(5)
  local over = ctx.raise_water(2)
  local down = ctx.lower_water(3)
  if up ~= 5 or over ~= 5 or down ~= 2 then error(up .. "/" .. over .. "/" .. down) end
end
`, cards.TriggerTurnStart)
	api := &recAPI{}
	r.OnTurnStart(api, 0, probeAs(cards.TriggerTurnStart))
	if l.text() != "" || api.waterLevel != 2 {
		t.Fatalf("level %d log %q", api.waterLevel, l.text())
	}
}

func TestFieldSelfDEFShapes(t *testing.T) {
	cases := []struct {
		body string
		want engine.FieldBonus
		ok   bool
	}{
		{"return { self_def = 4 }", engine.FieldBonus{SelfDEF: 4}, true},
		{"return { self_def = 0 }", engine.FieldBonus{}, true},
		{"return { self = 1, others = 2, self_def = 3 }", engine.FieldBonus{Self: 1, Others: 2, SelfDEF: 3}, true},
		{"return { self = 1, others = 2 }", engine.FieldBonus{Self: 1, Others: 2}, true},
		{"return 2", engine.FieldBonus{Self: 2}, true},
		{`return { self_def = 2, grants = { { to = { token = true }, atk = 1 } } }`, engine.FieldBonus{SelfDEF: 2, Grants: []engine.AuraGrant{{To: engine.AuraTarget{Token: true}, ATK: 1}}}, true},
		{"return { self = 1, self_def = 3 }", engine.FieldBonus{}, false},
		{"return { others = 1, self_def = 3 }", engine.FieldBonus{}, false},
		{"return { self_def = 100 }", engine.FieldBonus{}, false},
		{"return { self_def = -1 }", engine.FieldBonus{}, false},
		{"return { self_def = 1.5 }", engine.FieldBonus{}, false},
		{`return { self_def = "2" }`, engine.FieldBonus{}, false},
		{"return { self_def = 1, extra = 2 }", engine.FieldBonus{}, false},
	}
	for _, c := range cases {
		r, l := loadTriggers(t, "function on_field(ctx) "+c.body+" end\n", cards.TriggerOnField)
		got := r.OnField(&recAPI{}, 0, probeAs(cards.TriggerOnField))
		if c.ok && (l.text() != "" || got.Self != c.want.Self || got.Others != c.want.Others || got.SelfDEF != c.want.SelfDEF || len(got.Grants) != len(c.want.Grants)) {
			t.Errorf("%s: got %+v log %q, want %+v", c.body, got, l.text(), c.want)
		}
		if !c.ok && (l.text() == "" || got.SelfDEF != 0 || got.Self != 0) {
			t.Errorf("%s: want an error, got %+v log %q", c.body, got, l.text())
		}
	}
}
