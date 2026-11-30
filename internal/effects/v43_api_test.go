package effects

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// zoneAPI is a recAPI whose zone calls record and answer like a continuous spell's zone (EFX-062,
// Lua API v43). zone -1 answers as a call outside any zone hook (a monster's).
type zoneAPI struct {
	*recAPI
	zone       int
	counts     map[string]int // the zone's counters
	spells     map[string]int // SpellCounter's answers, by "<name>:<kind>"
	addSpellOK bool           // AddSpellCounter's answer
	calls      []string
}

func newZoneAPI(zone int) *zoneAPI {
	return &zoneAPI{recAPI: &recAPI{}, zone: zone, counts: map[string]int{}, spells: map[string]int{}}
}

func (a *zoneAPI) Zone() int { return a.zone }

func (a *zoneAPI) ZoneCounter(kind string) int {
	a.calls = append(a.calls, "counter:"+kind)
	return a.counts[kind]
}

func (a *zoneAPI) AddZoneCounter(kind string) error {
	a.calls = append(a.calls, "add:"+kind)
	a.counts[kind]++
	return nil
}

func (a *zoneAPI) UseZoneCounter(kind string) bool {
	a.calls = append(a.calls, "use:"+kind)
	if a.counts[kind] <= 0 {
		return false
	}
	a.counts[kind]--
	return true
}

func (a *zoneAPI) SetZoneCounter(kind string, n int) error {
	a.calls = append(a.calls, fmt.Sprintf("set:%s=%d", kind, n))
	a.counts[kind] = n
	return nil
}

func (a *zoneAPI) AddSpellCounter(name, kind string) bool {
	a.calls = append(a.calls, "add_spell:"+name+":"+kind)
	return a.addSpellOK
}

func (a *zoneAPI) SpellCounter(name, kind string) int {
	a.calls = append(a.calls, "spell:"+name+":"+kind)
	return a.spells[name+":"+kind]
}

// zoneHooks are the hooks of a continuous spell with every zone trigger, in the order zoneScript
// writes them, each with how the Runner calls it.
var zoneHooks = []struct {
	name, def string
	run       func(r *Runner, api engine.EffectAPI)
}{
	{"on_turn_start", "function on_turn_start(ctx) %s end", func(r *Runner, a engine.EffectAPI) { r.OnZoneTurnStart(a, 0, probe, 1) }},
	{"on_turn_end", "function on_turn_end(ctx) %s end", func(r *Runner, a engine.EffectAPI) { r.OnZoneTurnEnd(a, 0, probe, 1) }},
	{"on_activate", "function on_activate(ctx) %s end", func(r *Runner, a engine.EffectAPI) { r.OnZoneActivate(a, 0, probe, 1) }},
	{"can_activate", "function can_activate(ctx) %s return true end", func(r *Runner, a engine.EffectAPI) { r.CanActivateZone(a, 0, probe, 1) }},
	{"choice_options", "function choice_options(ctx) %s return {} end", func(r *Runner, a engine.EffectAPI) {
		r.ChoiceOptions(a, 0, probe, cards.TriggerPerTurn)
	}},
	{"on_choice", "function on_choice(ctx, id) %s end", func(r *Runner, a engine.EffectAPI) { r.OnChoice(a, 0, probe, cards.TriggerPerTurn, "x") }},
	{"cost", "function cost(ctx) %s return true end", func(r *Runner, a engine.EffectAPI) { r.Cost(a, 0, probe, cards.TriggerPerTurn) }},
}

// zoneTriggers are the triggers a zoneScript card lists.
var zoneTriggers = []string{cards.TriggerTurnStart, cards.TriggerTurnEnd, cards.TriggerPerTurn}

// zoneScript is a continuous spell script defining every zone hook; the hook named at runs body.
func zoneScript(at, body string) string {
	var b strings.Builder
	for _, h := range zoneHooks {
		in := ""
		if h.name == at {
			in = body
		}
		b.WriteString(fmt.Sprintf(h.def, in) + "\n")
	}
	return b.String()
}

// runZoneHook loads zoneScript(at, body) and runs that hook against api; it returns the log.
func runZoneHook(t *testing.T, at, body string, api engine.EffectAPI) string {
	t.Helper()
	r, l := loadTriggers(t, zoneScript(at, body), zoneTriggers...)
	for _, h := range zoneHooks {
		if h.name == at {
			h.run(r, api)
			return l.text()
		}
	}
	t.Fatalf("no hook %s", at)
	return ""
}

// TestZoneCounterCalls: counter / add_counter / use_counter / set_counter act on the zone in the
// hooks the spec allows and raise in the others; ctx.zone names the zone.
func TestZoneCounterCalls(t *testing.T) {
	cases := []struct {
		call    string
		want    string // the recorded zone call
		allowed []string
	}{
		{`assert(ctx.counter("bolt") == 2)`, "counter:bolt", []string{"on_turn_start", "on_turn_end", "on_activate", "can_activate", "choice_options", "on_choice", "cost"}},
		{`ctx.add_counter("bolt")`, "add:bolt", []string{"on_turn_start", "on_turn_end", "on_activate", "on_choice"}},
		{`assert(ctx.use_counter("bolt") == true)`, "use:bolt", []string{"on_activate", "on_choice", "cost"}},
		{`ctx.set_counter("bolt", 1)`, "set:bolt=1", []string{"on_activate", "on_choice"}},
		{`assert(ctx.zone == 1)`, "", []string{"on_turn_start", "on_turn_end", "on_activate", "can_activate", "choice_options", "on_choice", "cost"}},
	}
	for _, c := range cases {
		for _, h := range zoneHooks {
			t.Run(c.call+"/"+h.name, func(t *testing.T) {
				api := newZoneAPI(1)
				api.counts["bolt"] = 2
				log := runZoneHook(t, h.name, c.call, api)
				var want []string
				if c.want != "" {
					want = []string{c.want}
				}
				if contains(c.allowed, h.name) {
					if log != "" || !reflect.DeepEqual(api.calls, want) {
						t.Fatalf("allowed: log %q calls %v", log, api.calls)
					}
				} else if log == "" || len(api.calls) != 0 {
					t.Fatalf("must raise: log %q calls %v", log, api.calls)
				}
			})
		}
	}
	// use_counter answers false at 0; a unit kind or a bad count is a script error on a zone.
	api := newZoneAPI(1)
	if log := runZoneHook(t, "on_activate", `assert(ctx.use_counter("elixir") == false)`, api); log != "" {
		t.Fatalf("use_counter at 0: %q", log)
	}
	for _, bad := range []string{`ctx.counter("growth")`, `ctx.add_counter("good")`, `ctx.use_counter("evil")`, `ctx.set_counter("growth", 1)`,
		`ctx.set_counter("bolt", 6)`, `ctx.set_counter("elixir", 4)`, `ctx.set_counter("bolt", -1)`, `ctx.set_counter("bolt")`, `ctx.use_counter()`} {
		api := newZoneAPI(1)
		if log := runZoneHook(t, "on_activate", bad, api); log == "" || len(api.calls) != 0 {
			t.Fatalf("%s: log %q calls %v", bad, log, api.calls)
		}
	}
	if log := runZoneHook(t, "on_activate", `ctx.set_counter("elixir", 3) ctx.set_counter("bolt", 0)`, newZoneAPI(1)); log != "" {
		t.Fatalf("set_counter in range: %q", log)
	}
	// A monster keeps its unit counters: no zone kind, no zone calls, no ctx.zone.
	r, l := loadTriggers(t, `function on_kill(ctx) ctx.add_counter("bolt") end`, cards.TriggerKill)
	mon := newZoneAPI(-1)
	r.OnKill(mon, 0, probe)
	if l.text() == "" || len(mon.counters) != 0 || len(mon.calls) != 0 {
		t.Fatalf("monster add_counter(bolt): log %q counters %v calls %v", l.text(), mon.counters, mon.calls)
	}
	r, l = loadTriggers(t, `function on_kill(ctx) assert(ctx.zone == nil) ctx.add_counter("growth") assert(ctx.counter("growth") == 1) end`, cards.TriggerKill)
	mon = newZoneAPI(-1)
	r.OnKill(mon, 0, probe)
	if l.text() != "" || mon.counters["growth"] != 1 || len(mon.calls) != 0 {
		t.Fatalf("monster growth: log %q counters %v calls %v", l.text(), mon.counters, mon.calls)
	}
	for _, src := range []string{
		`function on_kill(ctx) ctx.counter("elixir") end`,
		`function on_kill(ctx) ctx.use_counter("bolt") end`,
		`function on_kill(ctx) ctx.set_counter("bolt", 1) end`,
	} {
		r, l := loadTriggers(t, src, cards.TriggerKill)
		mon := newZoneAPI(-1)
		r.OnKill(mon, 0, probe)
		if l.text() == "" || len(mon.calls) != 0 {
			t.Fatalf("%s: log %q calls %v", src, l.text(), mon.calls)
		}
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// TestSpellCounterByNameOnlyInMonsterPerTurn: add_spell_counter acts only in a monster's per_turn
// on_activate and returns its boolean; spell_counter reads in every hook, gates included.
func TestSpellCounterByNameOnlyInMonsterPerTurn(t *testing.T) {
	body := `assert(ctx.add_spell_counter("Divine Crossbow", "bolt") == true)`
	r, l := loadTriggers(t, activateScript(body), cards.TriggerPerTurn)
	api := newZoneAPI(-1)
	api.addSpellOK = true
	r.OnActivate(api, 0, probe, cards.TriggerPerTurn)
	if l.text() != "" || !reflect.DeepEqual(api.calls, []string{"add_spell:Divine Crossbow:bolt"}) {
		t.Fatalf("monster per_turn: log %q calls %v", l.text(), api.calls)
	}
	r, l = loadTriggers(t, activateScript(`assert(ctx.add_spell_counter("Divine Crossbow", "bolt") == false)`), cards.TriggerPerTurn)
	api = newZoneAPI(-1)
	r.OnActivate(api, 0, probe, cards.TriggerPerTurn)
	if l.text() != "" {
		t.Fatalf("false answer: %q", l.text())
	}
	refused := map[string]func() (string, *zoneAPI){
		"from_graveyard": func() (string, *zoneAPI) {
			r, l := loadTriggers(t, activateScript(body), cards.TriggerFromGraveyard)
			a := newZoneAPI(-1)
			r.OnActivate(a, 0, probe, cards.TriggerFromGraveyard)
			return l.text(), a
		},
		"per_turn on_choice": func() (string, *zoneAPI) {
			r, l := loadTriggers(t, strings.Replace(activateChoice, "%s", body, 1), cards.TriggerPerTurn)
			a := newZoneAPI(-1)
			r.OnChoice(a, 0, probe, cards.TriggerPerTurn, "x")
			return l.text(), a
		},
		"turn_start": func() (string, *zoneAPI) {
			r, l := loadTriggers(t, "function on_turn_start(ctx) "+body+" end", cards.TriggerTurnStart)
			a := newZoneAPI(-1)
			r.OnTurnStart(a, 0, probe)
			return l.text(), a
		},
		"zone on_activate": func() (string, *zoneAPI) {
			a := newZoneAPI(1)
			return runZoneHook(t, "on_activate", body, a), a
		},
		"bad kind": func() (string, *zoneAPI) {
			r, l := loadTriggers(t, activateScript(`ctx.add_spell_counter("Divine Crossbow", "growth")`), cards.TriggerPerTurn)
			a := newZoneAPI(-1)
			r.OnActivate(a, 0, probe, cards.TriggerPerTurn)
			return l.text(), a
		},
		"bad name": func() (string, *zoneAPI) {
			r, l := loadTriggers(t, activateScript(`ctx.add_spell_counter("", "bolt")`), cards.TriggerPerTurn)
			a := newZoneAPI(-1)
			r.OnActivate(a, 0, probe, cards.TriggerPerTurn)
			return l.text(), a
		},
	}
	for name, run := range refused {
		if log, a := run(); log == "" || len(a.calls) != 0 {
			t.Fatalf("%s: log %q calls %v", name, log, a.calls)
		}
	}
	// spell_counter: any hook, gates included, monster or zone.
	read := `assert(ctx.spell_counter("Divine Crossbow", "bolt") == 3)`
	readCases := map[string]func(api *zoneAPI) string{
		"can_activate": func(a *zoneAPI) string {
			r, l := loadTriggers(t, "function on_activate(ctx) end\nfunction can_activate(ctx) "+read+" return true end\n", cards.TriggerPerTurn)
			r.CanActivate(a, 0, probe)
			return l.text()
		},
		"on_attack": func(a *zoneAPI) string {
			r, l := loadTriggers(t, "function on_attack(ctx) "+read+" return {} end\n", cards.TriggerAttack)
			r.OnAttack(a, 0, probe)
			return l.text()
		},
		"on_field": func(a *zoneAPI) string {
			r, l := loadTriggers(t, "function on_field(ctx) "+read+" return 0 end\n", cards.TriggerOnField)
			r.OnField(a, 0, probe)
			return l.text()
		},
		"can_cast": func(a *zoneAPI) string {
			r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) "+read+" return true end\n", cards.TriggerCast)
			r.CanCast(a, 0, spellCard())
			return l.text()
		},
		"zone can_activate": func(a *zoneAPI) string { return runZoneHook(t, "can_activate", read, a) },
		"zone on_turn_end":  func(a *zoneAPI) string { return runZoneHook(t, "on_turn_end", read, a) },
	}
	for name, run := range readCases {
		a := newZoneAPI(-1)
		if strings.HasPrefix(name, "zone") {
			a.zone = 1
		}
		a.spells["Divine Crossbow:bolt"] = 3
		if log := run(a); log != "" || !reflect.DeepEqual(a.calls, []string{"spell:Divine Crossbow:bolt"}) {
			t.Fatalf("%s: log %q calls %v", name, log, a.calls)
		}
	}
	r, l = loadTriggers(t, activateScript(`ctx.spell_counter("Divine Crossbow", "good")`), cards.TriggerPerTurn)
	api = newZoneAPI(-1)
	r.OnActivate(api, 0, probe, cards.TriggerPerTurn)
	if l.text() == "" || len(api.calls) != 0 {
		t.Fatalf("spell_counter unit kind: log %q calls %v", l.text(), api.calls)
	}
}

// TestDamageFromZoneHookCap: damage takes up to 99 from a zone hook, 9 elsewhere; heal works in the
// zone hooks.
func TestDamageFromZoneHookCap(t *testing.T) {
	for _, h := range []string{"on_turn_start", "on_turn_end", "on_activate", "on_choice"} {
		api := newZoneAPI(1)
		if log := runZoneHook(t, h, `ctx.damage(12) ctx.damage(99) ctx.heal(3)`, api); log != "" || !reflect.DeepEqual(api.damaged, []int{12, 99}) || !reflect.DeepEqual(api.healed, []int{3}) {
			t.Fatalf("%s: log %q damaged %v healed %v", h, log, api.damaged, api.healed)
		}
		api = newZoneAPI(1)
		if log := runZoneHook(t, h, `ctx.damage(100)`, api); log == "" || len(api.damaged) != 0 {
			t.Fatalf("%s damage(100): log %q damaged %v", h, log, api.damaged)
		}
	}
	for _, h := range []string{"can_activate", "choice_options", "cost"} {
		api := newZoneAPI(1)
		if log := runZoneHook(t, h, `ctx.damage(1)`, api); log == "" || len(api.damaged) != 0 {
			t.Fatalf("%s: log %q damaged %v", h, log, api.damaged)
		}
	}
	r, l := loadTriggers(t, activateScript(`ctx.damage(12)`), cards.TriggerPerTurn)
	api := newZoneAPI(-1)
	r.OnActivate(api, 0, probe, cards.TriggerPerTurn)
	if l.text() == "" || len(api.damaged) != 0 {
		t.Fatalf("monster damage(12): log %q damaged %v", l.text(), api.damaged)
	}
}

// TestBoostInPerTurnChoiceSandbox: boost works in on_choice of a per_turn decision (a zone's or a
// monster's) as in a cast's; set_stance stays cast-only; another trigger's choice refuses boost.
func TestBoostInPerTurnChoiceSandbox(t *testing.T) {
	body := `ctx.boost(0, {atk = 2, lasts = "turn"})`
	api := newZoneAPI(1)
	api.turn = 4
	if log := runZoneHook(t, "on_choice", body, api); log != "" || !reflect.DeepEqual(api.boosts, [][4]int{{0, 2, 0, 4}}) {
		t.Fatalf("zone choice: log %q boosts %v", log, api.boosts)
	}
	r, l := loadTriggers(t, strings.Replace(activateChoice, "%s", body, 1), cards.TriggerPerTurn)
	api = newZoneAPI(-1)
	r.OnChoice(api, 0, probe, cards.TriggerPerTurn, "x")
	if l.text() != "" || len(api.boosts) != 1 {
		t.Fatalf("monster per_turn choice: log %q boosts %v", l.text(), api.boosts)
	}
	for name, h := range map[string]string{"zone on_activate": "on_activate", "zone turn_start": "on_turn_start"} {
		api := newZoneAPI(1)
		if log := runZoneHook(t, h, body, api); log == "" || len(api.boosts) != 0 {
			t.Fatalf("%s: log %q boosts %v", name, log, api.boosts)
		}
	}
	api = newZoneAPI(1)
	if log := runZoneHook(t, "on_choice", `ctx.set_stance(0, "defense")`, api); log == "" || len(api.stances) != 0 {
		t.Fatalf("set_stance in a per_turn choice: log %q stances %v", log, api.stances)
	}
	r, l = loadTriggers(t, "function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) "+body+" end\n", cards.TriggerDestroyed)
	api = newZoneAPI(-1)
	r.OnChoice(api, 0, probe, cards.TriggerDestroyed, "x")
	if l.text() == "" || len(api.boosts) != 0 {
		t.Fatalf("destroyed choice: log %q boosts %v", l.text(), api.boosts)
	}
}

// TestZoneHooksLoadRules: a continuous spell's script may define on_turn_start, on_turn_end,
// on_activate with can_activate, cost and the choice pair for its triggers; the Runner runs them as
// engine.ZoneEffects. A missing or unlisted hook is a load error as for any card.
func TestZoneHooksLoadRules(t *testing.T) {
	var _ engine.ZoneEffects = (*Runner)(nil)
	meta := func(triggers ...string) map[string]cards.CardMeta {
		return map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}}}
	}
	if _, err := Load(writeScript(t, "s.lua", zoneScript("", "")), meta(zoneTriggers...), nil); err != nil {
		t.Fatalf("full zone script: %v", err)
	}
	bad := map[string]struct {
		src      string
		triggers []string
	}{
		"turn_end without hook": {"function on_turn_start(ctx) end\n", []string{cards.TriggerTurnStart, cards.TriggerTurnEnd}},
		"unlisted on_turn_end":  {"function on_turn_start(ctx) end\nfunction on_turn_end(ctx) end\n", []string{cards.TriggerTurnStart}},
		"gate without per_turn": {"function on_turn_end(ctx) end\nfunction can_activate(ctx) return true end\n", []string{cards.TriggerTurnEnd}},
		"cost without per_turn": {"function on_turn_end(ctx) end\nfunction cost(ctx) return true end\n", []string{cards.TriggerTurnEnd}},
		"half choice pair":      {"function on_activate(ctx) end\nfunction on_choice(ctx, id) end\n", []string{cards.TriggerPerTurn}},
	}
	for name, c := range bad {
		if _, err := Load(writeScript(t, "s.lua", c.src), meta(c.triggers...), nil); err == nil {
			t.Fatalf("%s: loaded", name)
		}
	}
	// Each zone hook runs its own Lua function.
	src := `function on_turn_start(ctx) ctx.add_counter("bolt") end
function on_turn_end(ctx) ctx.add_counter("elixir") end
function on_activate(ctx) ctx.set_counter("bolt", 4) end
function can_activate(ctx) return ctx.counter("bolt") >= 1 end
`
	r, l := loadTriggers(t, src, zoneTriggers...)
	api := newZoneAPI(2)
	r.OnZoneTurnStart(api, 0, probe, 2)
	r.OnZoneTurnEnd(api, 0, probe, 2)
	r.OnZoneActivate(api, 0, probe, 2)
	open := r.CanActivateZone(api, 0, probe, 2)
	if l.text() != "" || !open || !reflect.DeepEqual(api.calls, []string{"add:bolt", "add:elixir", "set:bolt=4", "counter:bolt"}) {
		t.Fatalf("log %q open %v calls %v", l.text(), open, api.calls)
	}
	// A spell without can_activate is always activatable.
	r, _ = loadTriggers(t, "function on_activate(ctx) end\n", cards.TriggerPerTurn)
	if !r.CanActivateZone(newZoneAPI(0), 0, probe, 0) {
		t.Fatal("no gate counts closed")
	}
}
