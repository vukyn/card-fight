package engine

import (
	"slices"
	"testing"
)

// EFX-057: a token with Hatch gains an egg at its owner's turn start and hatches at At.
func eggSac() *Unit {
	child := Card{ID: "child_token", Name: "Child", ATK: 1, DEF: 1, Token: true}
	return &Unit{Card: Card{ID: "egg_token", Name: "Egg", DEF: 3, Token: true, Hatch: &Hatch{At: 2, Count: 2, Into: child}}, Stance: StanceDefense}
}

func TestHatchCountsThenHatches(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{}
	g.setField(1, eggSac())
	mustApply(t, g, 0, "end_turn") // seat 1's turn start: egg 1
	if u := g.fields[1][0]; u == nil || u.Counters["egg"] != 1 {
		t.Fatalf("after one turn start: %+v", u)
	}
	mustApply(t, g, 1, "end_turn")
	evs := mustApply(t, g, 0, "end_turn") // seat 1's second turn start: hatches
	if n := countType(evs, EvHatch); n != 1 {
		t.Fatalf("hatch events %d: %+v", n, evs)
	}
	if g.fields[1][0] != nil && g.fields[1][0].Card.ID == "egg_token" {
		t.Fatal("the egg is still on the field")
	}
	// The owner places the two children through the engine's placement steps.
	for i := 0; i < 2; i++ {
		d := g.decision
		if d == nil || d.Window != placeWindow || d.Decider != 1 || d.Card.ID != "child_token" {
			t.Fatalf("placement %d: %+v", i, d)
		}
		opt := d.Options[0].ID
		mustApply(t, g, 1, "choose:"+opt)
		if d := g.decision; d != nil && d.Window == placeWindow && slices.ContainsFunc(d.Options, func(o ChoiceOption) bool { return o.ID == "defense" }) {
			mustApply(t, g, 1, "choose:defense")
		}
	}
	n := 0
	for _, u := range g.fields[1] {
		if u != nil && u.Card.ID == "child_token" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("children %d, field %+v", n, g.fields[1])
	}
}

// The opponent's turn start does not count an egg.
func TestHatchOnlyOwnTurnStart(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{}
	g.setField(0, eggSac())
	mustApply(t, g, 0, "end_turn")
	if u := g.fields[0][0]; u.Counters["egg"] != 0 {
		t.Fatalf("egg counted at the opponent's turn start: %+v", u.Counters)
	}
}

// EFX-067: a deflecting unit, once per turn, lets its owner move the attack to another own unit.
func deflector() *Unit {
	return &Unit{Card: Card{ID: "cuoi", Name: "Cuoi", ATK: 4, DEF: 2, Deflect: true}, Stance: StanceAttack}
}

func deflectGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	g.effects = &hookFake{}
	g.setField(0, &Unit{Card: Card{ID: "brute", Name: "Brute", ATK: 9, DEF: 9}, Stance: StanceAttack}, &Unit{Card: Card{ID: "brute2", Name: "Brute2", ATK: 9, DEF: 9}, Stance: StanceAttack})
	g.setField(1, deflector(), &Unit{Card: Card{ID: "wall", Name: "Wall", ATK: 0, DEF: 9}, Stance: StanceDefense})
	g.forcePhase(PhaseBattle)
	return g
}

func TestDeflectMovesAttack(t *testing.T) {
	g := deflectGame(t)
	mustApply(t, g, 0, "attack:0:0")
	d := g.decision
	if d == nil || d.Window != deflectWindow || d.Decider != 1 || d.Private || d.Card.ID != "cuoi" {
		t.Fatalf("decision %+v", d)
	}
	if want := []string{"slot:1", "skip"}; !slices.Equal(optionIDs(d), want) {
		t.Fatalf("options %v, want %v", optionIDs(d), want)
	}
	mustApply(t, g, 1, "choose:slot:1")
	if g.fields[1][0] == nil || g.fields[1][0].Card.ID != "cuoi" {
		t.Fatal("Cuoi was hit")
	}
	if g.hp[1] != 30 || g.fields[1][1] != nil && g.fields[1][1].Card.ID != "wall" {
		t.Fatalf("hp %v field %+v", g.hp, g.fields[1])
	}
	// Once per turn: the second attack on Cuoi opens nothing.
	evs := mustApply(t, g, 0, "attack:1:0")
	if g.decision != nil || countType(evs, EvAttack) != 1 {
		t.Fatalf("asked again: %+v", g.decision)
	}
}

func TestDeflectSkipUsesTheTurn(t *testing.T) {
	g := deflectGame(t)
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 1, "choose:skip")
	if g.fields[1][0] != nil {
		t.Fatalf("Cuoi survived a 9-ATK hit: %+v", g.fields[1][0])
	}
}

// No other own unit: nothing opens.
func TestDeflectAloneOpensNothing(t *testing.T) {
	g := deflectGame(t)
	g.setField(1, deflector())
	mustApply(t, g, 0, "attack:0:0")
	if g.decision != nil {
		t.Fatalf("opened alone: %+v", g.decision)
	}
}
