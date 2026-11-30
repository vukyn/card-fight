package effects

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

func TestAddDEFAllowedTriggers(t *testing.T) {
	for _, tc := range []struct {
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		{cards.TriggerKill, func(r *Runner, api *recAPI) { r.OnKill(api, 0, probeAs(cards.TriggerKill)) }},
		{cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}},
		{cards.TriggerTurnStart, func(r *Runner, api *recAPI) { r.OnTurnStart(api, 0, probeAs(cards.TriggerTurnStart)) }},
	} {
		hook := map[string]string{cards.TriggerKill: "on_kill", cards.TriggerPerTurn: "on_activate", cards.TriggerTurnStart: "on_turn_start"}[tc.trigger]
		r, l := loadTriggers(t, "function "+hook+"(ctx) ctx.add_def(2) end\n", tc.trigger)
		api := &recAPI{}
		tc.run(r, api)
		if !slices.Equal(api.def, []int{2}) || l.text() != "" {
			t.Errorf("%s: def %v log %q", tc.trigger, api.def, l.text())
		}
	}

	rc, lc := loadTriggers(t, "function on_cast(ctx) ctx.add_def(1) end\n", cards.TriggerCast)
	api := &recAPI{}
	rc.OnCast(api, 0, spellCard())
	if len(api.def) != 0 || !strings.Contains(lc.text(), "add_def is only allowed") {
		t.Errorf("cast: def %v log %q", api.def, lc.text())
	}
	rd, ld := loadTriggers(t, "function on_destroyed(ctx) ctx.add_def(1) end\n", cards.TriggerDestroyed)
	apid := &recAPI{}
	rd.OnDestroyed(apid, 0, probeAs(cards.TriggerDestroyed))
	if len(apid.def) != 0 || !strings.Contains(ld.text(), "add_def is only allowed") {
		t.Errorf("destroyed: def %v log %q", apid.def, ld.text())
	}

	// A from_graveyard activation shares on_activate but is not per_turn.
	rg, lg := loadTriggers(t, "function on_activate(ctx) ctx.add_def(1) end\n", cards.TriggerFromGraveyard)
	apig := &recAPI{}
	rg.OnActivate(apig, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
	if len(apig.def) != 0 || !strings.Contains(lg.text(), "add_def is only allowed") {
		t.Errorf("from_graveyard: def %v log %q", apig.def, lg.text())
	}
}

func TestAddDEFArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.add_def()`, `ctx.add_def(0)`, `ctx.add_def(10)`, `ctx.add_def(1.5)`, `ctx.add_def("1")`, `ctx.add_def(1, 2)`} {
		r, l := loadTriggers(t, "function on_kill(ctx) "+call+" end\n", cards.TriggerKill)
		api := &recAPI{}
		r.OnKill(api, 0, probeAs(cards.TriggerKill))
		if len(api.def) != 0 || !strings.Contains(l.text(), "add_def") {
			t.Errorf("%s: def %v log %q", call, api.def, l.text())
		}
	}
	r, l := loadTriggers(t, "function on_kill(ctx) ctx.add_def(1) end\n", cards.TriggerKill)
	r.OnKill(&recAPI{defErr: errors.New("engine says no")}, 0, probeAs(cards.TriggerKill))
	if !strings.Contains(l.text(), "engine says no") {
		t.Errorf("engine error not raised: log %q", l.text())
	}
}

func TestAddATKInTurnStart(t *testing.T) {
	r, l := loadTriggers(t, "function on_turn_start(ctx) ctx.add_atk(3) end\n", cards.TriggerTurnStart)
	api := &recAPI{}
	r.OnTurnStart(api, 0, probeAs(cards.TriggerTurnStart))
	if !slices.Equal(api.atk, []int{3}) || l.text() != "" {
		t.Fatalf("atk %v log %q", api.atk, l.text())
	}
}

func TestBonusReadsStoredGains(t *testing.T) {
	src := "function on_turn_start(ctx) local b = ctx.bonus() ctx.add_atk(b.atk) ctx.add_def(b.def) end\n"
	r, l := loadTriggers(t, src, cards.TriggerTurnStart)
	api := &recAPI{bonusATK: 2, bonusDEF: 4}
	r.OnTurnStart(api, 0, probeAs(cards.TriggerTurnStart))
	if !slices.Equal(api.atk, []int{2}) || !slices.Equal(api.def, []int{4}) || l.text() != "" {
		t.Fatalf("atk %v def %v log %q", api.atk, api.def, l.text())
	}

	r, l = loadTriggers(t, "function on_turn_start(ctx) ctx.bonus(1) end\n", cards.TriggerTurnStart)
	r.OnTurnStart(&recAPI{}, 0, probeAs(cards.TriggerTurnStart))
	if !strings.Contains(l.text(), "bonus") {
		t.Errorf("extra arg: log %q", l.text())
	}
	r, l = loadTriggers(t, "function on_turn_start(ctx) ctx.bonus() end\n", cards.TriggerTurnStart)
	r.OnTurnStart(&recAPI{bonusErr: errors.New("no source unit")}, 0, probeAs(cards.TriggerTurnStart))
	if !strings.Contains(l.text(), "no source unit") {
		t.Errorf("no source: log %q", l.text())
	}
}

// v37ChoiceScript casts with a public decision whose answer runs body.
func v37ChoiceScript(body string) string {
	return "function on_cast(ctx) ctx.offer{} end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) " + body + " end\n"
}

func TestBoostOnlyInCastChoice(t *testing.T) {
	r, l := loadTriggers(t, v37ChoiceScript(`ctx.boost(1, {atk = 3, lasts = "turn"}) ctx.boost(2, {def = 2, atk = 1, lasts = "opp_turn"})`), cards.TriggerCast)
	api := &recAPI{turn: 5}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	want := [][4]int{{1, 3, 0, 5}, {2, 1, 2, 6}}
	if !slices.Equal(api.boosts, want) || l.text() != "" {
		t.Fatalf("boosts %v log %q", api.boosts, l.text())
	}

	rc, lc := loadTriggers(t, `function on_cast(ctx) ctx.boost(1, {atk = 1, lasts = "turn"}) end`, cards.TriggerCast)
	apic := &recAPI{}
	rc.OnCast(apic, 0, spellCard())
	if len(apic.boosts) != 0 || !strings.Contains(lc.text(), "boost is only allowed") {
		t.Errorf("on_cast: %v log %q", apic.boosts, lc.text())
	}
	// Since v45 (EFX-062) a per_turn choice may boost too (TestBoostInPerTurnChoiceSandbox); any
	// other trigger's choice still refuses.
	src := "function on_destroyed(ctx) ctx.offer{} end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.boost(1, {atk = 1, lasts = \"turn\"}) end\n"
	rp, lp := loadTriggers(t, src, cards.TriggerDestroyed)
	apip := &recAPI{}
	rp.OnChoice(apip, 0, probe, cards.TriggerDestroyed, "x")
	if len(apip.boosts) != 0 || !strings.Contains(lp.text(), "boost is only allowed") {
		t.Errorf("destroyed choice: %v log %q", apip.boosts, lp.text())
	}
}

func TestBoostArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"old until key": `ctx.boost(1, {atk = 1, ["until"] = "turn"})`,
		"unknown key":   `ctx.boost(1, {atk = 1, lasts = "turn", hp = 2})`,
		"zero zero":     `ctx.boost(1, {atk = 0, def = 0, lasts = "turn"})`,
		"nothing":       `ctx.boost(1, {lasts = "turn"})`,
		"ten":           `ctx.boost(1, {atk = 10, lasts = "turn"})`,
		"negative":      `ctx.boost(1, {atk = -1, lasts = "turn"})`,
		"fraction":      `ctx.boost(1, {def = 1.5, lasts = "turn"})`,
		"string amount": `ctx.boost(1, {atk = "2", lasts = "turn"})`,
		"bad lasts":     `ctx.boost(1, {atk = 1, lasts = "forever"})`,
		"lasts number":  `ctx.boost(1, {atk = 1, lasts = 2})`,
		"missing lasts": `ctx.boost(1, {atk = 1})`,
		"no table":      `ctx.boost(1, 3)`,
		"one arg":       `ctx.boost(1)`,
		"bad slot":      `ctx.boost(-1, {atk = 1, lasts = "turn"})`,
		"string slot":   `ctx.boost("1", {atk = 1, lasts = "turn"})`,
	} {
		r, l := loadTriggers(t, v37ChoiceScript(call), cards.TriggerCast)
		api := &recAPI{}
		r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
		if len(api.boosts) != 0 || !strings.Contains(l.text(), "boost") {
			t.Errorf("%s: boosts %v log %q", name, api.boosts, l.text())
		}
	}
	// 9 is the top of the range.
	r, l := loadTriggers(t, v37ChoiceScript(`ctx.boost(1, {atk = 9, def = 9, lasts = "turn"})`), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if len(api.boosts) != 1 || l.text() != "" {
		t.Errorf("nine: %v log %q", api.boosts, l.text())
	}
	r, l = loadTriggers(t, v37ChoiceScript(`ctx.boost(1, {atk = 1, lasts = "turn"})`), cards.TriggerCast)
	r.OnChoice(&recAPI{boostErr: errors.New("no own unit in slot 1")}, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "no own unit in slot 1") {
		t.Errorf("engine error not raised: log %q", l.text())
	}
}

func TestSetStanceOnlyInCastChoice(t *testing.T) {
	r, l := loadTriggers(t, v37ChoiceScript(`ctx.set_stance(2, "defense")`), cards.TriggerCast)
	api := &recAPI{}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if !slices.Equal(api.stances, []int{2}) || l.text() != "" {
		t.Fatalf("stances %v log %q", api.stances, l.text())
	}
	rc, lc := loadTriggers(t, `function on_cast(ctx) ctx.set_stance(1, "defense") end`, cards.TriggerCast)
	apic := &recAPI{}
	rc.OnCast(apic, 0, spellCard())
	if len(apic.stances) != 0 || !strings.Contains(lc.text(), "set_stance is only allowed") {
		t.Errorf("on_cast: %v log %q", apic.stances, lc.text())
	}
	src := "function on_activate(ctx) ctx.offer{} end\nfunction choice_options(ctx) return {{id = \"x\", label = \"X\", label_en = \"X\"}} end\nfunction on_choice(ctx, id) ctx.set_stance(1, \"defense\") end\n"
	rp, lp := loadTriggers(t, src, cards.TriggerPerTurn)
	apip := &recAPI{}
	rp.OnChoice(apip, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
	if len(apip.stances) != 0 || !strings.Contains(lp.text(), "set_stance is only allowed") {
		t.Errorf("per_turn choice: %v log %q", apip.stances, lp.text())
	}
}

func TestSetStanceArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.set_stance(1, "attack")`, `ctx.set_stance(1, 1)`, `ctx.set_stance(1)`, `ctx.set_stance("a", "defense")`, `ctx.set_stance(-1, "defense")`, `ctx.set_stance(1.5, "defense")`, `ctx.set_stance(1, "defense", 2)`} {
		r, l := loadTriggers(t, v37ChoiceScript(call), cards.TriggerCast)
		api := &recAPI{}
		r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
		if len(api.stances) != 0 || !strings.Contains(l.text(), "set_stance") {
			t.Errorf("%s: stances %v log %q", call, api.stances, l.text())
		}
	}
	r, l := loadTriggers(t, v37ChoiceScript(`ctx.set_stance(1, "defense")`), cards.TriggerCast)
	r.OnChoice(&recAPI{stanceErr: errors.New("already in defense")}, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "already in defense") {
		t.Errorf("engine error not raised: log %q", l.text())
	}
}

func TestFieldEntriesCarryEquipped(t *testing.T) {
	src := `function on_activate(ctx) end
function can_activate(ctx)
  local o, p = ctx.own_field(), ctx.opp_field()
  return o[1].equipped == true and o[2].equipped == false and p[1].equipped == true
end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	api := &recAPI{
		ownField: []engine.FieldUnit{{Slot: 0, ID: "a", Equipped: true}, {Slot: 1, ID: "b"}},
		oppField: []engine.FieldUnit{{Slot: 0, ID: "c", Equipped: true}},
	}
	if !r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn)) {
		t.Fatalf("gate false, log %q", l.text())
	}
}

func TestOnTriggerTargetDEF(t *testing.T) {
	for body, want := range map[string]engine.TrapResult{
		`return {target_def = 3}`:                    {TargetDEF: 3},
		`return {target_def = 1}`:                    {TargetDEF: 1},
		`return {target_def = 9}`:                    {TargetDEF: 9},
		`return {target_def = 3, attacker_atk = -2}`: {TargetDEF: 3, AttackerATK: -2},
		`return {target_def = 2, redirect = {}}`:     {TargetDEF: 2},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
		if got.TargetDEF != want.TargetDEF || got.AttackerATK != want.AttackerATK || l.text() != "" {
			t.Errorf("%s: %+v log %q", body, got, l.text())
		}
	}
	for name, body := range map[string]string{
		"zero":           `return {target_def = 0}`,
		"ten":            `return {target_def = 10}`,
		"negative":       `return {target_def = -1}`,
		"fraction":       `return {target_def = 1.5}`,
		"string":         `return {target_def = "3"}`,
		"with cancel":    `return {target_def = 3, cancel = true}`,
		"with redirect":  `return {target_def = 3, redirect = {0}}`,
		"cancel stance":  `return {target_def = 3, cancel = true, attacker_stance = "defense"}`,
		"redirect + atk": `return {target_def = 3, redirect = {1}, attacker_atk = -1}`,
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+body+" end")
		got := r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent)
		if got.TargetDEF != 0 || got.AttackerATK != 0 || got.Redirect != nil || got.Cancel || l.text() == "" {
			t.Errorf("%s: %+v log %q", name, got, l.text())
		}
	}
}
