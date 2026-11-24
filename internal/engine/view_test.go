package engine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func secretGame(t *testing.T, seed int64) *Game {
	t.Helper()
	d0 := deckOf(30, 10, 10)
	for i := range d0 {
		d0[i].Name = fmt.Sprintf("SECRET-%d", i)
	}
	g, err := New(DefaultRuleset(), [2][]Card{d0, deckOf(30, 10, 10)}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return started(t, g)
}

func TestViewHidesOpponentHand(t *testing.T) {
	g := newDefault(t, 1)
	v := g.View(1)
	if v.Opponent.Hand != nil || v.Opponent.HandCount != 3 {
		t.Fatalf("opp hand=%v count=%d", v.Opponent.Hand, v.Opponent.HandCount)
	}
	if len(v.Me.Hand) != 3 || v.Me.HandCount != 3 || v.Me.DeckCount != 27 || v.Me.HP != 30 {
		t.Fatalf("me=%+v", v.Me)
	}
	if v.You != 1 || v.Turn != 1 || v.Phase != PhaseMain1 || v.Over || v.Winner != nil {
		t.Fatalf("v=%+v", v)
	}
}

func TestViewIsDeepCopy(t *testing.T) {
	g := newDefault(t, 1)
	g.setField(0, unit(1, 1, StanceAttack, 1))
	v := g.View(0)
	v.Me.Hand[0].Name = "X"
	v.Me.Field[0].Card.Name = "X"
	if g.hands[0][0].Name == "X" || g.fields[0][0].Card.Name == "X" {
		t.Fatal("view shares memory")
	}
	evs := g.Log()
	evs2 := ViewEvents(evs, 0)
	for i := range evs2 {
		if evs2[i].Card != nil {
			evs2[i].Card.Name = "X"
		}
	}
	for _, e := range g.log {
		if e.Card != nil && e.Card.Name == "X" {
			t.Fatal("ViewEvents shares Card pointer")
		}
	}
	for _, e := range g.Log() {
		if e.Card != nil {
			e.Card.Name = "Y"
		}
	}
	for _, e := range g.log {
		if e.Card != nil && e.Card.Name == "Y" {
			t.Fatal("Log shares Card pointer")
		}
	}
}

func TestViewWinner(t *testing.T) {
	g := setup(t)
	g.over, g.winner = true, 1
	v := g.View(0)
	if !v.Over || v.Winner == nil || *v.Winner != 1 {
		t.Fatalf("%+v", v)
	}
}

func TestViewEventsHidesOpponentDraw(t *testing.T) {
	g := newDefault(t, 1)
	evs := ViewEvents(g.Log(), 1)
	own, other := 0, 0
	for _, e := range evs {
		if e.Type != EvDraw {
			continue
		}
		if e.Player == 1 {
			own++
			if e.Card == nil {
				t.Fatal("own draw hidden")
			}
		} else {
			other++
			if e.Card != nil {
				t.Fatal("opponent draw leaked")
			}
		}
	}
	if own < 3 || other < 3 {
		t.Fatalf("own=%d other=%d", own, other)
	}
}

func TestViewNoLeakJSON(t *testing.T) {
	g := secretGame(t, 1)
	check := func(stage string, hidden []Card) {
		t.Helper()
		vb, _ := json.Marshal(g.View(1))
		eb, _ := json.Marshal(ViewEvents(g.Log(), 1))
		for _, c := range hidden {
			if strings.Contains(string(vb), c.Name) || strings.Contains(string(eb), c.Name) {
				t.Fatalf("%s: leaked %s", stage, c.Name)
			}
		}
	}
	check("after New", g.hands[0])
	g.current, g.summoned = 0, false
	mustApply(t, g, 0, "summon:0:0:attack")
	check("after summon", g.hands[0])
}

func TestViewEventsDiscardPublic(t *testing.T) {
	g := setup(t)
	g.hands[0] = deckOf(5, 1, 1)
	mustApply(t, g, 0, "end_turn") // P1's turn
	mustApply(t, g, 1, "end_turn") // P0 draws to 6
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 0, "discard:0")
	evs := ViewEvents(g.Log(), 1)
	discards, draws := 0, 0
	for _, e := range evs {
		switch {
		case e.Type == EvDiscard:
			discards++
			if e.Card == nil {
				t.Fatal("discard card hidden")
			}
		case e.Type == EvDraw && e.Player == 0:
			draws++
			if e.Card != nil {
				t.Fatal("P0 draw leaked")
			}
		case e.Type == EvPhaseStart || e.Type == EvPhaseEnd:
			if e.Card != nil {
				t.Fatalf("phase event has card: %+v", e)
			}
		}
	}
	if discards != 1 || draws == 0 {
		t.Fatalf("discards=%d draws=%d", discards, draws)
	}
}

func TestViewFieldHasFixedLength(t *testing.T) {
	g := setup(t)
	g.fields[0][1] = unit(4, 4, StanceDefense, 1)
	v := g.View(0)
	if len(v.Me.Field) != g.rules.MaxField || len(v.Opponent.Field) != g.rules.MaxField {
		t.Fatalf("field lengths me=%d opp=%d, want %d", len(v.Me.Field), len(v.Opponent.Field), g.rules.MaxField)
	}
	if v.Me.Field[0] != nil || v.Me.Field[1] == nil || v.Me.Field[2] != nil {
		t.Fatalf("me field %+v", v.Me.Field)
	}
	v.Me.Field[1].Card.Name = "X"
	if g.fields[0][1].Card.Name == "X" {
		t.Fatal("view shares the unit")
	}
	b, err := json.Marshal(g.View(0))
	if err != nil {
		t.Fatal(err)
	}
	js := string(b)
	if !strings.Contains(js, `"field":[null,{`) || !strings.Contains(js, `"field":[null,null,null]`) {
		t.Fatalf("json %s", js)
	}
}
