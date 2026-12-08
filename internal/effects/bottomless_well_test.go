package effects

import (
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	lua "github.com/yuin/gopher-lua"
)

// EFX-086: the opp_draw_effect trap trigger and opp_mill in a chain result (Lua API v70); Bottomless
// Well (MYT 116).

var drawTrapProbe = engine.Card{ID: "probe", Name: "Probe Trap", Type: engine.CardTypeTrap, Effects: []engine.Effect{{Trigger: cards.TriggerOppDrawEffect}}}

// TestChainTrapResultOppMill: opp_mill takes an integer 1..5, alone or mixed, on a trap and a hand
// trap; anything else invalidates the result.
func TestChainTrapResultOppMill(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	tbl := func(kv map[string]lua.LValue) *lua.LTable {
		t := L.NewTable()
		for k, v := range kv {
			t.RawSetString(k, v)
		}
		return t
	}
	for _, hand := range []bool{false, true} {
		if res, err := chainTrapResult(tbl(map[string]lua.LValue{"opp_mill": lua.LNumber(3)}), hand); err != nil || res.OppMill != 3 {
			t.Fatalf("hand %v opp_mill 3: %+v %v", hand, res, err)
		}
	}
	if res, err := chainTrapResult(tbl(map[string]lua.LValue{"opp_mill": lua.LNumber(5), "negate": lua.LTrue}), false); err != nil || res.OppMill != 5 || !res.Negate {
		t.Fatalf("mixed: %+v %v", res, err)
	}
	for _, bad := range []lua.LValue{lua.LNumber(0), lua.LNumber(6), lua.LNumber(1.5), lua.LString("3"), lua.LTrue} {
		if _, err := chainTrapResult(tbl(map[string]lua.LValue{"opp_mill": bad}), false); err == nil || !strings.Contains(err.Error(), "opp_mill = 1..5") {
			t.Fatalf("opp_mill %v: err %v", bad, err)
		}
	}
}

// TestDrawTrapHooks: an opp_draw_effect trap loads with can_trigger, both hooks run with ctx.trigger
// "opp_draw_effect" and ctx.event.link, and both stay read-only.
func TestDrawTrapHooks(t *testing.T) {
	const check = `if ctx.trigger ~= "opp_draw_effect" then error("trigger " .. tostring(ctx.trigger)) end
  local l = ctx.event.link
  if l == nil or l.kind ~= "activate" or l.card.id ~= "pup" then error("link") end
  local ok, err = pcall(function() ctx.draw(0, 1) end)
  if ok or not string.find(tostring(err), "allowed", 1, true) then error("draw did not raise: " .. tostring(err)) end`
	r, l := loadTrap(t, "function can_trigger(ctx)\n  "+check+"\n  return true\nend\nfunction on_trigger(ctx)\n  "+check+"\n  return { opp_mill = 2 }\nend", cards.TriggerOppDrawEffect)
	if !r.CanTriggerDrawChain(&recAPI{}, 0, drawTrapProbe, chainLink) {
		t.Fatalf("gate closed: log %q", l.text())
	}
	if got := r.OnTriggerDrawChain(&recAPI{}, 0, drawTrapProbe, chainLink); got.OppMill != 2 || l.text() != "" {
		t.Fatalf("result %+v log %q", got, l.text())
	}
	// can_trigger is accepted with opp_draw_effect alone; a stray on_activate is still refused.
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerOppDrawEffect}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_trigger(ctx) return {} end\nfunction on_activate(ctx) end"), meta, probeTokens); err == nil {
		t.Fatal("on_activate without per_turn loaded")
	}
}

func TestBottomlessWellData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["bottomless_well"], meta["bottomless_well"]
	if c.Name != "Bottomless Well" || m.NameVI != "Giếng Không Đáy" || m.Series.Code != "MYT" || m.No != 116 || m.Rarity != "rare" || c.Faction != "" || !c.IsTrap() {
		t.Fatalf("identity %+v meta %+v", c, m)
	}
	want := []engine.Effect{{Trigger: cards.TriggerOppDrawEffect, Text: "your opponent sends the top 3 cards of their deck to the graveyard."}}
	if !slices.Equal(c.Effects, want) || m.ViResolved.Effects[0] != "đối thủ đưa 3 lá trên cùng deck xuống mộ." {
		t.Fatalf("effects %+v vi %+v", c.Effects, m.ViResolved.Effects)
	}
	_, r := loadReal(t)
	if !r.CanTriggerDrawChain(&recAPI{}, 1, c, chainLink) {
		t.Fatal("gate closed")
	}
	if got := r.OnTriggerDrawChain(&recAPI{}, 1, c, chainLink); got != (engine.ChainTrapResult{OppMill: 3}) {
		t.Fatalf("result %+v", got)
	}
}

// wellOption is the Well's option in seat 1's open chain window, "" when it is not offered.
func wellOption(g *engine.Game) string {
	d := g.View(1).Decision
	if d == nil {
		return ""
	}
	for _, o := range d.Options {
		if o.Label == "Bottomless Well" {
			return o.ID
		}
	}
	return ""
}

// TestBottomlessWellAnswersADrawSpell: the opponent casts Borrowed Luck (labelled): the Well is
// offered, mills 3 first, and the draw takes the card under them. Fireball (unlabelled) gets no Well.
func TestBottomlessWellAnswersADrawSpell(t *testing.T) {
	g := spellDuel(t, shipped(t, "borrowed_luck", "fireball"), shipped(t, "bottomless_well"))
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "bottomless_well", "set:%d")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "fireball", "cast:%d")
	if id := wellOption(g); id != "" {
		t.Fatalf("Well offered against Fireball: %s", id)
	}
	if d := g.View(1).Decision; d != nil {
		mustApply(t, g, 1, "choose:skip")
	}

	deck := g.View(0).Me.DeckCount
	grave := len(g.View(0).Me.Discard)
	hand := len(g.View(0).Me.Hand)
	playHand(t, g, 0, "borrowed_luck", "cast:%d")
	id := wellOption(g)
	if id == "" {
		t.Fatalf("no Well against Borrowed Luck: %+v", g.View(1).Decision)
	}
	evs := mustApply(t, g, 1, "choose:"+id)
	var milled []string
	drawAt, lastMill := -1, -1
	for i, e := range evs {
		if e.Type == engine.EvMill && e.Player == 0 {
			milled = append(milled, e.Card.ID)
			lastMill = i
		}
		if e.Type == engine.EvDraw && e.Player == 0 && drawAt < 0 {
			drawAt = i
		}
	}
	if len(milled) != 3 || drawAt < lastMill {
		t.Fatalf("milled %v (last at %d), draw at %d", milled, lastMill, drawAt)
	}
	me := g.View(0).Me
	// Borrowed Luck left the hand and the draw came back: the hand size is unchanged.
	if me.DeckCount != deck-4 || len(me.Hand) != hand || len(me.Discard) != grave+4 {
		t.Fatalf("deck %d->%d hand %d->%d grave %d->%d", deck, me.DeckCount, hand, len(me.Hand), grave, len(me.Discard))
	}
}
