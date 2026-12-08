package engine

import (
	"errors"
	"slices"
	"testing"
)

func hookChoiceAPI(g *Game, trigger string) effectAPI {
	return effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: trigger}
}

func TestGraveToHandOldestCopy(t *testing.T) {
	g := graveGame(t)
	if err := hookChoiceAPI(g, TriggerPerTurn).GraveToHand("a"); err != nil {
		t.Fatal(err)
	}
	if len(g.discard[0]) != 3 || len(g.hands[0]) != 1 || g.hands[0][0].ID != "a" || g.hands[0][0].ATK != 1 {
		t.Fatalf("discard %d hand %+v", len(g.discard[0]), g.hands[0])
	}
	if n := len(eventsOf(g.Log(), EvGraveToHand)); n != 1 {
		t.Fatalf("%d grave_to_hand events", n)
	}
	if n := len(eventsOf(g.Log(), EvShuffle)); n != 0 {
		t.Fatalf("%d shuffle events", n)
	}
}

func TestGraveToHandSpell(t *testing.T) {
	g := graveGame(t)
	g.discard[0] = append(g.discard[0],
		Card{ID: "tok", Name: "Tok", Token: true},
		Card{ID: "made", Name: "Made", Created: true})
	a := hookChoiceAPI(g, TriggerCast)
	if err := a.GraveToHand("bolt"); err != nil || len(g.hands[0]) != 1 || g.hands[0][0].ID != "bolt" {
		t.Fatalf("spell: %v hand %+v", err, g.hands[0])
	}
	n := len(g.discard[0])
	for _, id := range []string{"tok", "made", "missing"} {
		if err := a.GraveToHand(id); !errors.Is(err, ErrBadDeckMove) {
			t.Fatalf("%s: %v", id, err)
		}
	}
	if len(g.discard[0]) != n || len(g.hands[0]) != 1 {
		t.Fatal("a refused move changed something")
	}
}

func TestGraveToHandHooks(t *testing.T) {
	for _, tr := range []string{TriggerCast, TriggerDestroyed, TriggerGraveyard, TriggerSummoned, TriggerPerTurn} {
		if err := hookChoiceAPI(graveGame(t), tr).GraveToHand("a"); err != nil {
			t.Fatalf("choice/%s: %v", tr, err)
		}
	}
	g := graveGame(t)
	ally := effectAPI{g: g, hook: hookTurnEnd, owner: 0, slot: -1, trigger: TriggerAllyDestroyed}
	if err := ally.GraveToHand("a"); err != nil {
		t.Fatalf("ally_destroyed: %v", err)
	}
	if err := hookChoiceAPI(graveGame(t), TriggerAttack).GraveToHand("a"); !errors.Is(err, ErrBadDeckMove) {
		t.Fatalf("attack: %v", err)
	}
	// An instant's on_cast may take a card with no step (Turtle Claw).
	g = graveGame(t)
	cast := effectAPI{g: g, hook: hookCast, owner: 0, slot: -1, trigger: TriggerCast}
	if err := cast.GraveToHand("a"); err != nil || len(g.hands[0]) != 1 || g.hands[0][0].ID != "a" {
		t.Fatalf("hookCast: %v hand %+v", err, g.hands[0])
	}
	field := effectAPI{g: graveGame(t), hook: hookField, owner: 0, slot: -1, trigger: TriggerOnField}
	if err := field.GraveToHand("a"); !errors.Is(err, ErrBadDeckMove) {
		t.Fatalf("hookField: %v", err)
	}
}

func TestGraveToHandAllyDestroyedNewest(t *testing.T) {
	g := graveGame(t)
	ally := effectAPI{g: g, hook: hookTurnEnd, owner: 0, slot: -1, trigger: TriggerAllyDestroyed}
	if err := ally.GraveToHand("a"); err != nil {
		t.Fatal(err)
	}
	if g.hands[0][0].ATK != 2 || g.discard[0][0].ATK != 1 || len(g.discard[0]) != 3 {
		t.Fatalf("hand %+v discard %+v", g.hands[0], g.discard[0])
	}
}

func TestGraveToHandHiddenIndex(t *testing.T) {
	g := graveGame(t)
	if err := hookChoiceAPI(g, TriggerCast).GraveToHand("b"); err != nil {
		t.Fatal(err)
	}
	for _, viewer := range []PlayerID{0, 1} {
		evs := eventsOf(ViewEvents(g.Log(), viewer), EvGraveToHand)
		if len(evs) != 1 || evs[0].Card == nil || evs[0].Card.ID != "b" {
			t.Fatalf("viewer %d: %+v", viewer, evs)
		}
		if (evs[0].HandIdx != nil) != (viewer == 0) {
			t.Fatalf("viewer %d hand_idx %v", viewer, evs[0].HandIdx)
		}
	}
}

func TestGraveToHandIgnoresDeckLock(t *testing.T) {
	g := graveGame(t)
	g.deckLock[0] = g.turn
	if !g.deckLocked(0) {
		t.Fatal("lock not set")
	}
	if err := hookChoiceAPI(g, TriggerCast).GraveToHand("b"); err != nil || len(g.hands[0]) != 1 {
		t.Fatalf("err %v hand %d", err, len(g.hands[0]))
	}
}

func TestGraveToHandMarksAligned(t *testing.T) {
	g := graveGame(t)
	g.graveUsed[0] = map[int]bool{2: true, 3: true}
	if err := hookChoiceAPI(g, TriggerCast).GraveToHand("a"); err != nil {
		t.Fatal(err)
	}
	if len(g.graveUsed[0]) != 2 || !g.graveUsed[0][1] || !g.graveUsed[0][2] {
		t.Fatalf("marks %v", g.graveUsed[0])
	}
}

func TestGraveCardsKind(t *testing.T) {
	g := graveGame(t)
	g.discard[0] = append(g.discard[0], Card{ID: "tok", Name: "Tok", Token: true},
		Card{ID: "trp", Name: "Trp", Type: CardTypeTrap})
	a := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1}
	ids := func(kind string) []string {
		var out []string
		for _, c := range a.GraveCards(kind, Presence{}) {
			out = append(out, c.ID)
		}
		return out
	}
	for kind, want := range map[string][]string{
		"":        {"a", "b", "a", "tok"},
		"monster": {"a", "b", "a", "tok"},
		"spell":   {"bolt"},
		"trap":    {"trp"},
		"card":    {"a", "bolt", "b", "a", "trp"},
		"bogus":   nil,
	} {
		if got := ids(kind); !slices.Equal(got, want) {
			t.Errorf("kind %q: %v want %v", kind, got, want)
		}
	}
}

// A filter with a kind other than monster tests that kind's cards (EFX-092: Turtle Claw finds the
// Divine Crossbow by name); kind monster keeps Presence.Matches.
func TestGraveCardsKindWithFilter(t *testing.T) {
	g := graveGame(t)
	crossbow := Card{ID: "divine_crossbow", Name: "Divine Crossbow", Type: CardTypeSpell, Spell: SpellContinuous, Faction: "lac_hong"}
	g.discard[0] = append(g.discard[0], crossbow, Card{ID: "trp", Name: "Lac Trap", Type: CardTypeTrap, Faction: "lac_hong"},
		Card{ID: "tok", Name: "Lac Tok", Token: true, Faction: "lac_hong"})
	a := effectAPI{g: g, hook: hookCastGate, owner: 0, slot: -1}
	cases := []struct {
		kind  string
		match Presence
		want  []string
	}{
		{"spell", Presence{Name: "Divine Crossbow"}, []string{"divine_crossbow"}},
		{"spell", Presence{Faction: "lac_hong"}, []string{"divine_crossbow"}},
		{"spell", Presence{Contains: "Bo"}, []string{"bolt"}},
		{"trap", Presence{Contains: "Lac"}, []string{"trp"}},
		{"card", Presence{Faction: "lac_hong"}, []string{"a", "b", "a", "divine_crossbow", "trp"}},
		{"monster", Presence{Faction: "lac_hong"}, []string{"a", "b", "a"}},
		{"", Presence{Name: "Divine Crossbow"}, nil},
		{"monster", Presence{Contains: "Lac"}, []string{"tok"}},
	}
	for _, c := range cases {
		if got := graveIDs(a.GraveCards(c.kind, c.match)); !slices.Equal(got, c.want) {
			t.Errorf("kind %q %+v: %v, want %v", c.kind, c.match, got, c.want)
		}
	}
}

func TestGraveToDeckInCast(t *testing.T) {
	if err := hookChoiceAPI(graveGame(t), TriggerCast).GraveToDeck("a"); err != nil {
		t.Fatal(err)
	}
	if err := hookChoiceAPI(graveGame(t), TriggerAttack).GraveToDeck("a"); !errors.Is(err, ErrBadDeckMove) {
		t.Fatalf("attack: %v", err)
	}
}

func TestAllyDestroyedOwnerIsHome(t *testing.T) {
	g := setup(t)
	f := &allyFake{}
	g.effects = f
	placeZone(g, 0, 0, tribulations())
	foreign := monk("alien")
	foreign.Foreign = true
	g.setField(0, foreign)
	g.destroy(0, 0)
	g.settle()
	if len(f.calls) != 1 || f.calls[0].Owner != int(other(0)) {
		t.Fatalf("calls %+v", f.calls)
	}
	g2 := setup(t)
	f2 := &allyFake{}
	g2.effects = f2
	placeZone(g2, 0, 0, tribulations())
	g2.setField(0, monk("mine"))
	g2.destroy(0, 0)
	g2.settle()
	if len(f2.calls) != 1 || f2.calls[0].Owner != 0 {
		t.Fatalf("calls %+v", f2.calls)
	}
}

// A created card destroyed on the field reports no faction to ally_destroyed, so a script that
// matches the faction never mistakes it for a real copy in the graveyard.
func TestAllyDestroyedCreatedCardNoFaction(t *testing.T) {
	g := setup(t)
	f := &allyFake{}
	g.effects = f
	placeZone(g, 0, 0, tribulations())
	made := monk("copy")
	made.Card.Created = true
	g.setField(0, made)
	g.destroy(0, 0)
	g.settle()
	if len(f.calls) != 1 || f.calls[0].Faction != "" {
		t.Fatalf("calls %+v", f.calls)
	}
}
