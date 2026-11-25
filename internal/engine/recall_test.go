package engine

import (
	"reflect"
	"testing"
)

// recallUnit is a field unit with Thu hồi, summoned on turn 1.
func recallUnit(atk, def int, st Stance) *Unit {
	u := unit(atk, def, st, 1)
	u.Card.ID, u.Card.Name, u.Card.Recall = "assassin", "Assassin", true
	return u
}

// expectReturned checks the recaller left slot 0 for the end of seat 0's hand, through one
// `return` event and no destroy of its own.
func expectReturned(t *testing.T, g *Game, evs []Event, handBefore, discardBefore int) {
	t.Helper()
	if g.fields[0][0] != nil {
		t.Fatalf("still on the field: %+v", g.fields[0][0])
	}
	hand := g.hands[0]
	if len(hand) != handBefore+1 || hand[len(hand)-1].ID != "assassin" {
		t.Fatalf("hand %v", hand)
	}
	if len(g.discard[0]) != discardBefore {
		t.Fatalf("discard %v", g.discard[0])
	}
	n := 0
	for _, e := range evs {
		if e.Type == EvReturn {
			n++
			if e.Player != 0 || e.Slot == nil || *e.Slot != 0 || e.Card == nil || e.Card.ID != "assassin" {
				t.Fatalf("return event %+v", e)
			}
		}
		if e.Type == EvDestroy && e.Card != nil && e.Card.ID == "assassin" {
			t.Fatalf("assassin destroyed: %+v", e)
		}
	}
	if n != 1 {
		t.Fatalf("%d return events", n)
	}
}

func expectStayed(t *testing.T, g *Game, evs []Event) {
	t.Helper()
	if got := typesOf(evs, EvReturn); len(got) != 0 {
		t.Fatalf("returned: %v", got)
	}
	for _, c := range g.hands[0] {
		if c.ID == "assassin" {
			t.Fatal("assassin in hand")
		}
	}
}

func TestRecallAfterDirect(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), nil)
	g.setField(1)
	h, d := len(g.hands[0]), len(g.discard[0])
	evs := mustApply(t, g, 0, "attack:0:direct")
	expectReturned(t, g, evs, h, d)
}

func TestRecallAfterKill(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), unit(2, 2, StanceAttack, 1))
	h, d := len(g.hands[0]), len(g.discard[0])
	evs := mustApply(t, g, 0, "attack:0:0")
	expectReturned(t, g, evs, h, d)
	if g.fields[1][0] != nil {
		t.Fatal("defender survived")
	}
}

func TestRecallAfterBounceOffDefense(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), unit(0, 9, StanceDefense, 1))
	hp := g.hp[0]
	h, d := len(g.hands[0]), len(g.discard[0])
	evs := mustApply(t, g, 0, "attack:0:0")
	expectReturned(t, g, evs, h, d)
	if g.hp[0] != hp-4 {
		t.Fatalf("hp %d, want %d", g.hp[0], hp-4)
	}
}

func TestRecallAfterUndyingSave(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), undyingUnit(2, 0, StanceAttack, 1))
	h, d := len(g.hands[0]), len(g.discard[0])
	evs := mustApply(t, g, 0, "attack:0:0")
	expectReturned(t, g, evs, h, d)
	if got := typesOf(evs, EvProtect, EvReturn); !reflect.DeepEqual(got, []string{"protect", "return"}) {
		t.Fatalf("events %v", got)
	}
}

func TestRecallNotOnTie(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), unit(5, 0, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	expectStayed(t, g, evs)
	if g.fields[0][0] != nil {
		t.Fatal("tie left the assassin")
	}
}

func TestRecallNotWhenDestroyed(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), unit(9, 0, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	expectStayed(t, g, evs)
}

func TestRecallNotOnTargeted(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), sdUnit("bomb", 1, 1, StanceAttack, SDTargeted))
	evs := mustApply(t, g, 0, "attack:0:0")
	expectStayed(t, g, evs)
	if g.fields[0][0] == nil {
		t.Fatal("assassin left the field")
	}
}

func TestRecallNotAfterGameOver(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(99, 2, StanceAttack), nil)
	g.setField(1)
	evs := mustApply(t, g, 0, "attack:0:direct")
	if !g.over {
		t.Fatal("game not over")
	}
	expectStayed(t, g, evs)
	if g.fields[0][0] == nil {
		t.Fatal("assassin left the field")
	}
}

func TestRecallIntoFullHand(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), nil)
	g.setField(1)
	g.hands[0] = deckOf(5, 1, 1)
	evs := mustApply(t, g, 0, "attack:0:direct")
	expectReturned(t, g, evs, 5, len(g.discard[0]))
	if len(g.hands[0]) != 6 {
		t.Fatalf("hand %d", len(g.hands[0]))
	}
}
