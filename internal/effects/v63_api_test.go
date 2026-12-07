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

// TestFromHandDeckLockAndSummonDraw: a from_hand result may hold deck_lock = true and
// summon_draw = 1 or 2 (RUL-030), alone or beside the trap keys.
func TestFromHandDeckLockAndSummonDraw(t *testing.T) {
	for src, want := range map[string]engine.ChainTrapResult{
		`return { deck_lock = true }`:               {DeckLock: true},
		`return { summon_draw = 2 }`:                {SummonDraw: 2},
		`return { summon_draw = 1, negate = true }`: {SummonDraw: 1, Negate: true},
		`return { deck_lock = true, opp_draw = 1 }`: {DeckLock: true, OppDraw: 1},
	} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+src+" end", cards.TriggerFromHand)
		if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, chainLink); got != want || l.text() != "" {
			t.Errorf("%s: result %+v log %q, want %+v", src, got, l.text(), want)
		}
	}
}

// TestHandOnlyKeysRejected: deck_lock and summon_draw are hand-trap keys (an opp_effect trap's
// result holding one counts as {}), and their values are checked.
func TestHandOnlyKeysRejected(t *testing.T) {
	for _, src := range []string{`return { deck_lock = true }`, `return { summon_draw = 1 }`} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+src+" end", cards.TriggerOppEffect)
		if got := r.OnTriggerChain(&recAPI{}, 0, handProbe, chainLink); got != (engine.ChainTrapResult{}) || l.text() == "" {
			t.Errorf("trap %s: result %+v log %q", src, got, l.text())
		}
	}
	for _, src := range []string{`return { deck_lock = false }`, `return { deck_lock = 1 }`, `return { summon_draw = 3 }`, `return { summon_draw = 0 }`, `return { summon_draw = 1.5 }`, `return { summon_draw = "1" }`} {
		r, l := loadTrap(t, "function on_trigger(ctx) "+src+" end", cards.TriggerFromHand)
		if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, chainLink); got != (engine.ChainTrapResult{}) || l.text() == "" {
			t.Errorf("hand %s: result %+v log %q", src, got, l.text())
		}
	}
}

// loadSpell loads the probe as a spell listing triggers.
func loadSpell(t *testing.T, src string, triggers ...string) (*Runner, *logs) {
	t.Helper()
	meta := map[string]cards.CardMeta{"probe": {Type: engine.CardTypeSpell, Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: triggers}}}
	r, err := Load(writeScript(t, "s.lua", src), meta, nil)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	l := &logs{}
	r.logf = l.logf
	return r, l
}

var towerEvent = engine.SpecialSummonInfo{Count: 1, Card: engine.LinkCard{ID: "imp_token", Name: "Imp", Type: "monster"}, OppTurn: true}

// TestOppSpecialSummonHook (EFX-082): on_opp_special_summon reads ctx.event {count, card, opp_turn}
// and ctx.zone, and has on_turn_start's powers: draw works, offer raises.
func TestOppSpecialSummonHook(t *testing.T) {
	r, l := loadSpell(t, `
function on_opp_special_summon(ctx)
  local e = ctx.event
  assert(ctx.trigger == "opp_special_summon" and ctx.zone == 2)
  assert(e.count == 1 and e.opp_turn == true)
  assert(e.card.id == "imp_token" and e.card.name == "Imp" and e.card.faction == "")
  if e.opp_turn and e.count == 1 then ctx.draw(ctx.owner, 1) end
end`, cards.TriggerOppSpecialSummon)
	api := newZoneAPI(2)
	r.OnOppSpecialSummon(api, 1, probe, 2, towerEvent)
	if l.text() != "" || len(api.recAPI.calls) != 1 || api.recAPI.calls[0] != [2]int{1, 1} {
		t.Fatalf("log %q draws %v", l.text(), api.recAPI.calls)
	}
	r, l = loadSpell(t, `function on_opp_special_summon(ctx) ctx.offer() end`, cards.TriggerOppSpecialSummon)
	r.OnOppSpecialSummon(newZoneAPI(0), 0, probe, 0, towerEvent)
	if !strings.Contains(l.text(), "offer") || !strings.Contains(l.text(), "on_opp_special_summon") {
		t.Fatalf("offer: log %q", l.text())
	}
}

// TestOppSpecialSummonLoadErrors: the trigger needs its hook, the hook needs the trigger, and a
// monster or a trap may not list it.
func TestOppSpecialSummonLoadErrors(t *testing.T) {
	for name, c := range map[string]struct {
		src      string
		typ      string
		triggers []string
		want     string
	}{
		"no hook":      {"function on_turn_start(ctx) end", engine.CardTypeSpell, []string{cards.TriggerOppSpecialSummon, cards.TriggerTurnStart}, "needs hook on_opp_special_summon"},
		"unlisted":     {"function on_opp_special_summon(ctx) end", engine.CardTypeSpell, []string{cards.TriggerTurnStart}, "on_opp_special_summon"},
		"on a monster": {"function on_opp_special_summon(ctx) end", "", []string{cards.TriggerOppSpecialSummon}, "continuous spells only"},
		"on a trap":    {"function on_opp_special_summon(ctx) end", engine.CardTypeTrap, []string{cards.TriggerOppSpecialSummon}, "continuous spells only"},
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
