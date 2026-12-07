package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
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
	if len(api.offered) != 1 || api.offered[0] != (offerRec{step: "slot:goblin_scout", private: true}) {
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
		"function choice_options(ctx) return { { id = \"s\", label = ctx.step, label_en = ctx.step } } end\n" +
		"function on_choice(ctx, id) end\n"
	r, l := load(t, writeScript(t, "s.lua", src), "s.lua")
	opts := r.ChoiceOptions(&recAPI{step: "slot:goblin_scout"}, 0, probe, "destroyed")
	if len(opts) != 1 || opts[0].Label != "slot:goblin_scout" || l.text() != "" {
		t.Fatalf("opts %+v log %q", opts, l.text())
	}
}

func TestHandCardsArgsValidated(t *testing.T) {
	nine := `{ "a", "b", "c", "d", "e", "f", "g", "h", "i" }`
	bad := []string{
		`ctx.hand_cards{ name = "A", contains = "B" }`,
		`ctx.hand_cards{ name = "" }`,
		`ctx.hand_cards{ name = string.rep("a", 41) }`,
		`ctx.hand_cards{ name = "A", except = ` + nine + ` }`,
		`ctx.hand_cards{ name = "A", except = { 1 } }`,
		`ctx.hand_cards{ name = "A", except = { "" } }`,
		`ctx.hand_cards{ name = "A", except = { string.rep("a", 41) } }`,
		`ctx.hand_cards{ name = "A", except = "x" }`,
		`ctx.hand_cards("A")`,
		`ctx.hand_cards{ faction = "nope" }`,
		`ctx.hand_cards{ faction = "goblin", name = "A" }`,
		`ctx.hand_cards{ faction = "goblin", contains = "A" }`,
		`ctx.hand_cards{ nmae = "X" }`,
		`ctx.hand_cards{ name = "A", extra = 1 }`,
		`ctx.hand_cards{ 1 }`,
	}
	for _, body := range bad {
		t.Run(body, func(t *testing.T) {
			if log := runHook(t, "choice_options", body, &recAPI{private: true}); !strings.Contains(log, "hand_cards") {
				t.Fatalf("log %q, want a hand_cards script error", log)
			}
		})
	}
	if log := runHook(t, "choice_options", `ctx.hand_cards{ faction = "nope" }`, &recAPI{private: true}); !strings.Contains(log, `unknown faction "nope"`) {
		t.Fatalf("log %q, want the unknown faction named", log)
	}
	if log := runHook(t, "choice_options", `ctx.hand_cards{ faction = "goblin" }`, &recAPI{private: true}); log != "" {
		t.Fatalf("faction alone: log %q", log)
	}
	api := &recAPI{private: true, hand: []engine.Card{{ID: "c1", Name: "Goblin One"}, {ID: "c2", Name: "Goblin Two"}}}
	body := `local cs = ctx.hand_cards{ contains = "Goblin", except = { "x" } }
		assert(#cs == 2 and cs[1].id == "c1" and cs[1].name == "Goblin One" and cs[2].id == "c2" and cs[2].name == "Goblin Two")`
	for _, hook := range []string{"choice_options", "on_choice"} {
		if log := runHook(t, hook, body, api); log != "" {
			t.Fatalf("%s: log %q", hook, log)
		}
	}
}

func TestHandCardsRaiseOutsidePrivateChoice(t *testing.T) {
	body := `ctx.hand_cards{ name = "Goblin" }`
	for _, hook := range []string{"on_destroyed", "choice_options", "on_choice"} {
		t.Run(hook+"/not private", func(t *testing.T) {
			if log := runHook(t, hook, body, &recAPI{}); !strings.Contains(log, "hand_cards") {
				t.Fatalf("log %q, want a hand_cards script error", log)
			}
		})
	}
	// Private fake, but a hook that is not a choice hook.
	if log := runHook(t, "on_destroyed", body, &recAPI{private: true}); !strings.Contains(log, "hand_cards") {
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
			if !strings.Contains(l.text(), "hand_cards") {
				t.Fatalf("log %q, want a hand_cards script error", l.text())
			}
		})
	}
}

func TestHandCardsExceptOnly(t *testing.T) {
	api := &recAPI{private: true, hand: []engine.Card{{ID: "x_id", Name: "X"}, {ID: "y_id", Name: "Y"}, {ID: "z_id", Name: "Z"}}}
	body := `local cs = ctx.hand_cards{ except = { "X" } }
		assert(#cs == 2 and cs[1].id == "y_id" and cs[2].id == "z_id")`
	if log := runHook(t, "choice_options", body, api); log != "" {
		t.Fatalf("log %q", log)
	}
}
