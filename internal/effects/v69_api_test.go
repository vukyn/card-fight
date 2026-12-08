package effects

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// Lua API v69 (EFX-078): the trap trigger opp_third_summon, ctx.event.kind / count and the
// third-summon result keys.

var (
	thirdSummonTrap = engine.Card{ID: "probe", Name: "Probe Stars", Type: engine.CardTypeTrap, Printing: "fullart", Effects: []engine.Effect{{Trigger: cards.TriggerOppThirdSummon}}}
	thirdSummonLink = engine.LinkInfo{Window: engine.ThirdSummonWindow, Controller: 1, Count: 3}
)

// TestV69HandResultParsed: a from_hand card's result in the third-summon window holds
// sacrifice_board, summon_self and opp_token; the token comes back built from its data, printing
// following the card's.
func TestV69HandResultParsed(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) return { sacrifice_board = true, summon_self = true, opp_token = "probe_token" } end`, cards.TriggerFromHand)
	hand := handProbe
	hand.Printing = "fullart"
	got, err := r.OnTriggerThirdSummon(&recAPI{}, 0, hand, thirdSummonLink)
	if err != nil || l.text() != "" {
		t.Fatalf("err %v log %q", err, l.text())
	}
	if !got.SacrificeBoard || !got.SummonSelf || got.DestroySummoned || got.OppToken != "probe_token" {
		t.Fatalf("result %+v", got)
	}
	if tok := got.OppTokenCard; tok.ID != "probe_token" || tok.Name != "Tok" || tok.ATK != 1 || tok.DEF != 1 || tok.Printing != "fullart" {
		t.Fatalf("token %+v", tok)
	}
}

// TestV69TrapResultParsed: a trap's result holds sacrifice_board and destroy_summoned; {} is
// nothing.
func TestV69TrapResultParsed(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) return { destroy_summoned = true, sacrifice_board = true } end`, cards.TriggerOppThirdSummon)
	got, err := r.OnTriggerThirdSummon(&recAPI{}, 0, thirdSummonTrap, thirdSummonLink)
	if err != nil || l.text() != "" || !reflect.DeepEqual(got, engine.ThirdSummonResult{SacrificeBoard: true, DestroySummoned: true}) {
		t.Fatalf("result %+v err %v log %q", got, err, l.text())
	}
	r, l = loadTrap(t, `function on_trigger(ctx) return {} end`, cards.TriggerOppThirdSummon)
	if got, err := r.OnTriggerThirdSummon(&recAPI{}, 0, thirdSummonTrap, thirdSummonLink); err != nil || !reflect.DeepEqual(got, engine.ThirdSummonResult{}) || l.text() != "" {
		t.Fatalf("empty: %+v err %v log %q", got, err, l.text())
	}
}

// TestV69BadResultsAreScriptErrors: a key the card's kind may not return, an unknown token, an
// unknown key or a wrong type is a script error, logged with the card id; nothing is returned.
func TestV69BadResultsAreScriptErrors(t *testing.T) {
	for name, c := range map[string]struct {
		ret     string
		trigger string
		card    engine.Card
	}{
		"destroy_summoned on hand": {`{ destroy_summoned = true }`, cards.TriggerFromHand, handProbe},
		"summon_self on trap":      {`{ summon_self = true }`, cards.TriggerOppThirdSummon, thirdSummonTrap},
		"opp_token on trap":        {`{ opp_token = "probe_token" }`, cards.TriggerOppThirdSummon, thirdSummonTrap},
		"unknown token":            {`{ opp_token = "no_such_token" }`, cards.TriggerFromHand, handProbe},
		"card id as token":         {`{ opp_token = "probe" }`, cards.TriggerFromHand, handProbe},
		"unknown key":              {`{ banish = true }`, cards.TriggerFromHand, handProbe},
		"chain key":                {`{ negate = true }`, cards.TriggerOppThirdSummon, thirdSummonTrap},
		"false flag":               {`{ sacrifice_board = false }`, cards.TriggerOppThirdSummon, thirdSummonTrap},
		"number flag":              {`{ summon_self = 1 }`, cards.TriggerFromHand, handProbe},
		"token not a string":       {`{ opp_token = 3 }`, cards.TriggerFromHand, handProbe},
		"not a table":              {`true`, cards.TriggerFromHand, handProbe},
	} {
		t.Run(name, func(t *testing.T) {
			r, l := loadTrap(t, "function on_trigger(ctx) return "+c.ret+" end", c.trigger)
			got, err := r.OnTriggerThirdSummon(&recAPI{}, 0, c.card, thirdSummonLink)
			if err == nil || !reflect.DeepEqual(got, engine.ThirdSummonResult{}) || !strings.Contains(l.text(), "probe") {
				t.Fatalf("result %+v err %v log %q", got, err, l.text())
			}
		})
	}
}

// TestV69ThirdSummonKeysOutsideTheWindow: in the RUL-030 chain window a from_hand card's
// third-summon keys are a script error, as any unknown key.
func TestV69ThirdSummonKeysOutsideTheWindow(t *testing.T) {
	for _, ret := range []string{`{ sacrifice_board = true }`, `{ summon_self = true }`, `{ opp_token = "probe_token" }`, `{ destroy_summoned = true }`} {
		r, l := loadTrap(t, "function on_trigger(ctx) return "+ret+" end", cards.TriggerFromHand)
		if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, chainLink); got != (engine.ChainTrapResult{}) || l.text() == "" {
			t.Errorf("%s: result %+v log %q", ret, got, l.text())
		}
	}
}

// TestV69EventKind: both hooks read ctx.event.kind "third_summon" and count in the third-summon
// window, with ctx.trigger the card's own trigger and no link; in the RUL-030 chain window kind
// is "chain", count is nil and the link is unchanged.
func TestV69EventKind(t *testing.T) {
	const third = `if ctx.event.kind ~= "third_summon" or ctx.event.count ~= 3 or ctx.event.link ~= nil then error("third " .. tostring(ctx.event.kind)) end`
	for _, c := range []struct {
		trigger string
		card    engine.Card
	}{{cards.TriggerFromHand, handProbe}, {cards.TriggerOppThirdSummon, thirdSummonTrap}} {
		check := third + "\n  if ctx.trigger ~= \"" + c.trigger + "\" then error(\"trigger \" .. tostring(ctx.trigger)) end"
		r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return {}\nend", c.trigger)
		if !r.CanTriggerThirdSummon(&recAPI{}, 0, c.card, thirdSummonLink) {
			t.Fatalf("%s: gate closed: log %q", c.trigger, l.text())
		}
		if _, err := r.OnTriggerThirdSummon(&recAPI{}, 0, c.card, thirdSummonLink); err != nil || l.text() != "" {
			t.Fatalf("%s: err %v log %q", c.trigger, err, l.text())
		}
	}
	const chain = `if ctx.event.kind ~= "chain" or ctx.event.count ~= nil or ctx.event.link.kind ~= "activate" then error("chain " .. tostring(ctx.event.kind)) end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+chain+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+chain+"\n  return { negate = true }\nend", cards.TriggerFromHand)
	windowed := chainLink
	windowed.Window = engine.ChainWindow
	for _, ev := range []engine.LinkInfo{chainLink, windowed} {
		if !r.CanTriggerHand(&recAPI{}, 0, handProbe, ev) {
			t.Fatalf("chain gate closed: log %q", l.text())
		}
		if got := r.OnTriggerHand(&recAPI{}, 0, handProbe, ev); !got.Negate || l.text() != "" {
			t.Fatalf("chain result %+v log %q", got, l.text())
		}
	}
}

// TestV69GateClosesOnKind: a from_hand gate reading kind answers one window and not the other.
func TestV69GateClosesOnKind(t *testing.T) {
	r, l := loadTrap(t, "function can_trigger(ctx) return ctx.event.kind == \"third_summon\" end\nfunction on_trigger(ctx) return {} end", cards.TriggerFromHand)
	if !r.CanTriggerThirdSummon(&recAPI{}, 0, handProbe, thirdSummonLink) || r.CanTriggerHand(&recAPI{}, 0, handProbe, chainLink) || l.text() != "" {
		t.Fatalf("gate wrong: log %q", l.text())
	}
}

// TestV69HooksReadOnly: acting calls raise in the third-summon hooks.
func TestV69HooksReadOnly(t *testing.T) {
	const body = `local ok = pcall(function() ctx.draw(0, 1) end)
  if ok then error("draw did not raise") end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+body+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+body+"\n  return {}\nend", cards.TriggerOppThirdSummon)
	if !r.CanTriggerThirdSummon(&recAPI{}, 0, thirdSummonTrap, thirdSummonLink) {
		t.Fatalf("gate: log %q", l.text())
	}
	if _, err := r.OnTriggerThirdSummon(&recAPI{}, 0, thirdSummonTrap, thirdSummonLink); err != nil || l.text() != "" {
		t.Fatalf("on_trigger: err %v log %q", err, l.text())
	}
}

// TestV69TrapGateLoads: an opp_third_summon trap may define can_trigger; on_trigger is required.
func TestV69TrapGateLoads(t *testing.T) {
	loadTrap(t, "function can_trigger(ctx) return true end\nfunction on_trigger(ctx) return {} end", cards.TriggerOppThirdSummon)
	meta := map[string]cards.CardMeta{"probe": {Type: engine.CardTypeTrap, Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerOppThirdSummon}}}}
	if _, err := Load(writeScript(t, "s.lua", "function can_trigger(ctx) return true end"), meta, probeTokens); err == nil || !strings.Contains(err.Error(), "on_trigger") {
		t.Fatalf("err %v", err)
	}
}

// TestV69GateErrorClosed: a gate error or a non-boolean closes the window and is logged.
func TestV69GateErrorClosed(t *testing.T) {
	r, l := loadTrap(t, "function can_trigger(ctx) return 1 end\nfunction on_trigger(ctx) return {} end", cards.TriggerOppThirdSummon)
	if r.CanTriggerThirdSummon(&recAPI{}, 0, thirdSummonTrap, thirdSummonLink) || !strings.Contains(l.text(), "probe") {
		t.Fatalf("gate open on a number: log %q", l.text())
	}
}

var _ engine.ThirdSummonEffects = (*Runner)(nil)

// TestV69HandNoGateClosed: a from_hand card without can_trigger stays out of the third-summon window
// (closed, nothing logged) and keeps its open gate in the chain window; a trap without one is open.
func TestV69HandNoGateClosed(t *testing.T) {
	r, l := loadTrap(t, `function on_trigger(ctx) return {} end`, cards.TriggerFromHand)
	if r.CanTriggerThirdSummon(&recAPI{}, 0, handProbe, thirdSummonLink) || l.text() != "" {
		t.Fatalf("hand card without a gate opens the window: log %q", l.text())
	}
	if !r.CanTriggerHand(&recAPI{}, 0, handProbe, chainLink) {
		t.Fatal("chain gate closed")
	}
	r, l = loadTrap(t, `function on_trigger(ctx) return {} end`, cards.TriggerOppThirdSummon)
	if !r.CanTriggerThirdSummon(&recAPI{}, 0, thirdSummonTrap, thirdSummonLink) || l.text() != "" {
		t.Fatalf("trap without a gate closed: log %q", l.text())
	}
}

// TestV69ShippedHandTrapsStayOut: the RUL-030 hand traps never answer the third-summon window, on
// either player's turn, without a script error; their chain gates are unchanged.
func TestV69ShippedHandTrapsStayOut(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	for _, id := range []string{"hush_crow", "night_owl", "moth_spirit"} {
		for _, current := range []engine.PlayerID{0, 1} {
			if r.CanTriggerThirdSummon(&recAPI{current: current}, 0, pool[id], thirdSummonLink) {
				t.Errorf("%s (current %d) answers the third-summon window", id, current)
			}
		}
	}
	if l.text() != "" {
		t.Fatalf("script errors: %q", l.text())
	}
	spell := engine.LinkInfo{Kind: "cast", Trigger: "cast", Controller: 1, Card: engine.LinkCard{ID: "s", Name: "S", Type: "spell"}, Window: engine.ChainWindow}
	for id, open := range map[string]bool{"hush_crow": true, "night_owl": true, "moth_spirit": true} {
		if got := r.CanTriggerHand(&recAPI{current: 1}, 0, pool[id], spell); got != open {
			t.Errorf("%s chain gate %v, want %v", id, got, open)
		}
	}
	if l.text() != "" {
		t.Fatalf("script errors: %q", l.text())
	}
}
