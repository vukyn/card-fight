package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// multiMeta gives the card "probe" one script and several listed triggers.
func multiMeta(script string, triggers ...string) map[string]cards.CardMeta {
	return map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: script, Triggers: triggers}}}
}

func TestLoadMultiHookScript(t *testing.T) {
	dir := writeScript(t, "m.lua", "function on_destroyed(ctx)\nend\nfunction on_kill(ctx)\nend\n")
	r, err := Load(dir, multiMeta("m.lua", cards.TriggerDestroyed, cards.TriggerKill), nil)
	if err != nil {
		t.Fatal(err)
	}
	api := &recAPI{}
	r.OnDestroyed(api, 0, probe)
	r.OnKill(api, 0, probe)
}

func TestLoadMissingListedHook(t *testing.T) {
	dir := writeScript(t, "m.lua", "function on_destroyed(ctx)\nend\n")
	_, err := Load(dir, multiMeta("m.lua", cards.TriggerDestroyed, cards.TriggerKill), nil)
	if err == nil {
		t.Fatal("want a load error")
	}
	for _, w := range []string{`"probe"`, "m.lua", "on_kill"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not mention %q", err, w)
		}
	}
}

func TestLoadUnlistedHook(t *testing.T) {
	dir := writeScript(t, "m.lua", "function on_destroyed(ctx)\nend\nfunction on_graveyard(ctx)\nend\n")
	_, err := Load(dir, multiMeta("m.lua", cards.TriggerDestroyed), nil)
	if err == nil {
		t.Fatal("want a load error")
	}
	for _, w := range []string{`"probe"`, "m.lua", "on_graveyard"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not mention %q", err, w)
		}
	}
}

func TestLoadActivateShared(t *testing.T) {
	dir := writeScript(t, "m.lua", "function on_activate(ctx)\nend\n")
	if _, err := Load(dir, multiMeta("m.lua", cards.TriggerPerTurn, cards.TriggerFromGraveyard), nil); err != nil {
		t.Fatal(err)
	}
}

func TestAddAtkByTrigger(t *testing.T) {
	// One shared on_activate: add_atk follows the trigger of the call, not the hook.
	dir := writeScript(t, "m.lua", "function on_activate(ctx)\n  ctx.add_atk(1)\nend\n")
	r, err := Load(dir, multiMeta("m.lua", cards.TriggerPerTurn, cards.TriggerFromGraveyard), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnActivate(api, 0, probe, cards.TriggerPerTurn)
	if len(api.atk) != 1 || l.text() != "" {
		t.Fatalf("per_turn: add_atk calls %v log %q", api.atk, l.text())
	}
	api = &recAPI{}
	r.OnActivate(api, 0, probe, cards.TriggerFromGraveyard)
	if len(api.atk) != 0 || !strings.Contains(l.text(), "add_atk") {
		t.Fatalf("from_graveyard: add_atk calls %v log %q", api.atk, l.text())
	}
}

func TestFromGraveyardAddAtkIsScriptError(t *testing.T) {
	dir := writeScript(t, "g.lua", "function on_activate(ctx)\n  ctx.add_atk(1)\nend\n")
	r, err := Load(dir, multiMeta("g.lua", cards.TriggerFromGraveyard), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnActivate(api, 0, probe, cards.TriggerFromGraveyard)
	if len(api.atk) != 0 || !strings.Contains(l.text(), "add_atk") || !strings.Contains(l.text(), "from_graveyard") {
		t.Fatalf("atk %v log %q", api.atk, l.text())
	}
}

func TestCtxTriggerEveryHook(t *testing.T) {
	// Each hook raises "T=<ctx.trigger>", so the log shows what the script saw.
	raise := "  error('T=' .. ctx.trigger, 0)\n"
	cases := []struct {
		name, src, trigger string
		run                func(r *Runner)
	}{
		{"destroyed", "function on_destroyed(ctx)\n" + raise + "end\n", cards.TriggerDestroyed, func(r *Runner) { r.OnDestroyed(&recAPI{}, 0, probe) }},
		{"graveyard", "function on_graveyard(ctx)\n" + raise + "end\n", cards.TriggerGraveyard, func(r *Runner) { r.OnGraveyard(&recAPI{}, 0, probe) }},
		{"kill", "function on_kill(ctx)\n" + raise + "end\n", cards.TriggerKill, func(r *Runner) { r.OnKill(&recAPI{}, 0, probe) }},
		{"on_field", "function on_field(ctx)\n" + raise + "end\n", cards.TriggerOnField, func(r *Runner) { r.OnField(&recAPI{}, 0, probe) }},
		{"per_turn", "function on_activate(ctx)\n" + raise + "end\n", cards.TriggerPerTurn, func(r *Runner) { r.OnActivate(&recAPI{}, 0, probe, cards.TriggerPerTurn) }},
		{"from_graveyard", "function on_activate(ctx)\n" + raise + "end\n", cards.TriggerFromGraveyard, func(r *Runner) { r.OnActivate(&recAPI{}, 0, probe, cards.TriggerFromGraveyard) }},
		{"choice_options", "function on_destroyed(ctx)\nend\nfunction choice_options(ctx)\n" + raise + "end\nfunction on_choice(ctx, id)\nend\n", cards.TriggerGraveyard, func(r *Runner) { r.ChoiceOptions(&recAPI{}, 0, probe, cards.TriggerGraveyard) }},
		{"on_choice", "function on_destroyed(ctx)\nend\nfunction choice_options(ctx)\nend\nfunction on_choice(ctx, id)\n" + raise + "end\n", cards.TriggerGraveyard, func(r *Runner) { r.OnChoice(&recAPI{}, 0, probe, cards.TriggerGraveyard, "go") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			trigger := c.trigger
			if c.name == "choice_options" || c.name == "on_choice" {
				trigger = cards.TriggerDestroyed
			}
			r, err := Load(writeScript(t, "m.lua", c.src), multiMeta("m.lua", trigger), nil)
			if err != nil {
				t.Fatal(err)
			}
			l := &logs{}
			r.logf = l.logf
			c.run(r)
			if !strings.Contains(l.text(), "T="+c.trigger) {
				t.Fatalf("log %q, want T=%s", l.text(), c.trigger)
			}
		})
	}
}
