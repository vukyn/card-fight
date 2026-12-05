package engine

import (
	"reflect"
	"slices"
	"testing"
)

// RUL-021: a unit controlled by one player and owned by the other (Trọng Thủy). Wherever it leaves
// the field its card goes to the owner's zones and the owner draws one; at the owner's turn start
// it steals a random card of the controller's hand.

// ownerFake handles every card: Rời sân draws one card for the owner, Đầu lượt steals.
type ownerFake struct {
	hookFake
	left   []PlayerID
	stolen []string
}

func (f *ownerFake) OnLeave(api EffectAPI, owner PlayerID, _ Card) {
	f.left = append(f.left, owner)
	api.Draw(owner, 1)
}

func (f *ownerFake) OnTurnStart(api EffectAPI, _ PlayerID, _ Card) {
	if c, ok := api.TakeRandomOppHand(); ok {
		f.stolen = append(f.stolen, c.ID)
	}
}

func thuyCard() Card {
	return Card{ID: "thuy", Name: "Thuy", ATK: 4, DEF: 3, SummonTo: SummonToOpponent, NoSpecialSummon: true,
		Effects: []Effect{{Trigger: TriggerTurnStart}, {Trigger: TriggerLeave}}}
}

func fillDeck(g *Game, p PlayerID, n int) {
	g.decks[p] = nil
	for i := 0; i < n; i++ {
		g.decks[p] = append(g.decks[p], Card{ID: "d", Name: "D", ATK: 1, DEF: 1})
	}
}

// foreignGame is seat 0's turn 3: Trọng Thủy (owned by 0) stands in slot 0 of seat 1's field.
func foreignGame(t *testing.T) (*Game, *ownerFake) {
	t.Helper()
	g := setup(t)
	f := &ownerFake{}
	g.effects = f
	fillDeck(g, 0, 5)
	fillDeck(g, 1, 5)
	g.setField(1, &Unit{Card: thuyCard(), Stance: StanceAttack, SummonedTurn: 1, Foreign: true})
	return g, f
}

func inGrave(g *Game, p PlayerID, id string) bool {
	return slices.ContainsFunc(g.discard[p], func(c Card) bool { return c.ID == id })
}

func cardCount(cards []Card, id string) int {
	n := 0
	for _, c := range cards {
		if c.ID == id {
			n++
		}
	}
	return n
}

func TestForeignSummonOnlyIntoOpponentsEmptySlot(t *testing.T) {
	g := setup(t)
	g.effects = &ownerFake{}
	g.hands[0] = []Card{thuyCard()}
	g.setField(1, unit(1, 1, StanceAttack, 1), nil, unit(1, 1, StanceAttack, 1))
	var ids []string
	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon {
			ids = append(ids, a.ID)
		}
	}
	slices.Sort(ids)
	if !reflect.DeepEqual(ids, wantFree(g)) || len(ids) == 0 {
		t.Fatalf("summon actions %v, want %v", ids, wantFree(g))
	}
	evs := mustApply(t, g, 0, "summon:0:1:defense")
	u := g.fields[1][1]
	if u == nil || !u.Foreign || u.Card.ID != "thuy" || u.Stance != StanceDefense || occupied(g, 0) != 0 {
		t.Fatalf("fields %v / %v", fieldIDs(g, 0), fieldIDs(g, 1))
	}
	if !g.summoned {
		t.Fatal("it uses the turn's summon")
	}
	var found bool
	for _, e := range evs {
		if e.Type == EvSummon && e.Player == 1 && e.Foreign && *e.Slot == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("events %v", typesOf(evs))
	}
}

// wantFree lists the expected summon actions for the free slots of seat 1's field.
func wantFree(g *Game) []string {
	var out []string
	for _, st := range []string{"attack", "defense"} {
		for _, s := range g.freeSlots(1) {
			out = append(out, "summon:0:"+string(rune('0'+s))+":"+st)
		}
	}
	slices.Sort(out)
	return out
}

func TestForeignSummonNotLegalOnFullOpponentField(t *testing.T) {
	g := setup(t)
	g.effects = &ownerFake{}
	g.hands[0] = []Card{thuyCard()}
	g.setField(1)
	for i := range g.fields[1] {
		g.fields[1][i] = unit(1, 1, StanceAttack, 1)
	}
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("a full opponent field leaves no legal summon, and never the own field")
	}
}

func TestForeignOwnFieldNeverReceivesIt(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{thuyCard()}
	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon {
			mustApply(t, g, 0, a.ID)
			if occupied(g, 0) != 0 || occupied(g, 1) != 1 {
				t.Fatalf("%s put it on %v / %v", a.ID, fieldIDs(g, 0), fieldIDs(g, 1))
			}
			return
		}
	}
	t.Fatal("no summon action")
}

func TestForeignDestroyGoesToOwnerAndOwnerDraws(t *testing.T) {
	g, f := foreignGame(t)
	g.destroy(1, 0)
	g.resolveQueued()
	if !inGrave(g, 0, "thuy") || inGrave(g, 1, "thuy") {
		t.Fatalf("graves %v / %v", g.discard[0], g.discard[1])
	}
	if len(g.hands[0]) != 1 || len(g.hands[1]) != 0 || !reflect.DeepEqual(f.left, []PlayerID{0}) {
		t.Fatalf("hands %d/%d left %v", len(g.hands[0]), len(g.hands[1]), f.left)
	}
}

func TestForeignBattleDestroyByControllersOwnAttack(t *testing.T) {
	g, _ := foreignGame(t)
	g.forceState(1, 4)
	g.setField(0, unit(9, 9, StanceAttack, 1))
	g.setField(1, &Unit{Card: thuyCard(), Stance: StanceAttack, SummonedTurn: 1, Foreign: true})
	g.forcePhase(PhaseBattle)
	mustApply(t, g, 1, "attack:0:0")
	if !inGrave(g, 0, "thuy") || inGrave(g, 1, "thuy") || len(g.hands[0]) != 1 {
		t.Fatalf("graves %v / %v hand0 %d", g.discard[0], g.discard[1], len(g.hands[0]))
	}
}

func TestForeignEffectDestroyAndWater(t *testing.T) {
	g, _ := foreignGame(t)
	g.destroyByEffect(1, 0)
	g.resolveQueued()
	if !inGrave(g, 0, "thuy") || len(g.hands[0]) != 1 {
		t.Fatal("effect destroy")
	}
	g, _ = foreignGame(t)
	g.raiseWater(5, Card{ID: "w", Name: "W"}, 0)
	g.resolveQueued()
	if g.fields[1][0] != nil || cardCount(g.hands[0], "thuy") != 1 || cardCount(g.hands[1], "thuy") != 0 || len(g.hands[0]) != 2 {
		t.Fatalf("water recall: hands %v / %v", g.hands[0], g.hands[1])
	}
}

func TestForeignSacrificeAsCostGoesToOwner(t *testing.T) {
	g, f := foreignGame(t)
	g.forceState(1, 4)
	g.setField(1, &Unit{Card: thuyCard(), Stance: StanceAttack, SummonedTurn: 1, Foreign: true})
	g.hands[1] = []Card{{ID: "big", Name: "Big", ATK: 5, DEF: 5, Cost: Cost{Sacrifice: 1}}}
	mustApply(t, g, 1, "summon:0:1:attack:0")
	g.resolveQueued()
	if !inGrave(g, 0, "thuy") || inGrave(g, 1, "thuy") || len(g.hands[0]) != 1 || !reflect.DeepEqual(f.left, []PlayerID{0}) {
		t.Fatalf("graves %v / %v hand0 %d left %v", g.discard[0], g.discard[1], len(g.hands[0]), f.left)
	}
}

func TestForeignRecallToHandAndDeck(t *testing.T) {
	g, _ := foreignGame(t)
	g.recall(1, 0, RecallHand)
	g.resolveQueued()
	if cardCount(g.hands[0], "thuy") != 1 || cardCount(g.hands[1], "thuy") != 0 || len(g.hands[0]) != 2 {
		t.Fatalf("hands %v / %v", g.hands[0], g.hands[1])
	}
	g, _ = foreignGame(t)
	before := len(g.decks[0])
	g.recall(1, 0, RecallDeck)
	g.resolveQueued()
	if cardCount(g.decks[0], "thuy") != 1 || cardCount(g.decks[1], "thuy") != 0 || len(g.decks[1]) != 5 {
		t.Fatalf("decks %d / %d", len(g.decks[0]), len(g.decks[1]))
	}
	// the owner drew one from the shuffled deck, so its size is the old one plus the card minus the draw
	if len(g.decks[0]) != before || len(g.hands[0]) != 1 {
		t.Fatalf("deck %d hand %d", len(g.decks[0]), len(g.hands[0]))
	}
}

func TestForeignReturnEventNamesOwner(t *testing.T) {
	g, _ := foreignGame(t)
	g.log = nil
	g.recall(1, 0, RecallHand)
	var ret *Event
	for i := range g.log {
		if g.log[i].Type == EvReturn {
			ret = &g.log[i]
		}
	}
	if ret == nil || ret.Player != 0 || ret.HandIdx == nil {
		t.Fatalf("return event %+v", ret)
	}
	if got := ViewEvents([]Event{*ret}, 1)[0]; got.HandIdx != nil {
		t.Fatal("the controller must not learn the insert index")
	}
}

// TestForeignLeaveEmptyDeckLoses: the leave draw from an empty deck loses the drawer (RUL-032).
func TestForeignLeaveEmptyDeckLoses(t *testing.T) {
	g, _ := foreignGame(t)
	g.decks[0] = nil
	g.destroy(1, 0)
	g.resolveQueued()
	if w, over := g.Winner(); !over || w != 1 || len(g.hands[0]) != 0 || !inGrave(g, 0, "thuy") {
		t.Fatalf("winner %v over %v hand %d", w, over, len(g.hands[0]))
	}
}

func TestForeignUndyingSaveIsNotALeave(t *testing.T) {
	g, f := foreignGame(t)
	g.forceState(1, 4)
	c := thuyCard()
	c.Undying = 1
	g.setField(1, &Unit{Card: c, Stance: StanceAttack, SummonedTurn: 1, Foreign: true})
	g.setField(0, unit(9, 9, StanceAttack, 1))
	fillDeck(g, 0, 5)
	g.forcePhase(PhaseBattle)
	mustApply(t, g, 1, "attack:0:0")
	g.resolveQueued()
	if g.fields[1][0] == nil || len(f.left) != 0 || len(g.hands[0]) != 0 {
		t.Fatalf("saved unit gone: left %v hand %d", f.left, len(g.hands[0]))
	}
}

func TestForeignCannotBeMerged(t *testing.T) {
	g, _ := foreignGame(t)
	g.setField(1, &Unit{Card: thuyCard(), Foreign: true}, unit(1, 1, StanceAttack, 1))
	if err := castAPI(g, hookChoice, TriggerCast).Merge(0, 1); err == nil {
		t.Fatal("merged a foreign unit")
	}
	// own units cannot take it as the top either: the call acts on the caster's field only
	g.setField(0, &Unit{Card: thuyCard(), Foreign: true}, unit(1, 1, StanceAttack, 1))
	if err := castAPI(g, hookChoice, TriggerCast).Merge(1, 0); err == nil {
		t.Fatal("a foreign unit became material")
	}
}

func TestOwnerTurnStartStealsRandomHandCard(t *testing.T) {
	steal := func() (*Game, *ownerFake, []Event) {
		g, f := foreignGame(t)
		g.hands[1] = []Card{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "c", Name: "C"}}
		evs := mustApply(t, g, 0, "end_turn") // seat 1's turn: the controller's, nothing is stolen
		if len(f.stolen) != 0 {
			t.Fatalf("controller's turn start stole %v", f.stolen)
		}
		evs = mustApply(t, g, 1, "end_turn") // seat 0's turn start
		return g, f, evs
	}
	g, f, evs := steal()
	if len(f.stolen) != 1 {
		t.Fatalf("stolen %v", f.stolen)
	}
	got := f.stolen[0]
	if len(g.hands[1]) < 3 || cardCount(g.hands[0], got) != 1 || cardCount(g.hands[1], got) != 0 {
		t.Fatalf("hands %v / %v", g.hands[0], g.hands[1])
	}
	var steals []Event
	for _, e := range evs {
		if e.Type == EvSteal {
			steals = append(steals, e)
		}
	}
	if len(steals) != 1 || steals[0].Player != 0 || steals[0].Card.ID != got || steals[0].Target.ID != "thuy" {
		t.Fatalf("steal events %+v", steals)
	}
	for _, viewer := range []PlayerID{0, 1} {
		v := ViewEvents(steals, viewer)[0]
		if v.Card == nil || v.Card.ID != got {
			t.Fatalf("seat %d does not see the stolen card", viewer)
		}
		if (viewer == 1) != (v.HandIdx == nil) {
			t.Fatalf("seat %d hand index %v", viewer, v.HandIdx)
		}
	}
	_, f2, _ := steal()
	if f2.stolen[0] != got {
		t.Fatalf("same seed, different steal: %s vs %s", got, f2.stolen[0])
	}
}

func TestOwnerTurnStartEmptyHandStealsNothing(t *testing.T) {
	g, f := foreignGame(t)
	mustApply(t, g, 0, "end_turn")
	g.hands[1] = nil
	g.fields[1][0].Foreign = true
	evs := mustApply(t, g, 1, "end_turn")
	if len(f.stolen) != 0 || slices.ContainsFunc(evs, func(e Event) bool { return e.Type == EvSteal }) {
		t.Fatalf("stole from an empty hand: %v", f.stolen)
	}
}

// TestForeignLeaveEventsCarryForeign: the destroy, sacrifice and return events of a foreign unit
// are marked so a client can route them to the owner's zones; a unit of the controller's own is not.
func TestForeignLeaveEventsCarryForeign(t *testing.T) {
	find := func(g *Game, typ EventType) *Event {
		for i := range g.log {
			if g.log[i].Type == typ {
				return &g.log[i]
			}
		}
		return nil
	}
	g, _ := foreignGame(t)
	g.destroy(1, 0)
	if e := find(g, EvDestroy); e == nil || !e.Foreign || e.Player != 1 {
		t.Fatalf("destroy %+v", e)
	}
	g, _ = foreignGame(t)
	g.sacrificeToGraveyard(1, 0)
	if e := find(g, EvSacrifice); e == nil || !e.Foreign || e.Player != 1 {
		t.Fatalf("sacrifice %+v", e)
	}
	for _, to := range []RecallTo{RecallHand, RecallDeck} {
		g, _ = foreignGame(t)
		g.recall(1, 0, to)
		if e := find(g, EvReturn); e == nil || !e.Foreign || e.Player != 0 {
			t.Fatalf("return to %s: %+v", to, e)
		}
	}
	g, _ = foreignGame(t)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.destroy(1, 0)
	if e := find(g, EvDestroy); e == nil || e.Foreign {
		t.Fatalf("an own unit's destroy is marked foreign: %+v", e)
	}
}
