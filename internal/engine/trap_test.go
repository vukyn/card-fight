package engine

import (
	"fmt"
	"reflect"
	"testing"
)

func trapCard() Card {
	return Card{ID: "snare", Name: "Snare", Type: CardTypeTrap, Printing: "normal", Faction: "forest", Text: "secret"}
}

func hasSet(g *Game, p PlayerID, h int) bool {
	return hasActionID(g, p, fmt.Sprintf("set:%d", h))
}

func TestSetLegalOnlyInMain(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{trapCard(), swordCard(), {ID: "m", Name: "M", ATK: 1, DEF: 1}}
	for _, ph := range []Phase{PhaseMain1, PhaseMain2} {
		g.forcePhase(ph)
		if !hasSet(g, 0, 0) {
			t.Fatalf("set not legal in %s", ph)
		}
		if hasSet(g, 0, 1) || hasSet(g, 0, 2) {
			t.Fatalf("set listed for a spell or monster in %s", ph)
		}
	}
	for _, ph := range []Phase{PhaseBattle, PhaseEnd} {
		g.forcePhase(ph)
		if hasSet(g, 0, 0) {
			t.Fatalf("set legal in %s", ph)
		}
	}
	g.forcePhase(PhaseMain1)
	g.hands[1] = []Card{trapCard()}
	if hasSet(g, 1, 0) {
		t.Fatal("set legal for the non-actor")
	}
	if got := g.setActions(1); len(got) == 0 {
		// setActions itself is owner-agnostic; the actor gate lives in LegalActions.
		t.Fatal("setActions should list the hand trap")
	}
	g.QueueOfferForTest(0, Card{ID: "x"})
	if hasSet(g, 0, 0) || len(g.setActions(0)) != 0 {
		t.Fatal("set legal while a decision is queued")
	}
	g.offers = nil
	for z := range g.spells[0] {
		g.spells[0][z] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	}
	if hasSet(g, 0, 0) {
		t.Fatal("set legal with every zone full")
	}
}

func TestSetTakesLowestFreeZone(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	g.spells[0][2] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	g.hands[0] = []Card{trapCard(), {ID: "m", Name: "M"}}
	evs, err := g.Apply(0, "set:0")
	if err != nil {
		t.Fatal(err)
	}
	s := g.spells[0][1]
	if s == nil || !s.FaceDown || s.SetTurn != g.turn || s.EquipTo != -1 || s.Card.ID != "snare" {
		t.Fatalf("slot 1 = %+v", s)
	}
	if len(g.hands[0]) != 1 {
		t.Fatalf("hand %d", len(g.hands[0]))
	}
	var found bool
	for _, e := range evs {
		if e.Type == EvSet {
			found = true
			if e.Player != 0 || e.Card == nil || e.Card.ID != "snare" || e.Zone != "1" {
				t.Fatalf("set event %+v", e)
			}
		}
	}
	if !found {
		t.Fatal("no set event")
	}
}

func TestFaceDownHiddenFromOpponent(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{trapCard()}
	evs, err := g.Apply(0, "set:0")
	if err != nil {
		t.Fatal(err)
	}
	own := g.View(0).Me.Spells[0]
	if own == nil || !own.FaceDown || own.Card.ID != "snare" {
		t.Fatalf("owner view %+v", own)
	}
	opp := g.View(1).Opponent.Spells[0]
	if opp == nil || !opp.FaceDown || !reflect.DeepEqual(opp.Card, Card{Type: CardTypeTrap}) {
		t.Fatalf("opponent view %+v", opp)
	}
	var ownEv, oppEv *Event
	for _, e := range ViewEvents(evs, 0) {
		if e.Type == EvSet {
			e := e
			ownEv = &e
		}
	}
	for _, e := range ViewEvents(evs, 1) {
		if e.Type == EvSet {
			e := e
			oppEv = &e
		}
	}
	if ownEv == nil || ownEv.Card == nil || ownEv.Card.ID != "snare" {
		t.Fatalf("owner event %+v", ownEv)
	}
	if oppEv == nil || oppEv.Card == nil || !reflect.DeepEqual(*oppEv.Card, Card{Type: CardTypeTrap}) || oppEv.Zone != "0" {
		t.Fatalf("opponent event %+v", oppEv)
	}
	// The real game state and log keep the real card.
	if g.spells[0][0].Card.ID != "snare" {
		t.Fatal("view blanking changed the game")
	}
}

func TestSpellCardsBlankFaceDown(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	g.spells[1][1] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	g.spells[1][0] = &SpellSlot{Card: swordCard(), EquipTo: -1}
	refs := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}.SpellCards()
	if len(refs) != 3 {
		t.Fatalf("refs %+v", refs)
	}
	for _, r := range refs {
		down := (r.Player == 0 && r.Zone == "0") || (r.Player == 1 && r.Zone == "1")
		if down && (r.ID != "" || r.Name != "" || !r.FaceDown) {
			t.Fatalf("face-down ref %+v", r)
		}
		if !down && (r.ID != "iron_sword" || r.Name != "Iron Sword" || r.FaceDown) {
			t.Fatalf("spell ref %+v", r)
		}
	}
}

func TestDestroyFaceDownRevealsInDestroyEvent(t *testing.T) {
	g := setup(t)
	g.spells[1][0] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	start := len(g.log)
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := api.DestroySpell(1, "0"); err != nil {
		t.Fatal(err)
	}
	var ev *Event
	for _, e := range g.log[start:] {
		if e.Type == EvDestroy {
			e := e
			ev = &e
		}
	}
	if ev == nil || ev.Card == nil || ev.Card.ID != "snare" || ev.Zone != "0" {
		t.Fatalf("destroy event %+v", ev)
	}
	if g.spells[1][0] != nil || len(g.discard[1]) != 1 || g.discard[1][0].ID != "snare" {
		t.Fatalf("spells %v discard %v", g.spells[1], g.discard[1])
	}
	// The destroy event is public: the other seat sees the real card too.
	for _, e := range ViewEvents(g.log[start:], 0) {
		if e.Type == EvDestroy && (e.Card == nil || e.Card.ID != "snare") {
			t.Fatal("destroy event blanked")
		}
	}
}

func TestTrapUntouchedByLeaveField(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.spells[0][0] = &SpellSlot{Card: trapCard(), EquipTo: -1, FaceDown: true}
	g.equipOn(0, 1, 0, swordCard())
	g.leaveField(0, 0, func() {})
	if g.spells[0][0] == nil || !g.spells[0][0].FaceDown {
		t.Fatal("set trap moved when a monster left")
	}
	if g.spells[0][1] != nil {
		t.Fatal("equip stayed")
	}
}
