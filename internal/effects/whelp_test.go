package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const (
	whelpKillText    = "+1 Growth counter (max 2)."
	whelpPerTurnText = "With 2 Growth counters: sacrifice this card, Special Summon Legendary Dragon from your hand or deck."
)

// victim is seat 1's whole deck in the counter games: a 1/1 that any attacker kills.
var victim = engine.Card{ID: "victim", Name: "Victim", ATK: 1, DEF: 1}

// play applies moves until the first refusal, which it keeps; a seed search skips a game
// whose moves did not all apply.
type play struct {
	g   *engine.Game
	err error
}

func (p *play) do(seat engine.PlayerID, id string) {
	if p.err == nil {
		_, p.err = p.g.Apply(seat, id)
	}
	if p.err == nil {
		_, p.err = enginetest.SkipEmptyChainWindowsErr(p.g)
	}
}

// summon plays seat's first hand card with this id into slot, in attack.
func (p *play) summon(seat engine.PlayerID, id string, slot int) {
	i := slices.IndexFunc(p.g.View(seat).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	if i < 0 && p.err == nil {
		p.err = fmt.Errorf("no %s in seat %d's hand", id, seat)
	}
	p.do(seat, fmt.Sprintf("summon:%d:%d:attack", i, slot))
}

// counterGame searches seeds for a game, seat 0 first, opening with startHand cards from d0
// (seat 1 holds only victims), in which every move of moves applies and ok then holds.
func counterGame(t *testing.T, r *Runner, d0 []engine.Card, startHand int, moves func(p *play), ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand = startHand
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	rules.MaxHand = 10
	victims := make([]engine.Card, len(d0))
	for i := range victims {
		victims[i] = victim
	}
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, victims}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		moves(p)
		if p.err == nil && ok(g) {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

// counters is the view's counters of seat 0's unit in slot, as "kind:count".
func counters(g *engine.Game, slot int) []string {
	u := g.View(0).Me.Field[slot]
	if u == nil {
		return nil
	}
	var out []string
	for _, c := range u.CounterView {
		out = append(out, fmt.Sprintf("%s:%d", c.Kind, c.Count))
	}
	return out
}

func inHand(g *engine.Game, id string) bool { return slices.Contains(ids(g.View(0).Me.Hand), id) }

func legalHas(g *engine.Game, id string) bool {
	return slices.Contains(actionIDs(g.LegalActions(0)), id)
}

// freeWhelp is the shipped Whelp without its summon cost (Hiến tế 1), so the counter games can
// summon it on an empty field; the cost is pinned by TestWhelpTexts and TestShippedCardPrices.
func freeWhelp(pool map[string]engine.Card) engine.Card {
	w := pool["dragon_whelp"]
	w.Cost = engine.Cost{}
	return w
}

// whelpDeck is seat 0's deck: a Whelp (free, see freeWhelp), dragons Legendary Dragons, and Ogres to fill 9 cards.
func whelpDeck(pool map[string]engine.Card, dragons int) []engine.Card {
	d := []engine.Card{freeWhelp(pool)}
	for range dragons {
		d = append(d, pool["legendary_dragon"])
	}
	for len(d) < 9 {
		d = append(d, ogre)
	}
	return d
}

// whelpKills: seat 0 summons the Whelp in slot 0 (turn 1); then, kills times, seat 1 summons
// a victim and the Whelp kills it on seat 0's next turn. It stops in seat 0's Main 2 after
// the last kill, or in seat 0's Main 1 of turn 3 with no kill.
func whelpKills(kills int) func(p *play) {
	return func(p *play) {
		p.summon(0, "dragon_whelp", 0)
		p.do(0, "end_turn")
		if kills == 0 {
			p.do(1, "end_turn")
			return
		}
		for i := range kills {
			if i > 0 {
				p.do(0, "end_turn")
			}
			p.summon(1, "victim", 0)
			p.do(1, "end_turn")
			p.do(0, "to_battle")
			p.do(0, "attack:0:0")
		}
		p.do(0, "end_battle")
	}
}

func always(*engine.Game) bool { return true }

func TestWhelpTexts(t *testing.T) {
	pool, r := loadReal(t)
	w := pool["dragon_whelp"]
	want := []engine.Effect{{Trigger: "kill", Text: whelpKillText}, {Trigger: "per_turn", Text: whelpPerTurnText}}
	if !slices.Equal(w.Effects, want) || !r.Handles("dragon_whelp") {
		t.Fatalf("dragon_whelp effects %+v handled %v", w.Effects, r.Handles("dragon_whelp"))
	}
	if w.Cost != (engine.Cost{Sacrifice: 1}) {
		t.Fatalf("dragon_whelp cost %+v, want Hiến tế 1", w.Cost)
	}
}

func TestWhelpCountersFromKills(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(2), always)
	if got := counters(g, 0); !reflect.DeepEqual(got, []string{"growth:2"}) {
		t.Fatalf("after 2 kills %v", got)
	}
	g = counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(3), always)
	if got := counters(g, 0); !reflect.DeepEqual(got, []string{"growth:2"}) {
		t.Fatalf("after 3 kills %v", got)
	}
	u := g.View(0).Me.Field[0]
	if u.CounterView[0].Label != "Growth" {
		t.Fatalf("label %q", u.CounterView[0].Label)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// TestWhelpCounterEvents: each kill logs effect(kill) then a counter event; the third kill
// at the cap logs no counter event.
func TestWhelpCounterEvents(t *testing.T) {
	pool, r := loadReal(t)
	g := counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(2), always)
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	for _, e := range evs {
		if e.Type == engine.EvCounter {
			t.Fatalf("counter event at the cap %+v", e)
		}
	}
}

func TestWhelpActivationGated(t *testing.T) {
	pool, r := loadReal(t)
	for kills, want := range []bool{false, false, true} {
		g := counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(kills), always)
		if got := legalHas(g, "activate:field:0"); got != want {
			t.Fatalf("%d kills: activate:field:0 legal %v, want %v (counters %v)", kills, got, want, counters(g, 0))
		}
	}
}

func TestWhelpEvolvesFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(2), func(g *engine.Game) bool {
		return !inHand(g, "legendary_dragon") && inHand(g, "ogre")
	})
	mustApply(t, g, 0, "activate:field:0")
	d := g.View(0).Decision
	want := []engine.ChoiceOption{{ID: "deck", Label: "Từ deck", LabelEN: "From deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d == nil || !d.Private || d.Decider != 0 || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("source decision %+v", d)
	}
	if o := options(g, 1); len(o) != 0 {
		t.Fatalf("opponent sees %+v", o)
	}

	pre := mustApply(t, g, 0, "choose:deck") // the sacrifice happens here (WEB-023)
	want = []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1", LabelEN: "Slot 1"}, {ID: "slot:1", Label: "Ô 2", LabelEN: "Slot 2"}, {ID: "slot:2", Label: "Ô 3", LabelEN: "Slot 3"}}
	if d = g.View(0).Decision; d == nil || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("slot decision %+v", d)
	}
	pre = append(pre, mustApply(t, g, 0, "choose:slot:0")...)
	want = []engine.ChoiceOption{{ID: "attack", Label: "Tấn công", LabelEN: "Attack"}, {ID: "defense", Label: "Phòng thủ", LabelEN: "Defense"}}
	if d = g.View(0).Decision; d == nil || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("stance decision %+v", d)
	}
	deckBefore := g.View(0).Me.DeckCount
	evs := append(pre, mustApply(t, g, 0, "choose:attack")...)

	var kinds []string
	for _, e := range evs {
		switch e.Type {
		case engine.EvSacrifice, engine.EvShuffle, engine.EvDestroy:
			kinds = append(kinds, string(e.Type))
		case engine.EvSummon:
			kinds = append(kinds, "summon:"+e.Card.ID+":"+e.From)
		}
	}
	if want := []string{"sacrifice", "summon:legendary_dragon:deck", "shuffle"}; !reflect.DeepEqual(kinds, want) {
		t.Fatalf("events %v, want %v", kinds, want)
	}
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "legendary_dragon" || u.Stance != engine.StanceAttack || u.CounterView != nil {
		t.Fatalf("slot 0 = %+v", u)
	}
	if !slices.Contains(ids(v.Me.Discard), "dragon_whelp") || v.Me.DeckCount != deckBefore-1 || v.Decision != nil {
		t.Fatalf("discard %v deck %d->%d decision %+v", ids(v.Me.Discard), deckBefore, v.Me.DeckCount, v.Decision)
	}
	if !hasSummon(actionIDs(g.LegalActions(0))) {
		t.Fatal("turn summon used by the evolution")
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestWhelpEvolvesFromHand(t *testing.T) {
	pool, r := loadReal(t)
	g := counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(2), func(g *engine.Game) bool {
		return inHand(g, "legendary_dragon")
	})
	mustApply(t, g, 0, "activate:field:0")
	want := []engine.ChoiceOption{{ID: "hand", Label: "Từ tay", LabelEN: "From hand"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if o := options(g, 0); !reflect.DeepEqual(o, want) {
		t.Fatalf("source options %+v", o)
	}
	mustApply(t, g, 0, "choose:hand")
	mustApply(t, g, 0, "choose:slot:2")
	mustApply(t, g, 0, "choose:defense")
	v := g.View(0)
	if v.Me.Field[0] != nil || v.Me.Field[2] == nil || v.Me.Field[2].Card.ID != "legendary_dragon" || v.Me.Field[2].Stance != engine.StanceDefense {
		t.Fatalf("field %+v %+v", v.Me.Field[0], v.Me.Field[2])
	}
	if inHand(g, "legendary_dragon") || !slices.Contains(ids(v.Me.Discard), "dragon_whelp") {
		t.Fatalf("hand %v discard %v", ids(v.Me.Hand), ids(v.Me.Discard))
	}
}

func TestWhelpSkipKeepsIt(t *testing.T) {
	pool, r := loadReal(t)
	g := counterGame(t, r, whelpDeck(pool, 1), 3, whelpKills(2), always)
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "dragon_whelp" || !reflect.DeepEqual(counters(g, 0), []string{"growth:2"}) || v.Decision != nil {
		t.Fatalf("slot 0 %+v counters %v decision %+v", u, counters(g, 0), v.Decision)
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("activation not spent")
	}
}

func TestWhelpNoDragonOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	g := counterGame(t, r, whelpDeck(pool, 0), 3, whelpKills(2), always)
	mustApply(t, g, 0, "activate:field:0")
	if o := options(g, 0); !reflect.DeepEqual(o, []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}) {
		t.Fatalf("options %+v", o)
	}
}
