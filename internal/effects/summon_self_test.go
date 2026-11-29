package effects

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
)

// graveChoiceScript is a from_graveyard activation that offers, with body in on_choice.
func graveChoiceScript(body string) string {
	return "function on_activate(ctx)\n  ctx.offer()\nend\n" +
		"function choice_options(ctx)\n  return " + goOption + "\nend\n" +
		"function on_choice(ctx, id)\n  " + body + "\nend\n"
}

// TestSummonSelfMovesActivatedCopy: the binding passes slot and stance through, in on_activate
// as from_graveyard and in on_choice of a decision such an activation offered.
func TestSummonSelfMovesActivatedCopy(t *testing.T) {
	t.Run("on_activate", func(t *testing.T) {
		r, l := loadTriggers(t, activateScript(`ctx.summon_self(1, "defense")`), cards.TriggerFromGraveyard)
		api := &recAPI{}
		r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
		if want := []string{"1:defense"}; !reflect.DeepEqual(api.selfSummons, want) || l.text() != "" {
			t.Fatalf("self summons %v, log %q", api.selfSummons, l.text())
		}
	})
	t.Run("on_choice", func(t *testing.T) {
		r, l := loadTriggers(t, graveChoiceScript(`ctx.summon_self(2, "attack")`), cards.TriggerFromGraveyard)
		api := &recAPI{}
		r.OnChoice(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard, "go")
		if want := []string{"2:attack"}; !reflect.DeepEqual(api.selfSummons, want) || l.text() != "" {
			t.Fatalf("self summons %v, log %q", api.selfSummons, l.text())
		}
	})
}

// TestSummonSelfOnlyFromGraveyard: a script error in every other hook or trigger, naming summon_self.
func TestSummonSelfOnlyFromGraveyard(t *testing.T) {
	const call = `ctx.summon_self(0, "defense")`
	for name, tc := range map[string]struct {
		src     string
		trigger string
		run     func(r *Runner, api *recAPI)
	}{
		"per_turn": {activateScript(call), cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.OnActivate(api, 0, probeAs(cards.TriggerPerTurn), cards.TriggerPerTurn)
		}},
		"destroyed": {"function on_destroyed(ctx) " + call + " end\n", cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnDestroyed(api, 0, probeAs(cards.TriggerDestroyed))
		}},
		"graveyard": {"function on_graveyard(ctx) " + call + " end\n", cards.TriggerGraveyard, func(r *Runner, api *recAPI) {
			r.OnGraveyard(api, 0, probeAs(cards.TriggerGraveyard))
		}},
		"kill": {"function on_kill(ctx) " + call + " end\n", cards.TriggerKill, func(r *Runner, api *recAPI) {
			r.OnKill(api, 0, probeAs(cards.TriggerKill))
		}},
		"turn_end": {"function on_turn_end(ctx) " + call + " end\n", cards.TriggerTurnEnd, func(r *Runner, api *recAPI) {
			r.OnTurnEnd(api, 0, probeAs(cards.TriggerTurnEnd))
		}},
		"on_field": {"function on_field(ctx) " + call + " return 0 end\n", cards.TriggerOnField, func(r *Runner, api *recAPI) {
			r.OnField(api, 0, probeAs(cards.TriggerOnField))
		}},
		"on_attack": {"function on_attack(ctx) " + call + " return {} end\n", cards.TriggerAttack, func(r *Runner, api *recAPI) {
			r.OnAttack(api, 0, probeAs(cards.TriggerAttack))
		}},
		"can_activate": {"function on_activate(ctx) end\nfunction can_activate(ctx) " + call + " return true end\n", cards.TriggerPerTurn, func(r *Runner, api *recAPI) {
			r.CanActivate(api, 0, probeAs(cards.TriggerPerTurn))
		}},
		"choice_options": {"function on_activate(ctx) ctx.offer() end\nfunction choice_options(ctx) " + call + " return " + goOption + " end\nfunction on_choice(ctx, id) end\n", cards.TriggerFromGraveyard, func(r *Runner, api *recAPI) {
			r.ChoiceOptions(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
		}},
		"on_choice of a destroyed offer": {choiceScript(goOption, call), cards.TriggerDestroyed, func(r *Runner, api *recAPI) {
			r.OnChoice(api, 0, probeAs(cards.TriggerDestroyed), cards.TriggerDestroyed, "go")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, tc.src, tc.trigger)
			api := &recAPI{}
			tc.run(r, api)
			if len(api.selfSummons) != 0 || !strings.Contains(l.text(), "summon_self is only allowed") {
				t.Fatalf("self summons %v, log %q", api.selfSummons, l.text())
			}
		})
	}
}

// TestSummonSelfArgsValidated: bad arguments are script errors naming summon_self, and the
// engine is never called; an engine refusal (a full slot) is a script error too.
func TestSummonSelfArgsValidated(t *testing.T) {
	for name, call := range map[string]string{
		"bad options":  `ctx.summon_self({stance = "sideways"})`,
		"one arg":      `ctx.summon_self(1)`,
		"three args":   `ctx.summon_self(1, "attack", 2)`,
		"slot -1":      `ctx.summon_self(-1, "attack")`,
		"slot 100":     `ctx.summon_self(100, "attack")`,
		"frac slot":    `ctx.summon_self(1.5, "attack")`,
		"slot string":  `ctx.summon_self("1", "attack")`,
		"bad stance":   `ctx.summon_self(1, "x")`,
		"stance numbr": `ctx.summon_self(1, 1)`,
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, activateScript(call), cards.TriggerFromGraveyard)
			api := &recAPI{}
			r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
			if len(api.selfSummons) != 0 || !strings.Contains(l.text(), "summon_self") || !strings.Contains(l.text(), "probe") {
				t.Fatalf("self summons %v, log %q", api.selfSummons, l.text())
			}
		})
	}
	t.Run("full slot", func(t *testing.T) {
		r, l := loadTriggers(t, activateScript(`ctx.summon_self(1, "attack")`+"\n  ctx.draw(0, 1)"), cards.TriggerFromGraveyard)
		api := &recAPI{selfSummonErr: errors.New("slot 1 is not empty or out of range")}
		r.OnActivate(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard)
		if !strings.Contains(l.text(), "summon_self: slot 1 is not empty") || len(api.calls) != 0 {
			t.Fatalf("log %q, draws %v: the error must stop the script", l.text(), api.calls)
		}
	})
}

// TestSummonSelfCardGone: when the engine reports the activated card gone, the call is a script
// error naming summon_self.
func TestSummonSelfCardGone(t *testing.T) {
	r, l := loadTriggers(t, graveChoiceScript(`ctx.summon_self(0, "defense")`), cards.TriggerFromGraveyard)
	api := &recAPI{selfSummonErr: errors.New("the activated card is no longer in the graveyard")}
	r.OnChoice(api, 0, probeAs(cards.TriggerFromGraveyard), cards.TriggerFromGraveyard, "go")
	if !strings.Contains(l.text(), "summon_self: the activated card is no longer in the graveyard") {
		t.Fatalf("log %q", l.text())
	}
}
