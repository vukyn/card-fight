package engine

import (
	"reflect"
	"testing"
)

// weightedCard costs Hiến tế n, and an own monster that match picks counts w toward it (RUL-019).
func weightedCard(n int, match Presence, w int) Card {
	return Card{ID: "lord", Name: "Lord", ATK: 8, DEF: 7, Cost: Cost{Sacrifice: n, SacrificeWeight: &MatchWeight{Match: match, Weight: w}}}
}

func TestCardWeightMatchingUnitPaysAlone(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{weightedCard(2, Presence{Faction: "lac_hong"}, 2)}
	g.setField(0, namedUnit("A"), factionUnit("Lac", "lac_hong", false), namedUnit("B"))
	// The matching unit alone, then the two others; a matching + non-matching pair has a spare.
	want := [][]int{{1}, {0, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestCardWeightTwoNonMatchingPay(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{weightedCard(2, Presence{Faction: "lac_hong"}, 2)}
	g.setField(0, namedUnit("A"), factionUnit("G", "goblin", false))
	want := [][]int{{0, 1}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestCardWeightMixedPairNotListed(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{weightedCard(2, Presence{Faction: "lac_hong"}, 2)}
	g.setField(0, factionUnit("Lac", "lac_hong", false), namedUnit("A"))
	want := [][]int{{0}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestCardWeightOnlyForThatCard(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{heavyCard(2)}
	g.setField(0, factionUnit("Lac", "lac_hong", false))
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("summons %v, want none: another card's weight never applies", got)
	}
}

func TestCardWeightNeverForToken(t *testing.T) {
	for name, match := range map[string]Presence{
		"name":     {Name: "Lac"},
		"contains": {Contains: "La"},
		"faction":  {Faction: "lac_hong"},
	} {
		t.Run(name, func(t *testing.T) {
			g := setup(t)
			g.hands[0] = []Card{weightedCard(2, match, 2)}
			tok := factionUnit("Lac", "lac_hong", true)
			g.setField(0, tok)
			if got := summonIDs(g, 0); len(got) != 0 {
				t.Fatalf("summons %v, want none: a token counts 1", got)
			}
		})
	}
}

func TestCardWeightAndEnvironmentTakeMax(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary() // the Egg weighs 2
	g.hands[0] = []Card{weightedCard(3, Presence{Name: "Dragon Egg"}, 3)}
	g.setField(0, eggUnit(), namedUnit("A"))
	want := [][]int{{0}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}

	// Max, not a product: 2 and 2 make 2, so the Egg alone is short of 3.
	g.hands[0] = []Card{weightedCard(3, Presence{Name: "Dragon Egg"}, 2)}
	want = [][]int{{0, 1}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestCardWeightEnvironmentStillAppliesWhenNoMatch(t *testing.T) {
	g := setup(t)
	g.envs[0] = sanctuary()
	g.hands[0] = []Card{weightedCard(2, Presence{Faction: "lac_hong"}, 2)}
	g.setField(0, eggUnit(), namedUnit("A"))
	want := [][]int{{0}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestCardWeightKeepsPresenceRule(t *testing.T) {
	g := setup(t)
	c := weightedCard(2, Presence{Faction: "lac_hong"}, 2)
	c.Cost.Presence = &Presence{Faction: "lac_hong"}
	g.hands[0] = []Card{c}
	g.setField(0, namedUnit("A"), factionUnit("Lac", "lac_hong", false), namedUnit("B"))
	// The only matching monster must stay, so it cannot pay alone.
	want := [][]int{{0, 2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestCardWeightSummonApplies(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{weightedCard(2, Presence{Faction: "lac_hong"}, 2)}
	g.setField(0, namedUnit("A"), factionUnit("Lac", "lac_hong", false))
	if _, err := g.Apply(0, "summon:0:1:attack:1"); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if u := g.fields[0][1]; u == nil || u.Card.ID != "lord" {
		t.Fatalf("slot 1 = %+v, want lord", u)
	}
	if u := g.fields[0][0]; u == nil || u.Card.Name != "A" {
		t.Fatalf("slot 0 = %+v, want A kept", u)
	}
}
