package effects

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// RUL-021: Trọng Thủy and Lua API v52 (`take_random_opp_hand`, the `leave` trigger).

func TestTrongThuyData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, m := pool["trong_thuy"], meta["trong_thuy"]
	if c.Name != "Trong Thuy" || m.NameVI != "Trọng Thủy" || m.Series.Code != "MYT" || m.No != 59 || m.Rarity != "epic" ||
		c.Faction != "lac_hong" || c.ATK != 4 || c.DEF != 3 || c.SummonTo != engine.SummonToOpponent || !c.NoSpecialSummon || !r.Handles("trong_thuy") {
		t.Fatalf("card %+v meta %+v", c, m)
	}
	if c.Cost != (engine.Cost{}) {
		t.Fatalf("cost %+v: it has none beyond a normal summon", c.Cost)
	}
	if len(c.Effects) != 2 || c.Effects[0].Trigger != cards.TriggerTurnStart || c.Effects[1].Trigger != cards.TriggerLeave {
		t.Fatalf("effects %+v", c.Effects)
	}
}

// TestTakeRandomOppHandOnlyInTurnStart: the call is a script error in every other hook and with
// any argument.
func TestTakeRandomOppHandOnlyInTurnStart(t *testing.T) {
	body := `ctx.take_random_opp_hand()`
	type tc struct {
		src, trigger string
		run          func(r *Runner, api *recAPI)
	}
	cases := map[string]tc{
		"destroyed": {"function on_destroyed(ctx) " + body + " end\n", cards.TriggerDestroyed, func(r *Runner, a *recAPI) { r.OnDestroyed(a, 0, probe) }},
		"turn_end":  {"function on_turn_end(ctx) " + body + " end\n", cards.TriggerTurnEnd, func(r *Runner, a *recAPI) { r.OnTurnEnd(a, 0, probe) }},
		"leave":     {"function on_leave(ctx) " + body + " end\n", cards.TriggerLeave, func(r *Runner, a *recAPI) { r.OnLeave(a, 0, probe) }},
		"summoned":  {"function on_summoned(ctx) " + body + " end\n", cards.TriggerSummoned, func(r *Runner, a *recAPI) { r.OnSummoned(a, 0, probe) }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r, l := loadTriggers(t, c.src, c.trigger)
			api := &recAPI{stealCard: &engine.Card{ID: "x", Name: "X"}}
			c.run(r, api)
			if l.text() == "" || api.stolen != 0 {
				t.Fatalf("take_random_opp_hand must raise; log %q stolen %d", l.text(), api.stolen)
			}
		})
	}
	r, l := loadTriggers(t, "function on_turn_start(ctx) "+body+" end\n", cards.TriggerTurnStart)
	api := &recAPI{stealCard: &engine.Card{ID: "x", Name: "X"}}
	r.OnTurnStart(api, 0, probe)
	if l.text() != "" || api.stolen != 1 {
		t.Fatalf("turn start: log %q stolen %d", l.text(), api.stolen)
	}
	r, l = loadTriggers(t, "function on_turn_start(ctx) ctx.take_random_opp_hand(1) end\n", cards.TriggerTurnStart)
	api = &recAPI{stealCard: &engine.Card{ID: "x", Name: "X"}}
	r.OnTurnStart(api, 0, probe)
	if l.text() == "" || api.stolen != 0 {
		t.Fatalf("an argument must raise; log %q", l.text())
	}
}

// TestTakeRandomOppHandReturnsCardOrNil: the Lua value is {id, name}, or nil for an empty hand.
func TestTakeRandomOppHandReturnsCardOrNil(t *testing.T) {
	src := "function on_turn_start(ctx)\n local c = ctx.take_random_opp_hand()\n if c == nil then ctx.draw(ctx.owner, 2) else ctx.draw(ctx.owner, 1) end\n if c ~= nil and (c.id ~= 'x' or c.name ~= 'X') then error('bad card') end\nend\n"
	r, l := loadTriggers(t, src, cards.TriggerTurnStart)
	api := &recAPI{stealCard: &engine.Card{ID: "x", Name: "X"}}
	r.OnTurnStart(api, 0, probe)
	if l.text() != "" || !slices.Equal(flat(api.calls), []int{0, 1}) {
		t.Fatalf("log %q calls %v", l.text(), api.calls)
	}
	api = &recAPI{}
	r.OnTurnStart(api, 0, probe)
	if !slices.Equal(flat(api.calls), []int{0, 2}) {
		t.Fatalf("empty hand: calls %v", api.calls)
	}
}

func flat(calls [][2]int) []int {
	var out []int
	for _, c := range calls {
		out = append(out, c[0], c[1])
	}
	return out
}

// TestLeaveHookDrawsAndCannotOffer: on_leave has Bị phá's powers except offer.
func TestLeaveHookDrawsAndCannotOffer(t *testing.T) {
	r, l := loadTriggers(t, "function on_leave(ctx) ctx.draw(ctx.owner, 1) end\n", cards.TriggerLeave)
	api := &recAPI{}
	r.OnLeave(api, 1, probe)
	if l.text() != "" || !slices.Equal(flat(api.calls), []int{1, 1}) {
		t.Fatalf("log %q calls %v", l.text(), api.calls)
	}
	r, l = loadTriggers(t, "function on_leave(ctx) ctx.offer() end\n", cards.TriggerLeave)
	api = &recAPI{}
	r.OnLeave(api, 0, probe)
	if !strings.Contains(l.text(), "offer") || api.offers != 0 {
		t.Fatalf("offer from on_leave: log %q offers %d", l.text(), api.offers)
	}
}

// TestLeaveNeedsItsHook: a card listing leave without on_leave is a load error, and the reverse.
func TestLeaveNeedsItsHook(t *testing.T) {
	meta := map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerLeave}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_destroyed(ctx) end\n"), meta, nil); err == nil {
		t.Fatal("leave without on_leave loaded")
	}
	meta = map[string]cards.CardMeta{"probe": {Effects: &cards.EffectsMeta{Script: "s.lua", Triggers: []string{cards.TriggerDestroyed}}}}
	if _, err := Load(writeScript(t, "s.lua", "function on_destroyed(ctx) end\nfunction on_leave(ctx) end\n"), meta, nil); err == nil {
		t.Fatal("on_leave without leave loaded")
	}
}

// trongThuyDuel plays seat 0's Trọng Thủy onto seat 1's field (slot 2) through the real script and
// engine; seat 1 holds heavy (a card costing one Hiến tế) and ogres.
func trongThuyDuel(t *testing.T, moves func(p *play)) *engine.Game {
	t.Helper()
	pool, r := loadReal(t)
	heavy := engine.Card{ID: "heavy", Name: "Heavy", ATK: 5, DEF: 5, Cost: engine.Cost{Sacrifice: 1}}
	d0 := waterDeck(pool, "trong_thuy")
	d1 := fill([]engine.Card{heavy}, ogre, 10)
	return waterDuel(t, r, d0, d1, func(p *play) {
		needHand(p, "trong_thuy")
		p.summon(0, "trong_thuy", 2)
		moves(p)
	})
}

func TestTrongThuyLandsOnOpponentsField(t *testing.T) {
	g := trongThuyDuel(t, func(p *play) {})
	if got := fieldCardIDs(g, 0); got[2] != "-" || slices.Contains(got, "trong_thuy") {
		t.Fatalf("own field %v", got)
	}
	if got := fieldCardIDs(g, 1); got[2] != "trong_thuy" {
		t.Fatalf("opponent field %v", got)
	}
	for seat, u := range map[engine.PlayerID]*engine.Unit{0: g.View(0).Opponent.Field[2], 1: g.View(1).Me.Field[2]} {
		if u == nil || !u.Foreign {
			t.Fatalf("seat %d does not see it as foreign: %+v", seat, u)
		}
	}
}

func TestTrongThuyStealsAtOwnersTurnStartOnly(t *testing.T) {
	g := trongThuyDuel(t, func(p *play) {})
	evts := mustApply(t, g, 0, "end_turn") // seat 1's turn: nothing is taken from seat 0
	if slices.ContainsFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvSteal }) {
		t.Fatal("stole at the controller's turn start")
	}
	hand1 := g.View(1).Me.HandCount
	evts = mustApply(t, g, 1, "end_turn") // seat 0's turn start
	var steals []engine.Event
	for _, e := range evts {
		if e.Type == engine.EvSteal {
			steals = append(steals, e)
		}
	}
	if len(steals) != 1 || steals[0].Player != 0 || steals[0].Target.ID != "trong_thuy" {
		t.Fatalf("steal events %+v", steals)
	}
	if got := g.View(1).Me.HandCount; got != hand1-1 {
		t.Fatalf("seat 1 hand %d -> %d", hand1, got)
	}
}

func TestTrongThuyLeavesWhenSacrificedAndOwnerDraws(t *testing.T) {
	var hand0, deck0 int
	g := trongThuyDuel(t, func(p *play) {
		p.do(0, "end_turn")
		heavy := slices.IndexFunc(p.g.View(1).Me.Hand, func(c engine.Card) bool { return c.ID == "heavy" })
		if heavy < 0 {
			p.err = fmt.Errorf("no heavy in hand")
			return
		}
		hand0, deck0 = p.g.View(0).Me.HandCount, p.g.View(0).Me.DeckCount
		p.do(1, fmt.Sprintf("summon:%d:0:attack:2", heavy))
	})
	v := g.View(0)
	if !slices.ContainsFunc(v.Me.Discard, func(c engine.Card) bool { return c.ID == "trong_thuy" }) ||
		slices.ContainsFunc(v.Opponent.Discard, func(c engine.Card) bool { return c.ID == "trong_thuy" }) {
		t.Fatalf("graveyards %v / %v", v.Me.Discard, v.Opponent.Discard)
	}
	if v.Me.HandCount != hand0+1 || v.Me.DeckCount != deck0-1 {
		t.Fatalf("owner hand %d -> %d, deck %d -> %d", hand0, v.Me.HandCount, deck0, v.Me.DeckCount)
	}
}
