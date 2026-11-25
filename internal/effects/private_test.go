package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// runHook runs body inside hook of a probe script (destroyed trigger) against api and
// returns the runner's log.
func runHook(t *testing.T, hook, body string, api *recAPI) string {
	t.Helper()
	src := "function on_destroyed(ctx) " + map[bool]string{true: body, false: "ctx.offer()"}[hook == "on_destroyed"] + " end\n" +
		"function choice_options(ctx) " + map[bool]string{true: body, false: ""}[hook == "choice_options"] + " return " + goOption + " end\n" +
		"function on_choice(ctx, id) " + map[bool]string{true: body, false: ""}[hook == "on_choice"] + " end\n"
	r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
	switch hook {
	case "on_destroyed":
		r.OnDestroyed(api, 0, probe)
	case "choice_options":
		r.ChoiceOptions(api, 0, probe, "destroyed")
	case "on_choice":
		r.OnChoice(api, 0, probe, "destroyed", "go")
	}
	return l.text()
}

func TestOfferTableValidated(t *testing.T) {
	bad := []string{
		`ctx.offer{ step = "Bad Step" }`,
		`ctx.offer{ step = string.rep("a", 33) }`,
		`ctx.offer{ private = "yes" }`,
		`ctx.offer{ step = 1 }`,
		`ctx.offer{ other = true }`,
		`ctx.offer(1)`,
		`ctx.offer({}, 2)`,
	}
	for _, body := range bad {
		t.Run(body, func(t *testing.T) {
			api := &recAPI{}
			// on_destroyed's own plain ctx.offer() is replaced by body, so only body can offer.
			if log := runHook(t, "on_destroyed", body, api); !strings.Contains(log, "offer") || api.offers != 0 {
				t.Fatalf("log %q offers %d, want a script error and no offer", log, api.offers)
			}
		})
	}
	api := &recAPI{}
	if log := runHook(t, "on_destroyed", `ctx.offer{ step = "slot:goblin_scout", private = true }`, api); log != "" {
		t.Fatalf("log %q", log)
	}
	if len(api.offered) != 1 || api.offered[0] != (offerRec{"slot:goblin_scout", true}) {
		t.Fatalf("offered %+v", api.offered)
	}
	api = &recAPI{}
	runHook(t, "on_destroyed", `ctx.offer{}`, api)
	if len(api.offered) != 1 || api.offered[0] != (offerRec{}) {
		t.Fatalf("offered %+v", api.offered)
	}
}

func TestOfferAllowedInOnChoice(t *testing.T) {
	api := &recAPI{}
	if log := runHook(t, "on_choice", `ctx.offer{ step = "x" }`, api); log != "" {
		t.Fatalf("log %q", log)
	}
	if len(api.offered) != 1 || api.offered[0].step != "x" {
		t.Fatalf("offered %+v", api.offered)
	}
}

func TestStepVisibleInChoiceHooks(t *testing.T) {
	src := "function on_destroyed(ctx) ctx.offer() end\n" +
		"function choice_options(ctx) return { { id = \"s\", label = ctx.step } } end\n" +
		"function on_choice(ctx, id) end\n"
	r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
	opts := r.ChoiceOptions(&recAPI{step: "slot:goblin_scout"}, 0, probe, "destroyed")
	if len(opts) != 1 || opts[0].Label != "slot:goblin_scout" || l.text() != "" {
		t.Fatalf("opts %+v log %q", opts, l.text())
	}
}

func TestHandIDsArgsValidated(t *testing.T) {
	nine := `{ "a", "b", "c", "d", "e", "f", "g", "h", "i" }`
	bad := []string{
		`ctx.hand_ids{ name = "A", contains = "B" }`,
		`ctx.hand_ids{}`,
		`ctx.hand_ids{ name = "" }`,
		`ctx.hand_ids{ name = string.rep("a", 41) }`,
		`ctx.hand_ids{ name = "A", except = ` + nine + ` }`,
		`ctx.hand_ids{ name = "A", except = { 1 } }`,
		`ctx.hand_ids{ name = "A", except = { "" } }`,
		`ctx.hand_ids{ name = "A", except = { string.rep("a", 41) } }`,
		`ctx.hand_ids{ name = "A", except = "x" }`,
		`ctx.hand_ids("A")`,
	}
	for _, body := range bad {
		t.Run(body, func(t *testing.T) {
			if log := runHook(t, "choice_options", body, &recAPI{private: true}); !strings.Contains(log, "hand_ids") {
				t.Fatalf("log %q, want a hand_ids script error", log)
			}
		})
	}
	api := &recAPI{private: true, hand: []string{"c1", "c2"}}
	body := `local ids = ctx.hand_ids{ contains = "Goblin", except = { "x" } } assert(#ids == 2 and ids[1] == "c1")`
	for _, hook := range []string{"choice_options", "on_choice"} {
		if log := runHook(t, hook, body, api); log != "" {
			t.Fatalf("%s: log %q", hook, log)
		}
	}
}

func TestHandIDsRaiseOutsidePrivateChoice(t *testing.T) {
	body := `ctx.hand_ids{ name = "Goblin" }`
	for _, hook := range []string{"on_destroyed", "choice_options", "on_choice"} {
		t.Run(hook+"/not private", func(t *testing.T) {
			if log := runHook(t, hook, body, &recAPI{}); !strings.Contains(log, "hand_ids") {
				t.Fatalf("log %q, want a hand_ids script error", log)
			}
		})
	}
	// Private fake, but a hook that is not a choice hook.
	if log := runHook(t, "on_destroyed", body, &recAPI{private: true}); !strings.Contains(log, "hand_ids") {
		t.Fatalf("on_destroyed private: log %q", log)
	}
	for _, trig := range []string{"per_turn", "on_field"} {
		t.Run(trig, func(t *testing.T) {
			src := "function " + map[string]string{"per_turn": "on_activate", "on_field": "on_field"}[trig] + "(ctx) " + body + " end\n"
			trigger := cards.TriggerPerTurn
			if trig == "on_field" {
				trigger = cards.TriggerOnField
			}
			r, err := Load(writeScript(t, "s.lua", src), triggerMeta("s.lua", trigger), nil)
			if err != nil {
				t.Fatal(err)
			}
			l := &logs{}
			r.logf = l.logf
			if trig == "per_turn" {
				r.OnActivate(&recAPI{private: true}, 0, probe, "per_turn")
			} else {
				r.OnField(&recAPI{private: true}, 0, probe)
			}
			if !strings.Contains(l.text(), "hand_ids") {
				t.Fatalf("log %q, want a hand_ids script error", l.text())
			}
		})
	}
}
