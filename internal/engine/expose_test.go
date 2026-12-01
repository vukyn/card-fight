package engine

import (
	"testing"
)

// EFX-063: face-down cards shown to the opponent, through a unit with ExposesSets (live) or a
// summon trap's reveal_sets result (kept until the card leaves its zone).

func secretTrap() Card {
	return Card{ID: "secret", Name: "Secret", Type: CardTypeTrap, Effects: []Effect{{Trigger: TriggerAttacked, Text: "x"}}}
}

func exposer() *Unit {
	return &Unit{Card: Card{ID: "my_chau", Name: "My Chau", ATK: 1, DEF: 4, ExposesSets: true}, Stance: StanceDefense}
}

func oppSpell(g *Game, viewer PlayerID, z int) *SpellSlot {
	return g.View(viewer).Opponent.Spells[z]
}

func TestUnexposedSetStaysBlank(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: secretTrap(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	if s := oppSpell(g, 1, 0); s.Card.ID != "" || s.Exposed {
		t.Fatalf("opponent sees %+v", s)
	}
	for _, r := range (effectAPI{g: g, owner: 1}).SpellCards() {
		if r.ID != "" && r.FaceDown {
			t.Fatalf("spell_cards leaks %+v", r)
		}
	}
}

func TestExposerShowsOwnSetsLive(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: secretTrap(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	g.setField(0, exposer())
	s := oppSpell(g, 1, 0)
	if s.Card.ID != "secret" || !s.FaceDown || !s.Exposed {
		t.Fatalf("opponent sees %+v", s)
	}
	if own := g.View(0).Me.Spells[0]; !own.Exposed {
		t.Fatalf("own view %+v", own)
	}
	found := false
	for _, r := range (effectAPI{g: g, owner: 1}).SpellCards() {
		if r.Player == 0 && r.Zone == "0" {
			found = r.ID == "secret" && r.FaceDown
		}
	}
	if !found {
		t.Fatal("spell_cards does not name the exposed card")
	}
	// She leaves: the card hides again.
	g.setField(0)
	if s := oppSpell(g, 1, 0); s.Card.ID != "" || s.Exposed {
		t.Fatalf("still shown after she left: %+v", s)
	}
}

// The exposer exposes the side whose field holds it (its controller), not the other one.
func TestExposerOnOpponentFieldExposesThatSide(t *testing.T) {
	g := setup(t)
	g.spells[0][0] = &SpellSlot{Card: secretTrap(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	g.setField(1, exposer())
	if s := oppSpell(g, 1, 0); s.Card.ID != "" {
		t.Fatalf("side 0's set shown by side 1's exposer: %+v", s)
	}
}

// An expose event is logged once per stretch of visibility, at the end of Apply.
func TestExposeLoggedOncePerStretch(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{}
	g.spells[0][0] = &SpellSlot{Card: secretTrap(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	g.hands[0] = []Card{exposer().Card, {ID: "f", Name: "F", ATK: 1, DEF: 1}}
	evs := mustApply(t, g, 0, "summon:0:0:defense")
	if n := countType(evs, EvExpose); n != 1 {
		t.Fatalf("expose events %d: %+v", n, evs)
	}
	e := lastOf(evs, EvExpose)
	if e.Player != 0 || e.Card == nil || e.Card.ID != "secret" || e.Zone != "0" {
		t.Fatalf("expose %+v", e)
	}
	if v := ViewEvents(evs, 1); lastOf(v, EvExpose).Card.ID != "secret" {
		t.Fatal("the opponent's copy of expose is blanked")
	}
	// Another action logs nothing new.
	if n := countType(mustApply(t, g, 0, "to_battle"), EvExpose); n != 0 {
		t.Fatalf("logged again: %d", n)
	}
}

// A card set while exposed logs its own expose.
func TestSetWhileExposedLogsExpose(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{}
	g.setField(0, exposer())
	g.hands[0] = []Card{secretTrap()}
	evs := mustApply(t, g, 0, "set:0")
	if n := countType(evs, EvExpose); n != 1 {
		t.Fatalf("expose events %d", n)
	}
}

// reveal_sets: every face-down card of the summoner is Shown and stays shown.
func TestSummonTrapRevealSets(t *testing.T) {
	g, _ := summonTrapGame(t, true, SummonTrapRevealSets)
	g.spells[0][2] = &SpellSlot{Card: secretTrap(), EquipTo: -1, FaceDown: true, SetTurn: 2}
	apply(t, g, 0, "summon:0:1:attack")
	evs := apply(t, g, 1, "choose:trap:0")
	if n := countType(evs, EvExpose); n != 1 {
		t.Fatalf("expose events %d: %+v", n, evs)
	}
	if s := oppSpell(g, 1, 2); s.Card.ID != "secret" || !s.FaceDown || !s.Exposed {
		t.Fatalf("not shown: %+v", s)
	}
	// The card leaves its zone: a new set there is hidden.
	g.spells[0][2] = &SpellSlot{Card: secretTrap(), EquipTo: -1, FaceDown: true, SetTurn: 3}
	if s := oppSpell(g, 1, 2); s.Card.ID != "" {
		t.Fatalf("a new card inherited the reveal: %+v", s)
	}
}

func countType(evs []Event, t EventType) int {
	n := 0
	for _, e := range evs {
		if e.Type == t {
			n++
		}
	}
	return n
}

func lastOf(evs []Event, t EventType) Event {
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Type == t {
			return evs[i]
		}
	}
	return Event{}
}
