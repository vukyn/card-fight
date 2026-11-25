package engine

import (
	"reflect"
	"testing"
)

func matchCard(presence *Presence, match Presence) Card {
	return Card{ID: "pay", Name: "Pay", ATK: 5, DEF: 5, Cost: Cost{Sacrifice: 1, Presence: presence, SacrificeMatch: &match}}
}

func sacrificeSets(g *Game, p PlayerID) [][]int {
	var out [][]int
	seen := map[string]bool{}
	for _, a := range g.summonActions(p) {
		key := joinSlots(a.Sacrifice)
		if !seen[key] {
			seen[key] = true
			out = append(out, a.Sacrifice)
		}
	}
	return out
}

func TestSacrificeMatchOnlyMatchingSets(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{matchCard(nil, Presence{Contains: "Goblin"})}
	g.setField(0, namedUnit("Goblin Scout"), namedUnit("Slime"), namedUnit("Goblin Warrior"))
	want := [][]int{{0}, {2}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeMatchNoneOnField(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{matchCard(nil, Presence{Contains: "Goblin"})}
	g.setField(0, namedUnit("Slime"))
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("summons %v, want none", got)
	}
}

func TestSacrificeMatchTokens(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{matchCard(nil, Presence{Contains: "Goblin"})}
	tok := namedUnit("Goblin con")
	tok.Card.Token = true
	g.setField(0, tok, namedUnit("Slime"))
	want := [][]int{{0}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

func TestSacrificeMatchWithPresence(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{matchCard(&Presence{Contains: "Goblin"}, Presence{Contains: "Goblin"})}
	g.setField(0, namedUnit("Goblin Scout"), namedUnit("Goblin Warrior"))
	want := [][]int{{0}, {1}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
	g.setField(0, namedUnit("Goblin Scout"), nil)
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("lone goblin: %v, want none", got)
	}
}
