package effects

import (
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// Lua API v63 (RUL-030): the monster trigger from_hand (Từ tay).

var handProbe = engine.Card{ID: "probe", Name: "Probe Moth", ATK: 1, DEF: 1, Effects: []engine.Effect{{Trigger: cards.TriggerFromHand}}}

// TestFromHandHooksReadLink: both hooks run with ctx.trigger "from_hand" and read ctx.event.link
// as an opp_effect trap does; on_trigger's result has the chain trap's shape.
func TestFromHandHooksReadLink(t *testing.T) {
	const check = `if ctx.trigger ~= "from_hand" then error("trigger " .. tostring(ctx.trigger)) end
  local l = ctx.event.link
  if l == nil or l.kind ~= "activate" or l.trigger ~= "per_turn" or l.controller ~= 1 then error("link") end
  if l.card.id ~= "pup" or l.card.type ~= "monster" then error("card") end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return ctx.event.link.card.type == \"monster\"\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return { negate = true, opp_draw = 1 }\nend", cards.TriggerFromHand)
	if !r.CanTriggerHand(&recAPI{}, 0, handProbe, chainLink) {
		t.Fatalf("gate closed: log %q", l.text())
	}
	if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, chainLink); !got.Negate || got.OppDraw != 1 || l.text() != "" {
		t.Fatalf("result %+v log %q", got, l.text())
	}
	spellLink := chainLink
	spellLink.Card.Type = "spell"
	if r.CanTriggerHand(&recAPI{}, 0, handProbe, spellLink) {
		t.Fatal("gate open on a spell link")
	}
}

// TestFromHandGateOptional: without can_trigger the gate is open.
func TestFromHandGateOptional(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) return {} end`, cards.TriggerFromHand)
	if !r.CanTriggerHand(&recAPI{}, 0, handProbe, chainLink) || l.text() != "" {
		t.Fatalf("gate closed without can_trigger: %q", l.text())
	}
	if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, chainLink); got != (engine.ChainTrapResult{}) {
		t.Fatalf("result %+v", got)
	}
}

// TestFromHandBadResultLogged: an unknown key is logged and counts as {}.
func TestFromHandBadResultLogged(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) return { banish = true } end`, cards.TriggerFromHand)
	if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, chainLink); got != (engine.ChainTrapResult{}) || l.text() == "" {
		t.Fatalf("result %+v log %q", got, l.text())
	}
}

// TestFromHandBesideOtherTriggers: a monster may list from_hand beside other triggers, each with
// its own hook.
func TestFromHandBesideOtherTriggers(t *testing.T) {
	loadTrap(t, "function on_trigger(ctx) return {} end\nfunction on_graveyard(ctx) end", cards.TriggerFromHand, cards.TriggerGraveyard)
}

// TestFromHandLoadErrors: on_trigger is required, can_trigger needs a from_hand (or trap) trigger,
// and from_hand on a spell or a trap is a load error.
func TestFromHandLoadErrors(t *testing.T) {
	for name, c := range map[string]struct {
		src      string
		typ      string
		triggers []string
		want     string
	}{
		"no on_trigger":       {"function can_trigger(ctx) return true end\nfunction on_graveyard(ctx) end", "", []string{cards.TriggerFromHand, cards.TriggerGraveyard}, "needs hook on_trigger"},
		"gate without it":     {"function can_trigger(ctx) return true end\nfunction on_graveyard(ctx) end", "", []string{cards.TriggerGraveyard}, "from_hand"},
		"on a spell":          {"function on_trigger(ctx) return {} end", engine.CardTypeSpell, []string{cards.TriggerFromHand}, "monsters only"},
		"on a trap":           {"function on_trigger(ctx) return {} end", engine.CardTypeTrap, []string{cards.TriggerFromHand}, "monsters only"},
		"on_trigger unlisted": {"function on_trigger(ctx) return {} end", "", []string{cards.TriggerGraveyard}, "on_trigger"},
	} {
		t.Run(name, func(t *testing.T) {
			meta := map[string]cards.CardMeta{"probe": {Type: c.typ, Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: c.triggers}}}
			_, err := Load(writeScript(t, "s.lua", c.src), meta, probeTokens)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err %v, want %q", err, c.want)
			}
		})
	}
}
