package engine

import (
	"errors"
	"slices"
	"testing"
)

// EFX-055 cards 1 and 2: DeckCards, Mill and Search.

var (
	deckMonA = Card{ID: "mon_a", Name: "Alpha Beast", ATK: 1, DEF: 1}
	deckMonB = Card{ID: "mon_b", Name: "Beta Beast", ATK: 1, DEF: 1}
	deckEnvZ = Card{ID: "env_z", Name: "Zeta Grove", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: 1}}
	deckEnvA = Card{ID: "env_a", Name: "Ashen Peak", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{ATK: 1}}
	deckInst = Card{ID: "inst", Name: "Instant", Type: CardTypeSpell, Spell: SpellInstant}
	deckTrap = Card{ID: "trap", Name: "Trap", Type: CardTypeTrap}
)

func deckGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	g.decks[0] = []Card{deckEnvZ, deckMonB, deckInst, deckMonA, deckEnvA, deckTrap, deckMonB}
	return g
}

func countID(cs []Card, id string) int {
	n := 0
	for _, c := range cs {
		if c.ID == id {
			n++
		}
	}
	return n
}

func privateChoice(g *Game) effectAPI {
	return effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast, private: true}
}

func TestDeckCardsKindsDistinctSortedByName(t *testing.T) {
	g := deckGame(t)
	api := privateChoice(g)
	if got := ids(api.DeckCards("monster")); !slices.Equal(got, []string{"mon_a", "mon_b"}) {
		t.Fatalf("monsters %v", got)
	}
	if got := ids(api.DeckCards("environment")); !slices.Equal(got, []string{"env_a", "env_z"}) {
		t.Fatalf("environments %v", got)
	}
	if got := api.DeckCards("spell"); got != nil {
		t.Fatalf("unknown kind %v", got)
	}
}

func TestDeckCardsOnlyPrivateChoiceOrCastGate(t *testing.T) {
	g := deckGame(t)
	for _, c := range []struct {
		api  effectAPI
		want bool
	}{
		{privateChoice(g), true},
		{effectAPI{g: g, hook: hookOptions, owner: 0, slot: -1, trigger: TriggerCast, private: true}, true},
		{effectAPI{g: g, hook: hookCastGate, owner: 0, slot: -1, trigger: TriggerCast}, true},
		{effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}, false}, // a public decision
		{effectAPI{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast}, false},
		{effectAPI{g: g, hook: hookGate, owner: 0, slot: -1, trigger: TriggerPerTurn}, false},
	} {
		if got := c.api.DeckCards("monster") != nil; got != c.want {
			t.Errorf("hook %v private %v: listed %v, want %v", c.api.hook, c.api.private, got, c.want)
		}
	}
}

func TestMillMovesTheCardShufflesThenGraveyard(t *testing.T) {
	g := deckGame(t)
	start, deck := len(g.log), len(g.decks[0])
	if err := privateChoice(g).Mill("mon_b"); err != nil {
		t.Fatal(err)
	}
	if len(g.decks[0]) != deck-1 || countID(g.decks[0], "mon_b") != 1 {
		t.Fatalf("deck %v", ids(g.decks[0]))
	}
	if n := len(g.discard[0]); n == 0 || g.discard[0][n-1].ID != "mon_b" {
		t.Fatalf("discard %v", ids(g.discard[0]))
	}
	var types []EventType
	for _, e := range g.log[start:] {
		types = append(types, e.Type)
	}
	if !slices.Equal(types, []EventType{EvMill, EvShuffle}) || g.log[start].Card == nil || g.log[start].Card.ID != "mon_b" {
		t.Fatalf("events %v", types)
	}
}

func TestSearchMovesEnvToHandPublicly(t *testing.T) {
	g := deckGame(t)
	start, hand := len(g.log), len(g.hands[0])
	if err := privateChoice(g).Search("env_z"); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[0]) != hand+1 || g.hands[0][hand].ID != "env_z" || countID(g.decks[0], "env_z") != 0 {
		t.Fatalf("hand %v deck %v", ids(g.hands[0]), ids(g.decks[0]))
	}
	evs := g.log[start:]
	if len(evs) != 2 || evs[0].Type != EvSearch || evs[1].Type != EvShuffle {
		t.Fatalf("events %+v", evs)
	}
	// The opponent sees the searched card (owner decision 2026-11-28).
	if v := ViewEvents(evs, 1); v[0].Card == nil || v[0].Card.ID != "env_z" {
		t.Fatalf("opponent's view of search: %+v", v[0])
	}
}

func TestMillSearchRefused(t *testing.T) {
	cases := []struct {
		name string
		do   func(g *Game) error
	}{
		{"mill outside on_choice", func(g *Game) error {
			return effectAPI{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast}.Mill("mon_a")
		}},
		{"mill in a per_turn choice", func(g *Game) error {
			return effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerPerTurn, private: true}.Mill("mon_a")
		}},
		{"mill a spell", func(g *Game) error { return privateChoice(g).Mill("env_a") }},
		{"mill a missing card", func(g *Game) error { return privateChoice(g).Mill("nope") }},
		{"search a monster", func(g *Game) error { return privateChoice(g).Search("mon_a") }},
		{"search an instant", func(g *Game) error { return privateChoice(g).Search("inst") }},
		{"search outside on_choice", func(g *Game) error {
			return effectAPI{g: g, hook: hookOptions, owner: 0, slot: -1, trigger: TriggerCast, private: true}.Search("env_a")
		}},
	}
	for _, c := range cases {
		g := deckGame(t)
		deck, hand, grave := len(g.decks[0]), len(g.hands[0]), len(g.discard[0])
		if err := c.do(g); !errors.Is(err, ErrBadDeckMove) {
			t.Errorf("%s: err %v", c.name, err)
		}
		if len(g.decks[0]) != deck || len(g.hands[0]) != hand || len(g.discard[0]) != grave {
			t.Errorf("%s: something moved", c.name)
		}
	}
}
