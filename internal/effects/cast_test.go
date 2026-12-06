package effects

import (
	"errors"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

var _ engine.CastGate = (*Runner)(nil)

func spellCard() engine.Card {
	return engine.Card{ID: "probe", Name: "Probe", Type: "spell", Spell: engine.SpellInstant,
		Effects: []engine.Effect{{Trigger: cards.TriggerCast}}}
}

func castLoadErr(t *testing.T, src string, triggers ...string) error {
	t.Helper()
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}}}
	_, err := Load(writeScript(t, "s.lua", src), meta, nil)
	return err
}

func TestCastHookLoads(t *testing.T) {
	err := castLoadErr(t, "function on_choice(ctx, id) end\nfunction choice_options(ctx) return {} end\n", cards.TriggerCast)
	if err == nil || !strings.Contains(err.Error(), "on_cast") {
		t.Fatalf("missing on_cast: %v", err)
	}
	err = castLoadErr(t, "function on_cast(ctx) end\n", cards.TriggerDestroyed)
	if err == nil || !strings.Contains(err.Error(), "on_cast") {
		t.Fatalf("on_cast on non-cast card: %v", err)
	}
	err = castLoadErr(t, "function on_destroyed(ctx) end\nfunction can_cast(ctx) return true end\n", cards.TriggerDestroyed)
	if err == nil || !strings.Contains(err.Error(), "can_cast") {
		t.Fatalf("can_cast without cast: %v", err)
	}
	if err := castLoadErr(t, "function on_cast(ctx) end\nfunction can_cast(ctx) return true end\n", cards.TriggerCast); err != nil {
		t.Fatal(err)
	}
}

func TestOnCastMayOfferAndDraw(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx)\n  ctx.offer{private=true}\n  ctx.draw(ctx.owner, 2)\nend\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || len(api.offered) != 1 || !api.offered[0].private || len(api.calls) != 1 || api.calls[0] != [2]int{0, 2} {
		t.Fatalf("log %q offered %v draws %v", l.text(), api.offered, api.calls)
	}
}

func TestOnCastForbiddenCalls(t *testing.T) {
	for _, call := range []string{"ctx.add_atk(1)", `ctx.summon_card("hand", "x", 0, "attack")`, "ctx.sacrifice_self()", "ctx.grant_extra_attack()", `ctx.discard("x")`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_cast(ctx)\n  "+call+"\nend\n", cards.TriggerCast)
			api := &recAPI{}
			r.OnCast(api, 0, spellCard())
			if !strings.Contains(l.text(), "on_cast") || len(api.atk)+len(api.summons)+api.sacrificed+len(api.paid)+api.extra+len(api.discarded) != 0 {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestCanCastReadOnly(t *testing.T) {
	for _, call := range []string{"ctx.draw(ctx.owner, 1)", "ctx.offer()", `ctx.discard("x")`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx)\n  "+call+"\n  return true\nend\n", cards.TriggerCast)
			api := &recAPI{}
			if r.CanCast(api, 0, spellCard()) || !strings.Contains(l.text(), "can_cast") || len(api.calls)+api.offers+len(api.discarded) != 0 {
				t.Fatalf("log %q", l.text())
			}
		})
	}
	r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) return ctx.hand_count() == 2 end\n", cards.TriggerCast)
	if !r.CanCast(&recAPI{hand: []engine.Card{{ID: "a"}, {ID: "b"}}}, 0, spellCard()) || l.text() != "" {
		t.Fatalf("hand_count in can_cast: %q", l.text())
	}
	if r.CanCast(&recAPI{}, 0, spellCard()) {
		t.Fatal("false expected")
	}
	for name, body := range map[string]string{"non-boolean": "return 1", "error": `error("boom")`} {
		r, l := loadTriggers(t, "function on_cast(ctx) end\nfunction can_cast(ctx) "+body+" end\n", cards.TriggerCast)
		if r.CanCast(&recAPI{}, 0, spellCard()) || l.text() == "" {
			t.Fatalf("%s: want false and a log", name)
		}
	}
	// No can_cast: always castable.
	r, _ = loadTriggers(t, "function on_cast(ctx) end\n", cards.TriggerCast)
	if !r.CanCast(&recAPI{}, 0, spellCard()) {
		t.Fatal("no gate must be castable")
	}
}

const castChoice = `function on_cast(ctx) end
function choice_options(ctx) return {} end
function on_choice(ctx, id)
  %s
end
`

func TestHandCardsNoFilter(t *testing.T) {
	hand := []engine.Card{{ID: "a", Name: "A", Type: "spell"}, {ID: "b", Name: "B"}}
	check := func(call string, private bool, wantErr bool) {
		t.Helper()
		src := strings.Replace(castChoice, "%s", `local h = `+call+`
  if #h ~= 2 or h[1].id ~= "a" then error("bad") end`, 1)
		r, l := loadTriggers(t, src, cards.TriggerCast)
		api := &recAPI{hand: hand, private: private}
		r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
		if (l.text() != "") != wantErr {
			t.Fatalf("%s private=%v: log %q", call, private, l.text())
		}
	}
	check("ctx.hand_cards{}", true, false)
	check(`ctx.hand_cards{except = {"zzz"}}`, true, false)
	check("ctx.hand_cards{}", false, true)
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.hand_cards{} end\n", cards.TriggerCast)
	r.OnCast(&recAPI{hand: hand, private: true}, 0, spellCard())
	if l.text() == "" {
		t.Fatal("hand_cards must raise in on_cast")
	}
	// A filter still goes through HandCards.
	src := strings.Replace(castChoice, "%s", `ctx.hand_cards{name = "A"}`, 1)
	r, _ = loadTriggers(t, src, cards.TriggerCast)
	api := &recAPI{hand: hand, private: true}
	r.OnChoice(api, 0, spellCard(), cards.TriggerCast, "x")
	if len(api.handMatches) != 1 {
		t.Fatalf("filter path: %v", api.handMatches)
	}
}

func TestDiscardArgsValidated(t *testing.T) {
	run := func(call, trigger string) (*recAPI, string) {
		src := strings.Replace(castChoice, "%s", call, 1)
		r, l := loadTriggers(t, src, cards.TriggerCast)
		api := &recAPI{}
		r.OnChoice(api, 0, spellCard(), trigger, "x")
		return api, l.text()
	}
	if api, log := run(`ctx.discard("a")`, cards.TriggerCast); log != "" || len(api.discarded) != 1 || api.discarded[0] != "a" {
		t.Fatalf("valid: %q %v", log, api.discarded)
	}
	for _, call := range []string{"ctx.discard()", `ctx.discard("a", "b")`, "ctx.discard(1)", "ctx.discard(nil)"} {
		if api, log := run(call, cards.TriggerCast); log == "" || len(api.discarded) != 0 {
			t.Errorf("%s: log %q", call, log)
		}
	}
	// Wrong trigger in on_choice.
	if api, log := run(`ctx.discard("a")`, cards.TriggerDestroyed); log == "" || len(api.discarded) != 0 {
		t.Errorf("trigger destroyed: %q", log)
	}
	// Engine refusal (card not in hand) is a script error.
	src := strings.Replace(castChoice, "%s", `ctx.discard("a")`, 1)
	r, l := loadTriggers(t, src, cards.TriggerCast)
	r.OnChoice(&recAPI{discardErr: errors.New("no a")}, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "no a") {
		t.Errorf("engine error: %q", l.text())
	}
}

// discard must raise in every hook except on_choice of a cast.
func TestDiscardRaisesEverywhereElse(t *testing.T) {
	body := `ctx.discard("a")`
	type tc struct {
		src, trigger string
		run          func(r *Runner, api *recAPI)
	}
	cases := map[string]tc{
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) { r.OnDestroyed(api, 0, probe) }},
		"graveyard": {"function on_graveyard(ctx) " + body + " end\n", cards.TriggerGraveyard, func(r *Runner, api *recAPI) { r.OnGraveyard(api, 0, probe) }},
		"kill":      {"function on_kill(ctx) " + body + " end\n", cards.TriggerKill, func(r *Runner, api *recAPI) { r.OnKill(api, 0, probe) }},
		"turn_end":  {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) { r.OnTurnEnd(api, 0, probe) }},
		"per_turn":  {activateScript(body), cards.TriggerPerTurn, func(r *Runner, api *recAPI) { r.OnActivate(api, 0, probe, cards.TriggerPerTurn) }},
		"from_graveyard": {activateScript(body), cards.TriggerFromGraveyard, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probe, cards.TriggerFromGraveyard)
		}},
		"on_field":     {"function on_field(ctx) " + body + " return 0 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) { r.OnField(api, 0, probe) }},
		"on_attack":    {"function on_attack(ctx) " + body + " return {} end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) { r.OnAttack(api, 0, probe) }},
		"on_cast":      {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, api *recAPI) { r.OnCast(api, 0, spellCard()) }},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) { r.CanActivate(api, 0, probe) }},
		"can_cast":     {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, api *recAPI) { r.CanCast(api, 0, spellCard()) }},
		"choice_options": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.ChoiceOptions(api, 0, probe, cards.TriggerDestroyed)
		}},
		"on_choice destroyed": {"function on_destroyed(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnChoice(api, 0, probe, cards.TriggerDestroyed, "x")
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			api := &recAPI{}
			c.run(r, api)
			if l.text() == "" || len(api.discarded) != 0 {
				t.Fatalf("discard must raise; log %q discarded %v", l.text(), api.discarded)
			}
		})
	}
}

func TestHandCountEveryHook(t *testing.T) {
	body := `if ctx.hand_count() ~= 2 then error("count") end`
	cases := map[string]func(t *testing.T) string{
		"destroyed": func(t *testing.T) string {
			r, l := loadTriggers(t, "function on_destroyed(ctx) "+body+" end\n", cards.TriggerDestroyed)
			r.OnDestroyed(&recAPI{hand: []engine.Card{{ID: "a"}, {ID: "b"}}}, 0, probe)
			return l.text()
		},
		"on_cast": func(t *testing.T) string {
			r, l := loadTriggers(t, "function on_cast(ctx) "+body+" end\n", cards.TriggerCast)
			r.OnCast(&recAPI{hand: []engine.Card{{ID: "a"}, {ID: "b"}}}, 0, spellCard())
			return l.text()
		},
		"on_field": func(t *testing.T) string {
			r, l := loadTriggers(t, "function on_field(ctx) "+body+" return 0 end\n", cards.TriggerOnField)
			r.OnField(&recAPI{hand: []engine.Card{{ID: "a"}, {ID: "b"}}}, 0, probe)
			return l.text()
		},
		"on_attack": func(t *testing.T) string {
			r, l := loadTriggers(t, "function on_attack(ctx) "+body+" return {} end\n", cards.TriggerAttack)
			r.OnAttack(&recAPI{hand: []engine.Card{{ID: "a"}, {ID: "b"}}}, 0, probe)
			return l.text()
		},
		"choice_options": func(t *testing.T) string {
			r, l := loadTriggers(t, "function on_destroyed(ctx) end\nfunction choice_options(ctx) "+body+" return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerDestroyed)
			r.ChoiceOptions(&recAPI{hand: []engine.Card{{ID: "a"}, {ID: "b"}}}, 0, probe, cards.TriggerDestroyed)
			return l.text()
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			if log := run(t); log != "" {
				t.Fatalf("log %q", log)
			}
		})
	}
}

func TestOnCastMayHeal(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.heal(3) end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || len(api.healed) != 1 || api.healed[0] != 3 {
		t.Fatalf("log %q healed %v", l.text(), api.healed)
	}
}

// TestOnCastMayDamage (EFX-088, v60): ctx.damage works in on_cast; not in can_cast or cost.
func TestOnCastMayDamage(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.damage(3) end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || len(api.damaged) != 1 || api.damaged[0] != 3 {
		t.Fatalf("log %q damaged %v", l.text(), api.damaged)
	}
}
