package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// Lua API v33 (EFX-055 card 11, Fortune Reading): deck_count, reveal_top, revealed, take_revealed.

var revealedTwo = []engine.RevealedCard{
	{Pos: 0, Card: engine.Card{ID: "a", Name: "A"}},
	{Pos: 2, Card: engine.Card{ID: "c", Name: "C"}},
}

// TestDeckCountEveryHook: ctx.deck_count() is read-only and answers in every hook, can_cast included.
func TestDeckCountEveryHook(t *testing.T) {
	body := `if ctx.deck_count() ~= 7 then error("bad deck_count") end`
	type tc struct {
		src, trigger string
		run          func(r *Runner, a *recAPI)
	}
	cases := map[string]tc{
		"destroyed":    {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
		"turn_end":     {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, a *recAPI) { r.OnTurnEnd(a, 0, probe) }},
		"per_turn":     {activateScript(body), cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.OnActivate(a, 0, probe, cards.TriggerPerTurn) }},
		"on_field":     {"function on_field(ctx) " + body + " return 0 end\n", cards.TriggerOnField, func(r *Runner, a *recAPI) { r.OnField(a, 0, probe) }},
		"on_attack":    {"function on_attack(ctx) " + body + " return {} end\n", cards.TriggerAttack, func(r *Runner, a *recAPI) { r.OnAttack(a, 0, probe) }},
		"on_cast":      {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"can_cast":     {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + body + " return true end\n", cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.CanActivate(a, 0, probe) }},
		"choice_options": {"function on_cast(ctx) end\nfunction choice_options(ctx) " + body + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerCast, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, spellCard(), cards.TriggerCast)
		}},
		"on_choice": {strings.Replace(castChoice, "%s", body, 1), cards.TriggerCast, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, spellCard(), cards.TriggerCast, "x")
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			c.run(r, &recAPI{deckCount: 7})
			if l.text() != "" {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestDeckCountArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.deck_count(1)`, `ctx.deck_count({})`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_cast(ctx) "+call+" end\n", cards.TriggerCast)
			r.OnCast(&recAPI{}, 0, spellCard())
			if !strings.Contains(l.text(), "deck_count") {
				t.Fatalf("log %q", l.text())
			}
		})
	}
}

func TestRevealTopOnlyInOnCast(t *testing.T) {
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.reveal_top(3) end\n", cards.TriggerCast)
	api := &recAPI{}
	r.OnCast(api, 0, spellCard())
	if l.text() != "" || len(api.revealN) != 1 || api.revealN[0] != 3 {
		t.Fatalf("reveal %v, log %q", api.revealN, l.text())
	}
	call := "ctx.reveal_top(3)"
	cases := map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, a *recAPI)
	}{
		"on_choice of a cast": {strings.Replace(castChoice, "%s", call, 1), cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnChoice(a, 0, spellCard(), cards.TriggerCast, "x") }},
		"choice_options": {"function on_cast(ctx) end\nfunction choice_options(ctx) " + call + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerCast, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, spellCard(), cards.TriggerCast)
		}},
		"can_cast":  {"function on_cast(ctx) end\nfunction can_cast(ctx) " + call + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"per_turn":  {activateScript(call), cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.OnActivate(a, 0, probe, cards.TriggerPerTurn) }},
		"destroyed": {"function on_destroyed(ctx) " + call + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			a := &recAPI{}
			c.run(r, a)
			if len(a.revealN) != 0 || !strings.Contains(l.text(), "reveal_top") {
				t.Fatalf("reveal %v, log %q", a.revealN, l.text())
			}
		})
	}
}

func TestRevealTopArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.reveal_top()`, `ctx.reveal_top(0)`, `ctx.reveal_top(6)`, `ctx.reveal_top(1.5)`, `ctx.reveal_top("3")`, `ctx.reveal_top(3, 1)`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, "function on_cast(ctx) "+call+" end\n", cards.TriggerCast)
			a := &recAPI{}
			r.OnCast(a, 0, spellCard())
			if len(a.revealN) != 0 || !strings.Contains(l.text(), "reveal_top") {
				t.Fatalf("reveal %v, log %q", a.revealN, l.text())
			}
		})
	}
	// An engine refusal (n above the deck, a second reveal) is a script error.
	r, l := loadTriggers(t, "function on_cast(ctx) ctx.reveal_top(3) end\n", cards.TriggerCast)
	r.OnCast(&recAPI{revealErr: engine.ErrBadReveal}, 0, spellCard())
	if !strings.Contains(l.text(), "reveal_top") || !strings.Contains(l.text(), "bad reveal") {
		t.Fatalf("log %q", l.text())
	}
}

func TestRevealedInChoiceHooks(t *testing.T) {
	check := `local r = ctx.revealed()
  if r == nil or #r ~= 2 or r[1].pos ~= 0 or r[1].id ~= "a" or r[1].name ~= "A" or r[2].pos ~= 2 or r[2].id ~= "c" then error("bad revealed") end`
	opts := "function on_cast(ctx) end\nfunction choice_options(ctx) " + check + " return {} end\nfunction on_choice(ctx, id) end\n"
	r, l := loadTriggers(t, opts, cards.TriggerCast)
	a := &recAPI{revealed: revealedTwo}
	r.ChoiceOptions(a, 0, spellCard(), cards.TriggerCast)
	if l.text() != "" || a.revealedCalls != 1 {
		t.Fatalf("choice_options: calls %d log %q", a.revealedCalls, l.text())
	}
	r, l = loadTriggers(t, strings.Replace(castChoice, "%s", check, 1), cards.TriggerCast)
	a = &recAPI{revealed: revealedTwo}
	r.OnChoice(a, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || a.revealedCalls != 1 {
		t.Fatalf("on_choice: calls %d log %q", a.revealedCalls, l.text())
	}
	// The engine's nil (another source card, nothing revealed) reads as nil.
	r, l = loadTriggers(t, strings.Replace(castChoice, "%s", `if ctx.revealed() ~= nil then error("not nil") end`, 1), cards.TriggerCast)
	r.OnChoice(&recAPI{}, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" {
		t.Fatalf("nil revealed: log %q", l.text())
	}
}

func TestRevealedNilOutsideChoiceHooks(t *testing.T) {
	body := `if ctx.revealed() ~= nil then error("revealed outside a choice") end`
	cases := map[string]struct {
		src, trigger string
		run          func(r *Runner, a *recAPI)
	}{
		"on_cast":   {"function on_cast(ctx) " + body + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"can_cast":  {"function on_cast(ctx) end\nfunction can_cast(ctx) " + body + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"per_turn":  {activateScript(body), cards.TriggerPerTurn, func(r *Runner, a *recAPI) { r.OnActivate(a, 0, probe, cards.TriggerPerTurn) }},
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			a := &recAPI{revealed: revealedTwo}
			c.run(r, a)
			if l.text() != "" || a.revealedCalls != 0 {
				t.Fatalf("calls %d log %q", a.revealedCalls, l.text())
			}
		})
	}
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", `ctx.revealed(1)`, 1), cards.TriggerCast)
	r.OnChoice(&recAPI{revealed: revealedTwo}, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "revealed") {
		t.Fatalf("extra argument: log %q", l.text())
	}
}

func TestTakeRevealedOnlyInCastChoice(t *testing.T) {
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", "ctx.take_revealed(2)", 1), cards.TriggerCast)
	a := &recAPI{}
	r.OnChoice(a, 0, spellCard(), cards.TriggerCast, "x")
	if l.text() != "" || len(a.taken) != 1 || a.taken[0] != 2 {
		t.Fatalf("taken %v log %q", a.taken, l.text())
	}
	call := "ctx.take_revealed(0)"
	cases := map[string]struct {
		src, trigger string
		run          func(r *Runner, a *recAPI)
	}{
		"on_cast": {"function on_cast(ctx) " + call + " end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.OnCast(a, 0, spellCard()) }},
		"choice_options": {"function on_cast(ctx) end\nfunction choice_options(ctx) " + call + " return {} end\nfunction on_choice(ctx, id) end\n", cards.TriggerCast, func(r *Runner, a *recAPI) {
			r.ChoiceOptions(a, 0, spellCard(), cards.TriggerCast)
		}},
		"can_cast": {"function on_cast(ctx) end\nfunction can_cast(ctx) " + call + " return true end\n", cards.TriggerCast, func(r *Runner, a *recAPI) { r.CanCast(a, 0, spellCard()) }},
		"on_choice of per_turn": {"function on_activate(ctx) end\nfunction choice_options(ctx) return {} end\nfunction on_choice(ctx, id) " + call + " end\n", cards.TriggerPerTurn, func(r *Runner, a *recAPI) {
			r.OnChoice(a, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn, "x")
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			a := &recAPI{}
			c.run(r, a)
			if len(a.taken) != 0 || !strings.Contains(l.text(), "take_revealed") {
				t.Fatalf("taken %v log %q", a.taken, l.text())
			}
		})
	}
}

func TestTakeRevealedArgsValidated(t *testing.T) {
	for _, call := range []string{`ctx.take_revealed()`, `ctx.take_revealed(-1)`, `ctx.take_revealed(5)`, `ctx.take_revealed(1.5)`, `ctx.take_revealed("1")`, `ctx.take_revealed(1, 2)`} {
		t.Run(call, func(t *testing.T) {
			r, l := loadTriggers(t, strings.Replace(castChoice, "%s", call, 1), cards.TriggerCast)
			a := &recAPI{}
			r.OnChoice(a, 0, spellCard(), cards.TriggerCast, "x")
			if len(a.taken) != 0 || !strings.Contains(l.text(), "take_revealed") {
				t.Fatalf("taken %v log %q", a.taken, l.text())
			}
		})
	}
	r, l := loadTriggers(t, strings.Replace(castChoice, "%s", "ctx.take_revealed(1)", 1), cards.TriggerCast)
	r.OnChoice(&recAPI{takeErr: engine.ErrBadReveal}, 0, spellCard(), cards.TriggerCast, "x")
	if !strings.Contains(l.text(), "take_revealed") || !strings.Contains(l.text(), "bad reveal") {
		t.Fatalf("engine refusal: log %q", l.text())
	}
}
