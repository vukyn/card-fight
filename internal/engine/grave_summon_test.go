package engine

import (
	"errors"
	"slices"
	"testing"
)

// TestSummonCardFromGraveTakesOldest: with two Squires in the owner's discard, the oldest one
// (lowest index) leaves for the field, the summon event says from "grave", nothing is
// shuffled, and the rest of the discard keeps its order.
func TestSummonCardFromGraveTakesOldest(t *testing.T) {
	g := setup(t)
	oldest := Card{ID: "squire", Name: "Squire", ATK: 1}
	newest := Card{ID: "squire", Name: "Squire", ATK: 2}
	other := Card{ID: "a", Name: "A"}
	g.discard[human] = []Card{other, oldest, newest}
	deck := slices.Clone(g.decks[human])
	before := len(g.log)
	if err := choiceAPI(g, human).SummonCard(ZoneGrave, "squire", 0, StanceDefense); err != nil {
		t.Fatal(err)
	}
	u := g.fields[human][0]
	if u == nil || u.Card.ID != oldest.ID || u.Card.ATK != oldest.ATK || u.Stance != StanceDefense {
		t.Fatalf("slot 0 %+v, want the oldest squire in defense", u)
	}
	if got := g.discard[human]; len(got) != 2 || got[0].ID != other.ID || got[1].ATK != newest.ATK {
		t.Fatalf("discard %v, want [a, newest squire]", ids(got))
	}
	if len(g.log) != before+1 {
		t.Fatalf("%d new events, want only the summon", len(g.log)-before)
	}
	if e := g.log[before]; e.Type != EvSummon || e.From != "grave" {
		t.Fatalf("event %+v, want summon from grave", e)
	}
	if !slices.Equal(ids(g.decks[human]), ids(deck)) {
		t.Fatal("a graveyard take changed the deck")
	}
}

// TestHasCardGraveOnlyInPrivateChoice: the graveyard answers like the hand and the deck, only
// while a private decision is asked or answered, and only for the owner's own discard.
func TestHasCardGraveOnlyInPrivateChoice(t *testing.T) {
	g := setup(t)
	g.discard[human] = []Card{{ID: "squire", Name: "Squire"}}
	for _, c := range []struct {
		name    string
		hook    hookKind
		private bool
		want    bool
	}{
		{"private options", hookOptions, true, true},
		{"private choice", hookChoice, true, true},
		{"public options", hookOptions, false, false},
		{"public choice", hookChoice, false, false},
		{"activate", hookActivate, true, false},
		{"destroyed", hookDestroyed, true, false},
		{"field", hookField, true, false},
	} {
		api := effectAPI{g: g, hook: c.hook, owner: human, slot: -1, private: c.private}
		if got := api.HasCard(ZoneGrave, "squire"); got != c.want {
			t.Errorf("%s: HasCard(grave) = %v, want %v", c.name, got, c.want)
		}
	}
	api := effectAPI{g: g, hook: hookChoice, owner: agent, slot: -1, private: true}
	if api.HasCard(ZoneGrave, "squire") {
		t.Fatal("HasCard saw the opponent's graveyard")
	}
}

// TestSummonCardGraveMissingErrors: no such card in the owner's discard is a refused summon
// that moves nothing; the opponent's discard is never read.
func TestSummonCardGraveMissingErrors(t *testing.T) {
	g := setup(t)
	g.discard[agent] = []Card{{ID: "squire", Name: "Squire"}}
	g.discard[human] = []Card{{ID: "a", Name: "A"}}
	before := len(g.log)
	err := choiceAPI(g, human).SummonCard(ZoneGrave, "squire", 0, StanceAttack)
	if !errors.Is(err, ErrBadSummon) {
		t.Fatalf("err %v, want ErrBadSummon", err)
	}
	if len(g.discard[human]) != 1 || len(g.discard[agent]) != 1 || occupied(g, human) != 0 || len(g.log) != before {
		t.Fatalf("a refused summon moved something: discard %v / %v, field %d, %d events",
			ids(g.discard[human]), ids(g.discard[agent]), occupied(g, human), len(g.log)-before)
	}
}

// TestSummonCardGraveKeepsActivatedMarks: Dưới mộ marks are kept by graveyard index, so a take
// from the graveyard moves each mark with its card: a card already activated this turn stays
// used, the taken card's mark goes, and no other card becomes used.
func TestSummonCardGraveKeepsActivatedMarks(t *testing.T) {
	g := setup(t)
	g.discard[human] = []Card{{ID: "a"}, {ID: "squire"}, {ID: "b"}, {ID: "c"}}
	g.graveUsed[human] = map[int]bool{0: true, 1: true, 3: true}
	if err := choiceAPI(g, human).SummonCard(ZoneGrave, "squire", 0, StanceAttack); err != nil {
		t.Fatal(err)
	}
	want := map[int]bool{0: true, 2: true} // a stays at 0; c moved from 3 to 2; b (now 1) unused
	if len(g.graveUsed[human]) != len(want) || !g.graveUsed[human][0] || !g.graveUsed[human][2] {
		t.Fatalf("graveUsed %v, want %v", g.graveUsed[human], want)
	}
}
