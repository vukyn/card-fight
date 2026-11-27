package engine

import (
	"reflect"
	"testing"
)

// sanctuary is an environment that makes the owner's dragon_egg weigh 2 toward a Hiến tế cost.
func sanctuary() *Card {
	return &Card{ID: "sanctuary", Name: "Sanctuary", Type: CardTypeSpell, Spell: SpellEnvironment,
		Environment: EnvStats{ATK: 1, Faction: "dragon", SacrificeWeight: SacrificeWeight{ID: "dragon_egg", Weight: 2}}}
}

func eggUnit() *Unit {
	u := namedUnit("Dragon Egg")
	u.Card.ID = "dragon_egg"
	return u
}

func heavyCard(n int) Card {
	return Card{ID: "big", Name: "Big", ATK: 9, DEF: 9, Cost: Cost{Sacrifice: n}}
}

func TestSacrificeWeightEggPaysTwo(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	g.hands[0] = []Card{heavyCard(2)}
	g.setField(0, namedUnit("A"), eggUnit(), namedUnit("B"))
	// Minimal sets only, by size then lexicographic: the Egg alone, then the two others.
	want := [][]int{{1}, {0, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeWeightOverpaysCostOne(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	g.hands[0] = []Card{heavyCard(1)}
	g.setField(0, namedUnit("A"), eggUnit())
	want := [][]int{{0}, {1}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeWeightCostThree(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	g.hands[0] = []Card{heavyCard(3)}
	g.setField(0, eggUnit(), namedUnit("A"), eggUnit())
	// {0,2} pays 4 with no spare unit (dropping either Egg leaves 2); {0,1,2} has a spare one.
	want := [][]int{{0, 1}, {0, 2}, {1, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeWeightOnlyOwnEnvironment(t *testing.T) {
	g := setup(t)
	g.envs[1] = sanctuary()
	g.hands[0] = []Card{heavyCard(2)}
	g.setField(0, eggUnit(), namedUnit("A"))
	want := [][]int{{0, 1}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeWeightNotWithoutEnvironment(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{heavyCard(2)}
	g.setField(0, eggUnit())
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("summons %v, want none", got)
	}
}

func TestSacrificeWeightTokenNamedLikeEggWeighsOne(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	g.hands[0] = []Card{heavyCard(2)}
	tok := eggUnit()
	tok.Card.Token = true
	g.setField(0, tok)
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("summons %v, want none", got)
	}
}

func TestSacrificeWeightRespectsMatch(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	c := heavyCard(2)
	c.Cost.SacrificeMatch = &Presence{Contains: "Goblin"}
	g.hands[0] = []Card{c}
	g.setField(0, eggUnit(), namedUnit("Goblin A"))
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("summons %v, want none: the Egg does not match the filter", got)
	}
}

func TestSacrificeWeightSummonApplies(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	g.hands[0] = []Card{heavyCard(2)}
	g.setField(0, namedUnit("A"), eggUnit())
	if _, err := g.Apply(0, "summon:0:1:attack:1"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if u := g.fields[0][1]; u == nil || u.Card.ID != "big" {
		t.Fatalf("slot 1 = %+v, want big", u)
	}
	if u := g.fields[0][0]; u == nil || u.Card.Name != "A" {
		t.Fatalf("slot 0 = %+v, want A kept", u)
	}
}
