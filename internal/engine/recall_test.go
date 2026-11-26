package engine

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// recallUnit is a field unit with Thu hồi, summoned on turn 1.
func recallUnit(atk, def int, st Stance) *Unit {
	u := unit(atk, def, st, 1)
	u.Card.ID, u.Card.Name, u.Card.Recall = "assassin", "Assassin", true
	return u
}

// expectReturned checks the recaller left slot 0 for a random position of seat 0's hand, through one
// `return` event and no destroy of its own.
func expectReturned(t *testing.T, g *Game, evs []Event, handBefore, discardBefore int) {
	t.Helper()
	if g.fields[0][0] != nil {
		t.Fatalf("still on the field: %+v", g.fields[0][0])
	}
	hand := g.hands[0]
	idx := -1
	for _, e := range evs {
		if e.Type == EvReturn && e.HandIdx != nil {
			idx = *e.HandIdx
		}
	}
	if len(hand) != handBefore+1 || idx < 0 || idx >= len(hand) || hand[idx].ID != "assassin" {
		t.Fatalf("hand %v idx %d", hand, idx)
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

// returnIdx runs a Thu hồi attack for seat 0 on a game seeded with seed and a hand of n cards.
func returnIdx(t *testing.T, seed uint64, n int) (idx int, hand []Card, before []Card, evs []Event) {
	t.Helper()
	g := effectDuel(t, nil, recallUnit(5, 2, StanceAttack), nil)
	g.setField(1)
	g.rng = rand.New(rand.NewPCG(seed, seed))
	g.hands[0] = deckOf(n, 1, 1)
	before = slices.Clone(g.hands[0])
	evs = mustApply(t, g, 0, "attack:0:direct")
	for _, e := range evs {
		if e.Type == EvReturn {
			if e.HandIdx == nil {
				t.Fatal("return without hand_idx")
			}
			idx = *e.HandIdx
		}
	}
	return idx, g.hands[0], before, evs
}

func TestRecallInsertsAtHandIdxKeepingOrder(t *testing.T) {
	for seed := uint64(1); seed <= 20; seed++ {
		idx, hand, before, _ := returnIdx(t, seed, 4)
		if hand[idx].ID != "assassin" {
			t.Fatalf("seed %d: hand %v idx %d", seed, hand, idx)
		}
		rest := slices.Delete(slices.Clone(hand), idx, idx+1)
		if !reflect.DeepEqual(rest, before) {
			t.Fatalf("seed %d: order changed %v vs %v", seed, rest, before)
		}
	}
}

func TestRecallLandsBeforeTheEndForSomeSeed(t *testing.T) {
	for seed := uint64(1); seed <= 40; seed++ {
		if idx, _, before, _ := returnIdx(t, seed, 4); idx < len(before) {
			return
		}
	}
	t.Fatal("every return landed at the end")
}

func TestRecallIdxDeterministicPerSeed(t *testing.T) {
	a, _, _, _ := returnIdx(t, 7, 4)
	b, _, _, _ := returnIdx(t, 7, 4)
	if a != b {
		t.Fatalf("%d != %d", a, b)
	}
}

func TestRecallEmptyHandIdxZero(t *testing.T) {
	idx, hand, _, _ := returnIdx(t, 3, 0)
	if idx != 0 || len(hand) != 1 {
		t.Fatalf("idx %d hand %v", idx, hand)
	}
}

func TestViewEventsHandIdxOwnerOnly(t *testing.T) {
	_, _, _, evs := returnIdx(t, 5, 3)
	owner, other := ViewEvents(evs, 0), ViewEvents(evs, 1)
	for i, e := range evs {
		if e.Type != EvReturn {
			continue
		}
		if owner[i].HandIdx == nil || *owner[i].HandIdx != *e.HandIdx {
			t.Fatalf("owner lost hand_idx: %+v", owner[i])
		}
		if owner[i].HandIdx == e.HandIdx {
			t.Fatal("owner copy shares the pointer")
		}
		if other[i].HandIdx != nil {
			t.Fatalf("other kept hand_idx: %+v", other[i])
		}
		raw, _ := json.Marshal(other[i])
		if strings.Contains(string(raw), "hand_idx") {
			t.Fatalf("json leaks: %s", raw)
		}
		if other[i].Card == nil || other[i].Slot == nil {
			t.Fatal("return stays public otherwise")
		}
	}
}

// A recaller that also self-destructs after_attack is gone before recall runs: no return event,
// the card is in the graveyard and the hand is unchanged.
func TestRecallNotAfterSelfDestruct(t *testing.T) {
	recaller := sdUnit("assassin", 5, 2, StanceAttack, SDAfterAttack)
	recaller.Card.Recall = true
	g := effectDuel(t, nil, recaller, unit(2, 2, StanceAttack, 1))
	h := len(g.hands[0])
	evs := mustApply(t, g, 0, "attack:0:0")
	expectStayed(t, g, evs)
	if got := selfDestructs(evs); !reflect.DeepEqual(got, []string{"0:assassin(after_attack)"}) {
		t.Fatalf("self destructs %v", got)
	}
	if g.fields[0][0] != nil || len(g.hands[0]) != h {
		t.Fatalf("field %+v hand %d, want %d", g.fields[0][0], len(g.hands[0]), h)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "assassin" {
		t.Fatalf("discard %v", g.discard[0])
	}
}

// A battle (not a direct attack) whose HP damage ends the game leaves the recaller on the field.
func TestRecallNotAfterGameOverInBattle(t *testing.T) {
	g := effectDuel(t, nil, recallUnit(9, 2, StanceAttack), unit(2, 2, StanceAttack, 1))
	g.hp[1] = 5
	evs := mustApply(t, g, 0, "attack:0:0")
	if !g.over {
		t.Fatal("game not over")
	}
	expectStayed(t, g, evs)
	if g.fields[0][0] == nil {
		t.Fatal("assassin left the field")
	}
}
