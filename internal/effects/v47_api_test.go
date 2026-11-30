package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// load47 loads a trap script for "probe" next to a monster ("pig"), a spell and a token, so the
// v47 keys can name known and unknown ids.
func load47(t *testing.T, src string, triggers ...string) (*Runner, *logs) {
	t.Helper()
	if len(triggers) == 0 {
		triggers = []string{cards.TriggerAttacked}
	}
	meta := map[string]cards.CardMeta{
		"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}},
		"pig":   {},
		"charm": {Type: engine.CardTypeSpell},
	}
	r, err := Load(writeScript(t, "s.lua", src), meta, probeTokens)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

func trap47(t *testing.T, body string) (engine.TrapResult, string) {
	t.Helper()
	r, l := load47(t, "function on_trigger(ctx) "+body+" end")
	return r.OnTrigger(&recAPI{}, 0, trapCard, trapEvent), l.text()
}

func TestOnTriggerToken(t *testing.T) {
	got, log := trap47(t, `return {cancel = true, token = "probe_token"}`)
	if !got.Cancel || got.Token != "probe_token" || got.TokenCard.ID != "probe_token" || got.TokenCard.Name != "Tok" || log != "" {
		t.Fatalf("known token: %+v log %q", got, log)
	}
	card := trapCard
	card.Printing = "fullart"
	r, _ := load47(t, `function on_trigger(ctx) return {token = "probe_token"} end`)
	if got := r.OnTrigger(&recAPI{}, 0, card, trapEvent); got.TokenCard.Printing != "fullart" {
		t.Fatalf("token printing must follow the trap's: %+v", got.TokenCard)
	}
	for name, body := range map[string]string{
		"unknown":    `return {cancel = true, token = "nope"}`,
		"a monster":  `return {token = "pig"}`,
		"number":     `return {token = 1}`,
		"table":      `return {token = {id = "probe_token"}}`,
		"empty":      `return {token = ""}`,
		"bool":       `return {token = true}`,
		"also other": `return {token = "probe_token", bogus = 1}`,
	} {
		got, log := trap47(t, body)
		if got.Token != "" || got.Cancel || got.TokenCard.ID != "" || !strings.Contains(log, "probe") {
			t.Fatalf("%s: %+v log %q", name, got, log)
		}
	}
}

func TestOnTriggerLockAttacker(t *testing.T) {
	for _, body := range []string{
		`return {lock_attacker = true}`,
		`return {cancel = true, lock_attacker = true}`,
		`return {lock_attacker = true, attacker_atk = -2}`,
	} {
		if got, log := trap47(t, body); !got.LockAttacker || log != "" {
			t.Fatalf("%s: %+v log %q", body, got, log)
		}
	}
	for name, body := range map[string]string{
		"false":         `return {lock_attacker = false}`,
		"string":        `return {lock_attacker = "yes"}`,
		"number":        `return {lock_attacker = 1}`,
		"with attacker": `return {lock_attacker = true, attacker = "hand"}`,
		"with destroy":  `return {cancel = true, lock_attacker = true, destroy = "attacker"}`,
	} {
		got, log := trap47(t, body)
		if got.LockAttacker || got.Cancel || got.AttackerTo != "" || got.DestroyAttacker || !strings.Contains(log, "probe") {
			t.Fatalf("%s: %+v log %q", name, got, log)
		}
	}
}

func TestOnTriggerSummon(t *testing.T) {
	for _, body := range []string{
		`return {summon = {id = "pig"}}`,
		`return {summon = {id = "pig"}, token = "probe_token", lock_attacker = true, attacker_atk = -1}`,
		`return {summon = {id = "pig"}, redirect = {}}`,
	} {
		if got, log := trap47(t, body); got.Summon != "pig" || log != "" {
			t.Fatalf("%s: %+v log %q", body, got, log)
		}
	}
	for name, body := range map[string]string{
		"token id":      `return {summon = {id = "probe_token"}}`,
		"spell id":      `return {summon = {id = "charm"}}`,
		"unknown id":    `return {summon = {id = "nope"}}`,
		"missing id":    `return {summon = {}}`,
		"extra key":     `return {summon = {id = "pig", slot = 1}}`,
		"id number":     `return {summon = {id = 1}}`,
		"not a table":   `return {summon = "pig"}`,
		"with cancel":   `return {summon = {id = "pig"}, cancel = true}`,
		"with redirect": `return {summon = {id = "pig"}, redirect = {1}}`,
		"with attacker": `return {summon = {id = "pig"}, attacker = "deck"}`,
		"with destroy":  `return {summon = {id = "pig"}, destroy = "attacker"}`,
		"with ward":     `return {summon = {id = "pig"}, ward = "damage"}`,
	} {
		got, log := trap47(t, body)
		if got.Summon != "" || got.Token != "" || got.AttackerATK != 0 || !strings.Contains(log, "probe") {
			t.Fatalf("%s: %+v log %q", name, got, log)
		}
	}
}

func TestOnTriggerSummonSleep(t *testing.T) {
	run := func(body string) (engine.SummonTrapResult, string) {
		r, l := load47(t, "function on_trigger(ctx) "+body+" end", cards.TriggerOppSummon)
		return r.OnTriggerSummon(&recAPI{}, 0, trapCard, engine.SummonInfo{}), l.text()
	}
	if got, log := run(`return {summoned = "sleep"}`); got.Action != engine.SummonTrapSleep || log != "" {
		t.Fatalf("sleep: %+v log %q", got, log)
	}
	for _, body := range []string{`return {summoned = "nap"}`, `return {summoned = true}`, `return {summoned = "sleep", x = 1}`} {
		if got, log := run(body); got.Action != "" || !strings.Contains(log, "probe") {
			t.Fatalf("%s: %+v log %q", body, got, log)
		}
	}
}

func TestHasCardInCanTrigger(t *testing.T) {
	api := &recAPI{has: map[string]bool{"hand:pig": true}}
	r, l := load47(t, "function can_trigger(ctx) return ctx.has_card(\"hand\", \"pig\") and not ctx.has_card(\"deck\", \"pig\") end\nfunction on_trigger(ctx) return {} end")
	if !r.CanTrigger(api, 0, trapCard, trapEvent) || l.text() != "" {
		t.Fatalf("attacked gate: log %q", l.text())
	}
	r, l = load47(t, "function can_trigger(ctx) return ctx.has_card(\"deck\", \"pig\") end\nfunction on_trigger(ctx) return {} end", cards.TriggerOppSummon)
	if r.CanTriggerSummon(&recAPI{has: map[string]bool{"deck:pig": true}}, 0, trapCard, engine.SummonInfo{}) != true || l.text() != "" {
		t.Fatalf("opp_summon gate: log %q", l.text())
	}
	// Elsewhere the restriction is unchanged: a trap's on_trigger and a non-private on_choice raise.
	r, l = load47(t, `function on_trigger(ctx) ctx.has_card("hand", "pig") return {} end`)
	r.OnTrigger(api, 0, trapCard, trapEvent)
	if !strings.Contains(l.text(), "has_card") {
		t.Fatalf("on_trigger must raise, log %q", l.text())
	}
	r, l = load47(t, "function on_destroyed(ctx) end\nfunction choice_options(ctx) return {{id = tostring(ctx.has_card(\"hand\", \"pig\")), label = \"x\", label_en = \"x\"}} end\nfunction on_choice(ctx, id) end\n", cards.TriggerDestroyed)
	r.ChoiceOptions(&recAPI{}, 0, probe, cards.TriggerDestroyed)
	if !strings.Contains(l.text(), "has_card") {
		t.Fatalf("public choice_options must raise, log %q", l.text())
	}
}
