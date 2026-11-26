package engine

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func presenceCard(sacrifice int, p Presence) Card {
	return Card{ID: "king", Name: "King", ATK: 8, DEF: 6, Cost: Cost{Sacrifice: sacrifice, Presence: &p}}
}

func namedUnit(name string) *Unit {
	u := unit(1, 1, StanceDefense, 1)
	u.Card.Name = name
	return u
}

func TestPresenceMatches(t *testing.T) {
	if (Presence{Name: "Goblin"}).Matches(Card{Name: "Goblin Queen"}) {
		t.Fatal("name matched a longer name")
	}
	if !(Presence{Contains: "Goblin"}).Matches(Card{Name: "Goblin Queen"}) {
		t.Fatal("contains did not match")
	}
	if (Presence{Name: "Goblin Queen"}).Matches(Card{Name: "goblin queen"}) {
		t.Fatal("name is case-sensitive")
	}
}

func TestPresenceGatesSummon(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{presenceCard(0, Presence{Name: "Goblin Queen"})}
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("empty field: %v", got)
	}
	g.setField(1, namedUnit("Goblin Queen"))
	if got := summonIDs(g, 0); len(got) != 0 {
		t.Fatalf("queen on opponent field: %v", got)
	}
	g.setField(0, namedUnit("Goblin Queen"))
	want := []string{
		"summon:0:1:attack", "summon:0:1:defense", "summon:0:2:attack", "summon:0:2:defense",
	}
	if got := summonIDs(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("summons %v, want %v", got, want)
	}
}

func TestPresenceTokenCounts(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{presenceCard(0, Presence{Name: "Goblin Queen"})}
	u := namedUnit("Goblin Queen")
	u.Card.Token = true
	g.setField(0, u)
	if len(summonIDs(g, 0)) == 0 {
		t.Fatal("token did not satisfy presence")
	}
}

func TestPresenceWithSacrifice(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{presenceCard(1, Presence{Name: "Goblin Queen"})}
	g.setField(0, namedUnit("Goblin Queen"), namedUnit("Other"))
	var sawOther bool
	for _, a := range g.LegalActions(0) {
		if a.Type != ActSummon {
			continue
		}
		for _, s := range a.Sacrifice {
			if s == 0 {
				t.Fatalf("%s sacrifices the only match", a.ID)
			}
		}
		if reflect.DeepEqual(a.Sacrifice, []int{1}) {
			sawOther = true
		}
	}
	if !sawOther {
		t.Fatalf("no sacrifice of slot 1 in %v", summonIDs(g, 0))
	}
	g.setField(0, namedUnit("Goblin Queen"), namedUnit("Goblin Queen"))
	found := false
	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon && reflect.DeepEqual(a.Sacrifice, []int{0}) {
			found = true
		}
	}
	if !found {
		t.Fatalf("two queens: no sacrifice of slot 0 in %v", summonIDs(g, 0))
	}
}

func TestPresenceOtherCardsUnaffected(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{presenceCard(0, Presence{Contains: "Goblin"}), {ID: "free", Name: "Free"}}
	ids := summonIDs(g, 0)
	if len(ids) == 0 {
		t.Fatal("free card has no summons")
	}
	for _, id := range ids {
		if !strings.HasPrefix(id, "summon:1:") {
			t.Fatalf("gated card listed: %s", id)
		}
	}
}

func TestPresenceFullFieldSacrifice(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{presenceCard(1, Presence{Name: "Goblin Queen"})}
	g.setField(0, namedUnit("Goblin Queen"), namedUnit("Other"), namedUnit("Another"))
	var sets [][]int
	for _, a := range g.LegalActions(0) {
		if a.Type != ActSummon {
			continue
		}
		for _, s := range a.Sacrifice {
			if s == 0 {
				t.Fatalf("%s sacrifices the match", a.ID)
			}
		}
		if a.FieldIdx != a.Sacrifice[0] {
			t.Fatalf("%s: new card not on the freed slot", a.ID)
		}
		sets = append(sets, a.Sacrifice)
	}
	want := map[string]bool{"[1]": true, "[2]": true}
	if len(sets) == 0 {
		t.Fatal("no summons listed")
	}
	for _, s := range sets {
		delete(want, fmt.Sprint(s))
		if fmt.Sprint(s) != "[1]" && fmt.Sprint(s) != "[2]" {
			t.Fatalf("unexpected set %v", s)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing sets %v", want)
	}
}

func TestApplyRejectsUnmetPresence(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{presenceCard(0, Presence{Name: "Goblin Queen"})}
	g.setField(0, namedUnit("Other"))
	if _, err := g.Apply(0, "summon:0:1:attack"); err == nil {
		t.Fatal("summon without the required monster was accepted")
	}
	if len(g.hands[0]) != 1 {
		t.Fatal("card left the hand")
	}
}

func TestPresenceFactionMatches(t *testing.T) {
	pr := Presence{Faction: "goblin"}
	if !pr.Matches(Card{Name: "Anything", Faction: "goblin"}) {
		t.Fatal("faction card did not match")
	}
	if pr.Matches(Card{Name: "Goblin x", Token: true, Faction: "goblin"}) || pr.Matches(Card{Name: "Goblin x", Token: true}) {
		t.Fatal("a token matched a faction")
	}
	if pr.Matches(Card{Name: "Goblin Fake", Faction: "forest"}) || pr.Matches(Card{Name: "Goblin Fake"}) {
		t.Fatal("other or no faction matched")
	}
}

func factionUnit(name, faction string, token bool) *Unit {
	u := namedUnit(name)
	u.Card.Faction, u.Card.Token = faction, token
	return u
}

// TestSacrificeMatchFaction: a faction sacrifice_match lists a faction member, never a
// monster of another faction or a token, whatever its name says.
func TestSacrificeMatchFaction(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{matchCard(nil, Presence{Faction: "goblin"})}
	g.setField(0, factionUnit("Goblin Scout", "goblin", false), factionUnit("Slime", "forest", false), factionUnit("Goblin con", "", true))
	want := [][]int{{0}}
	if got := sacrificeSets(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("sets %v, want %v", got, want)
	}
}

// TestCountOwnFieldFaction: the field count by faction skips other factions and tokens, and
// honours excludeSelf.
func TestCountOwnFieldFaction(t *testing.T) {
	g := auraGame(t, &kingFake{}, nil, []*Unit{
		factionUnit("King", "goblin", false), factionUnit("Goblin Scout", "goblin", false),
		factionUnit("Goblin Warrior", "goblin", false),
	})
	g.setField(human, factionUnit("King", "goblin", false), factionUnit("Goblin Scout", "goblin", false),
		factionUnit("Warrior", "goblin", false), factionUnit("Slime", "forest", false))
	api := effectAPI{g: g, hook: hookField, owner: human, slot: 0}
	if got := api.CountOwnField(Presence{Faction: "goblin"}, true); got != 2 {
		t.Fatalf("count excluding self %d, want 2", got)
	}
	if got := api.CountOwnField(Presence{Faction: "goblin"}, false); got != 3 {
		t.Fatalf("count including self %d, want 3", got)
	}
}

// TestHandCardsFaction: Queen's soldiers from King, Scout, Warrior, Slime are Scout, Warrior.
func TestHandCardsFaction(t *testing.T) {
	g := newDefault(t, 1)
	g.hands[human] = []Card{
		{ID: "goblin_king", Name: "Goblin King", Faction: "goblin"},
		{ID: "goblin_scout", Name: "Goblin Scout", Faction: "goblin"},
		{ID: "goblin_warrior", Name: "Goblin Warrior", Faction: "goblin"},
		{ID: "slime", Name: "Slime", Faction: "forest"},
	}
	api := effectAPI{g: g, hook: hookChoice, owner: human, private: true, slot: -1}
	got := api.HandCards(Presence{Faction: "goblin"}, []string{"Goblin King", "Goblin Queen"})
	if len(got) != 2 || got[0].ID != "goblin_scout" || got[1].ID != "goblin_warrior" {
		t.Fatalf("soldiers %+v", got)
	}
}
