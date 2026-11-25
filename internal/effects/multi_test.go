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

func TestLoadActivateSharedAddAtk(t *testing.T) {
	// Until Task 2 keys permissions on the call's trigger, a card listing per_turn keeps add_atk.
	dir := writeScript(t, "m.lua", "function on_activate(ctx)\n  ctx.add_atk(1)\nend\n")
	r, err := Load(dir, multiMeta("m.lua", cards.TriggerPerTurn, cards.TriggerFromGraveyard), nil)
	if err != nil {
		t.Fatal(err)
	}
	api := &recAPI{}
	r.OnActivate(api, 0, probe)
	if len(api.atk) != 1 {
		t.Fatalf("add_atk calls %v", api.atk)
	}
}
