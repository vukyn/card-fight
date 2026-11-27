package engine

import (
	"errors"
	"reflect"
	"testing"
)

// commander costs one "Elite Swordsman" and one "Dark Knight" (RUL-016).
func commander() Card {
	return Card{ID: "commander", Name: "Commander", ATK: 9, DEF: 8, NoSpecialSummon: true,
		Cost: Cost{Sacrifice: 2, SacrificeAll: &[]Presence{{Name: "Elite Swordsman"}, {Name: "Dark Knight"}}}}
}

func TestSacrificeAllOnlyNamedPairs(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{commander()}
	g.setField(0, namedUnit("Dark Knight"), namedUnit("Squire"), namedUnit("Elite Swordsman"))
	want := [][]int{{0, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeAllNeedsDistinctUnits(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{commander()}
	g.setField(0, namedUnit("Elite Swordsman"), namedUnit("Elite Swordsman"))
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("summons %v, want none: no Dark Knight", got)
	}
}

func TestSacrificeAllEveryMatchingPair(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{commander()}
	g.setField(0, namedUnit("Elite Swordsman"), namedUnit("Dark Knight"), namedUnit("Dark Knight"))
	want := [][]int{{0, 1}, {0, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeAllOverlappingRequirements(t *testing.T) {
	// One unit could fill either requirement: the set is legal only if both get a distinct unit.
	g := setup(t)
	c := commander()
	c.Cost.SacrificeAll = &[]Presence{{Contains: "Knight"}, {Name: "Dark Knight"}}
	g.hands[0] = []Card{c}
	g.setField(0, namedUnit("Dark Knight"), namedUnit("Squire"), namedUnit("Holy Knight"))
	want := [][]int{{0, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeAllIgnoresWeights(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	c := commander()
	c.Cost.SacrificeAll = &[]Presence{{Name: "Dragon Egg"}, {Name: "Dark Knight"}}
	g.hands[0] = []Card{c}
	g.setField(0, eggUnit(), namedUnit("Dark Knight"))
	want := [][]int{{0, 1}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v: a weighted Egg still fills one requirement", got, want)
	}
}

func TestSacrificeAllSummonApplies(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{commander()}
	g.setField(0, namedUnit("Elite Swordsman"), namedUnit("Dark Knight"))
	if _, err := g.Apply(0, "summon:0:1:attack:0,1"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if u := g.fields[0][1]; u == nil || u.Card.ID != "commander" {
		t.Fatalf("slot 1 = %+v, want commander", u)
	}
	if g.fields[0][0] != nil {
		t.Fatal("slot 0 not emptied by the sacrifice")
	}
}

func TestNoSpecialSummonRefusedBySummonCard(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{commander()}
	g.setField(0)
	a := effectAPI{g: g, hook: hookChoice, owner: 0}
	err := a.SummonCard(ZoneHand, "commander", 0, StanceAttack)
	if !errors.Is(err, ErrBadSummon) {
		t.Fatalf("err = %v, want ErrBadSummon", err)
	}
	if g.fields[0][0] != nil || len(g.hands[0]) != 1 {
		t.Fatal("a no-special card moved")
	}
}
