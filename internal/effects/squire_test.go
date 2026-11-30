package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const (
	squireTurnEndText = "If it did not attack this turn: +1 Good counter (max 2)."
	squireKillText    = "+1 Evil counter (max 2)."
	squirePerTurnText = "With 2 Good or 2 Evil counters: sacrifice this card, Special Summon Elite Swordsman (Good) or Dark Knight (Evil) from your hand or deck."
)

// squireDeck is seat 0's deck: a Squire, two Elite Swordsmen, two Dark Knights and Ogres to
// fill 12 cards.
func squireDeck(pool map[string]engine.Card) []engine.Card {
	d := []engine.Card{pool["squire"], pool["elite_swordsman"], pool["elite_swordsman"], pool["dark_knight"], pool["dark_knight"]}
	for len(d) < 12 {
		d = append(d, ogre)
	}
	return d
}

// count is how many cards with this id seat 0 holds.
func count(g *engine.Game, id string) int {
	n := 0
	for _, c := range g.View(0).Me.Hand {
		if c.ID == id {
			n++
		}
	}
	return n
}

// squireGood: seat 0 summons the Squire in slot 0 (turn 1) and passes turns 1 and 3 without
// attacking; it stops in seat 0's Main 1 of turn 5 with 2 Thiện.
func squireGood(p *play) {
	p.summon(0, "squire", 0)
	p.do(0, "end_turn")
	p.do(1, "end_turn")
	p.do(0, "end_turn")
	p.do(1, "end_turn")
}

// squireBoth: the Squire gets 1 Thiện (turn 1), kills on turns 3 and 5 (2 Ác) and passes turn
// 7 (2 Thiện); it stops in seat 0's Main 1 of turn 9.
func squireBoth(p *play) {
	p.summon(0, "squire", 0)
	p.do(0, "end_turn")
	for range 2 {
		p.summon(1, "victim", 0)
		p.do(1, "end_turn")
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
		p.do(0, "end_turn")
	}
	p.do(1, "end_turn")
	p.do(0, "end_turn")
	p.do(1, "end_turn")
}

func TestSquireTexts(t *testing.T) {
	pool, r := loadReal(t)
	s := pool["squire"]
	want := []engine.Effect{
		{Trigger: "turn_end", Text: squireTurnEndText},
		{Trigger: "kill", Text: squireKillText},
		{Trigger: "per_turn", Text: squirePerTurnText},
	}
	if !slices.Equal(s.Effects, want) || !r.Handles("squire") {
		t.Fatalf("squire effects %+v handled %v", s.Effects, r.Handles("squire"))
	}
}

func TestSquireCounters(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := counterGame(t, r, squireDeck(pool), 3, func(p *play) { p.summon(0, "squire", 0) }, always)
	step := func(want []string, moves ...[2]any) []engine.Event {
		t.Helper()
		var evs []engine.Event
		for _, m := range moves {
			evs = append(evs, mustApply(t, g, m[0].(engine.PlayerID), m[1].(string))...)
		}
		if got := counters(g, 0); !reflect.DeepEqual(got, want) {
			t.Fatalf("after %v: counters %v, want %v", moves, got, want)
		}
		return evs
	}
	mv := func(p engine.PlayerID, id string) [2]any { return [2]any{p, id} }

	// Turn 1 ends without an attack: +1 Thiện.
	step([]string{"good:1"}, mv(0, "end_turn"))
	// Turn 3: a kill gives +1 Ác; the turn ends after an attack, so no Thiện.
	step([]string{"good:1", "evil:1"}, mv(1, "summon:0:0:attack"), mv(1, "end_turn"), mv(0, "to_battle"), mv(0, "attack:0:0"))
	step([]string{"good:1", "evil:1"}, mv(0, "end_turn"))
	// Turn 5: a direct attack kills nothing and still counts as attacking.
	step([]string{"good:1", "evil:1"}, mv(1, "end_turn"), mv(0, "to_battle"), mv(0, "attack:0:direct"), mv(0, "end_turn"))
	// Turn 7: second kill, 2 Ác.
	step([]string{"good:1", "evil:2"}, mv(1, "summon:0:0:attack"), mv(1, "end_turn"), mv(0, "to_battle"), mv(0, "attack:0:0"), mv(0, "end_turn"))
	// Turn 9 without an attack: 2 Thiện.
	step([]string{"good:2", "evil:2"}, mv(1, "end_turn"), mv(0, "end_turn"))
	// At the cap neither kind grows, and no counter event is logged.
	evs := step([]string{"good:2", "evil:2"}, mv(1, "summon:0:0:attack"), mv(1, "end_turn"), mv(0, "to_battle"), mv(0, "attack:0:0"), mv(0, "end_turn"),
		mv(1, "end_turn"), mv(0, "end_turn"))
	for _, e := range evs {
		if e.Type == engine.EvCounter {
			t.Fatalf("counter event at the cap %+v", e)
		}
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestSquireGate(t *testing.T) {
	pool, r := loadReal(t)
	// One Thiện (turn 1 passed): no activation on turn 3.
	g := counterGame(t, r, squireDeck(pool), 3, func(p *play) {
		p.summon(0, "squire", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
	}, always)
	if !reflect.DeepEqual(counters(g, 0), []string{"good:1"}) || legalHas(g, "activate:field:0") {
		t.Fatalf("1 Thiện: counters %v activatable %v", counters(g, 0), legalHas(g, "activate:field:0"))
	}
	// Two Thiện: activatable.
	g = counterGame(t, r, squireDeck(pool), 3, squireGood, always)
	if !reflect.DeepEqual(counters(g, 0), []string{"good:2"}) || !legalHas(g, "activate:field:0") {
		t.Fatalf("2 Thiện: counters %v activatable %v", counters(g, 0), legalHas(g, "activate:field:0"))
	}
	// One Ác, one Thiện: not activatable.
	g = counterGame(t, r, squireDeck(pool), 3, func(p *play) {
		p.summon(0, "squire", 0)
		p.do(0, "end_turn")
		p.summon(1, "victim", 0)
		p.do(1, "end_turn")
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
		p.do(0, "end_battle")
	}, always)
	if !reflect.DeepEqual(counters(g, 0), []string{"good:1", "evil:1"}) || legalHas(g, "activate:field:0") {
		t.Fatalf("1+1: counters %v activatable %v", counters(g, 0), legalHas(g, "activate:field:0"))
	}
}

var (
	eliteHand  = engine.ChoiceOption{ID: "elite:hand", Label: "Elite Swordsman, từ tay", LabelEN: "Elite Swordsman, from hand", Card: "elite_swordsman"}
	eliteDeck  = engine.ChoiceOption{ID: "elite:deck", Label: "Elite Swordsman, từ deck", LabelEN: "Elite Swordsman, from deck", Card: "elite_swordsman"}
	knightHand = engine.ChoiceOption{ID: "knight:hand", Label: "Dark Knight, từ tay", LabelEN: "Dark Knight, from hand", Card: "dark_knight"}
	knightDeck = engine.ChoiceOption{ID: "knight:deck", Label: "Dark Knight, từ deck", LabelEN: "Dark Knight, from deck", Card: "dark_knight"}
	skip       = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
)

func TestSquirePickOptions(t *testing.T) {
	pool, r := loadReal(t)
	// 2 Thiện only: Elite Swordsman, from each zone that holds one.
	g := counterGame(t, r, squireDeck(pool), 3, squireGood, func(g *engine.Game) bool {
		return count(g, "elite_swordsman") == 1
	})
	mustApply(t, g, 0, "activate:field:0")
	d := g.View(0).Decision
	if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{eliteHand, eliteDeck, skip}) {
		t.Fatalf("pick decision %+v", d)
	}
	if o := options(g, 1); len(o) != 0 {
		t.Fatalf("opponent sees %+v", o)
	}
	// Both in hand: only the hand option.
	g = counterGame(t, r, squireDeck(pool), 3, squireGood, func(g *engine.Game) bool {
		return count(g, "elite_swordsman") == 2
	})
	mustApply(t, g, 0, "activate:field:0")
	if o := options(g, 0); !reflect.DeepEqual(o, []engine.ChoiceOption{eliteHand, skip}) {
		t.Fatalf("both elites in hand: %+v", o)
	}
	// 2 of each: both targets.
	g = counterGame(t, r, squireDeck(pool), 3, squireBoth, func(g *engine.Game) bool {
		return count(g, "elite_swordsman") == 1 && count(g, "dark_knight") == 1
	})
	if !reflect.DeepEqual(counters(g, 0), []string{"good:2", "evil:2"}) {
		t.Fatalf("counters %v", counters(g, 0))
	}
	mustApply(t, g, 0, "activate:field:0")
	if o := options(g, 0); !reflect.DeepEqual(o, []engine.ChoiceOption{eliteHand, eliteDeck, knightHand, knightDeck, skip}) {
		t.Fatalf("2 of each: %+v", o)
	}
}

func TestSquireEvolvesToDarkKnight(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := counterGame(t, r, squireDeck(pool), 3, squireBoth, func(g *engine.Game) bool {
		return count(g, "dark_knight") >= 1
	})
	knights := count(g, "dark_knight")
	mustApply(t, g, 0, "activate:field:0")
	pre := mustApply(t, g, 0, "choose:knight:hand") // the sacrifice happens here (WEB-023)
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1", LabelEN: "Slot 1"}, {ID: "slot:1", Label: "Ô 2", LabelEN: "Slot 2"}, {ID: "slot:2", Label: "Ô 3", LabelEN: "Slot 3"}}
	if o := options(g, 0); !reflect.DeepEqual(o, want) {
		t.Fatalf("slot options %+v", o)
	}
	pre = append(pre, mustApply(t, g, 0, "choose:slot:0")...)
	evs := append(pre, mustApply(t, g, 0, "choose:attack")...)
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "dark_knight" || u.Stance != engine.StanceAttack || u.CounterView != nil {
		t.Fatalf("slot 0 = %+v", u)
	}
	if v.Me.Field[1] != nil || v.Me.Field[2] != nil {
		t.Fatalf("Hiến tế paid: field %+v", v.Me.Field)
	}
	if count(g, "dark_knight") != knights-1 || !slices.Contains(ids(v.Me.Discard), "squire") {
		t.Fatalf("hand %v discard %v", ids(v.Me.Hand), ids(v.Me.Discard))
	}
	if got := typesOfEvents(evs, engine.EvSacrifice, engine.EvSummon, engine.EvDestroy); !reflect.DeepEqual(got, []string{"sacrifice", "summon"}) {
		t.Fatalf("events %v", got)
	}
	if !hasSummon(actionIDs(g.LegalActions(0))) {
		t.Fatal("turn summon used by the evolution")
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestSquireEvolvesToEliteSwordsman(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := counterGame(t, r, squireDeck(pool), 3, squireGood, func(g *engine.Game) bool {
		return count(g, "elite_swordsman") >= 1
	})
	swordsmen := count(g, "elite_swordsman")
	mustApply(t, g, 0, "activate:field:0")
	evs := mustApply(t, g, 0, "choose:elite:hand") // the sacrifice happens here (WEB-023)
	evs = append(evs, mustApply(t, g, 0, "choose:slot:1")...)
	evs = append(evs, mustApply(t, g, 0, "choose:defense")...)
	v := g.View(0)
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "elite_swordsman" || u.Stance != engine.StanceDefense || u.CounterView != nil {
		t.Fatalf("slot 1 = %+v", u)
	}
	if v.Me.Field[0] != nil {
		t.Fatalf("Squire still on the field: %+v", v.Me.Field[0])
	}
	if count(g, "elite_swordsman") != swordsmen-1 || !slices.Contains(ids(v.Me.Discard), "squire") {
		t.Fatalf("hand %v discard %v", ids(v.Me.Hand), ids(v.Me.Discard))
	}
	if got := typesOfEvents(evs, engine.EvSacrifice, engine.EvSummon, engine.EvDestroy); !reflect.DeepEqual(got, []string{"sacrifice", "summon"}) {
		t.Fatalf("events %v", got)
	}
	if !hasSummon(actionIDs(g.LegalActions(0))) {
		t.Fatal("turn summon used by the evolution")
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestSquireSkipKeepsSquire(t *testing.T) {
	pool, r := loadReal(t)
	g := counterGame(t, r, squireDeck(pool), 3, squireGood, always)
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "squire" {
		t.Fatalf("slot 0 = %+v", u)
	}
	if !reflect.DeepEqual(counters(g, 0), []string{"good:2"}) {
		t.Fatalf("counters %v", counters(g, 0))
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("activation not spent")
	}
	if v.Decision != nil {
		t.Fatalf("decision still open: %+v", v.Decision)
	}
}

// typesOfEvents lists the types of evs that are in keep, in order.
func typesOfEvents(evs []engine.Event, keep ...engine.EventType) []string {
	var out []string
	for _, e := range evs {
		if slices.Contains(keep, e.Type) {
			out = append(out, string(e.Type))
		}
	}
	return out
}
