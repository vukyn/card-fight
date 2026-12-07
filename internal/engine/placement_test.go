package engine

import (
	"slices"
	"testing"
)

// placeFake runs cast on every OnCast, so a test drives the placement API from a spell.
type placeFake struct {
	*castFake
	cast func(api EffectAPI)
}

func (f *placeFake) OnCast(api EffectAPI, p PlayerID, c Card) {
	f.cast(api)
	f.castFake.OnCast(api, p, c)
}

func placeGame(t *testing.T, cast func(api EffectAPI)) *Game {
	t.Helper()
	g := setup(t)
	g.effects = &placeFake{castFake: newCastFake("bolt"), cast: cast}
	g.hands[0] = []Card{instant("bolt", "Bolt")}
	return g
}

func optionIDs(d *Decision) []string {
	var out []string
	for _, o := range d.Options {
		out = append(out, o.ID)
	}
	return out
}

var placePup = Card{ID: "pup", Name: "Pup", ATK: 2, DEF: 1}

// The engine owns the steps: a public slot pick, then a stance pick, then the card lands.
func TestPlaceCardSlotThenStance(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) {
		if err := api.PlaceCard(ZoneDeck, "pup", ""); err != nil {
			t.Errorf("PlaceCard: %v", err)
		}
	})
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	g.setField(0, unit(1, 1, StanceAttack, 1)) // slots 1 and 2 free
	mustApply(t, g, 0, "cast:0")
	d := g.decision
	if d == nil || d.Window != placeWindow || d.Card.ID != "pup" || d.Private || !slices.Equal(optionIDs(d), []string{"slot:1", "slot:2"}) {
		t.Fatalf("slot step %+v", d)
	}
	if d.Options[0].Label != "Ô 2" || d.Options[0].LabelEN != "Slot 2" || d.Options[1].LabelEN != "Slot 3" {
		t.Fatalf("slot labels %+v", d.Options)
	}
	if v := g.View(1).Decision; v == nil || len(v.Options) != 2 {
		t.Fatalf("the opponent sees %+v, want the public slot step", v)
	}
	mustApply(t, g, 0, "choose:slot:2")
	d = g.decision
	if d == nil || d.Window != placeWindow || !slices.Equal(optionIDs(d), []string{"attack", "defense"}) {
		t.Fatalf("stance step %+v", d)
	}
	if d.Options[0].LabelEN != "Attack" || d.Options[1].LabelEN != "Defense" || d.Options[1].Label != "Phòng thủ" {
		t.Fatalf("stance labels %+v", d.Options)
	}
	evs := mustApply(t, g, 0, "choose:defense")
	u := g.fields[0][2]
	if g.decision != nil || u == nil || u.Card.ID != "pup" || u.Stance != StanceDefense || slices.ContainsFunc(g.decks[0], func(c Card) bool { return c.ID == "pup" }) {
		t.Fatalf("decision %+v slot2 %+v", g.decision, u)
	}
	summoned, shuffled := false, false
	for _, e := range evs {
		summoned = summoned || (e.Type == EvSummon && e.From == string(ZoneDeck))
		shuffled = shuffled || e.Type == EvShuffle
	}
	if !summoned || !shuffled {
		t.Fatalf("events %+v, want a summon from the deck and a shuffle", evs)
	}
}

func TestPlaceOneFreeSlotSkipsTheSlotStep(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) { _ = api.PlaceCard(ZoneDeck, "pup", "") })
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	g.setField(0, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "cast:0")
	if d := g.decision; d == nil || !slices.Equal(optionIDs(d), []string{"attack", "defense"}) {
		t.Fatalf("decision %+v, want the stance step at once", d)
	}
	mustApply(t, g, 0, "choose:attack")
	if u := g.fields[0][2]; u == nil || u.Card.ID != "pup" || u.Stance != StanceAttack {
		t.Fatalf("slot2 %+v", u)
	}
}

func TestPlaceFixedStanceSkipsTheStanceStep(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) { _ = api.PlaceCard(ZoneDeck, "pup", StanceDefense) })
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	mustApply(t, g, 0, "cast:0")
	if d := g.decision; d == nil || !slices.Equal(optionIDs(d), []string{"slot:0", "slot:1", "slot:2"}) {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if u := g.fields[0][0]; g.decision != nil || u == nil || u.Stance != StanceDefense {
		t.Fatalf("decision %+v slot0 %+v", g.decision, u)
	}
}

// One free slot and a fixed stance: no decision at all.
func TestPlaceWithNothingToChooseLandsAtOnce(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) { _ = api.PlaceCard(ZoneDeck, "pup", StanceDefense) })
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	g.setField(0, unit(1, 1, StanceAttack, 1), nil, unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "cast:0")
	if u := g.fields[0][1]; g.decision != nil || u == nil || u.Card.ID != "pup" || u.Stance != StanceDefense {
		t.Fatalf("decision %+v slot1 %+v", g.decision, u)
	}
}

func TestPlaceWithNoFreeSlotDrops(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) { _ = api.PlaceCard(ZoneDeck, "pup", "") })
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	deck := len(g.decks[0])
	g.setField(0, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "cast:0")
	if g.decision != nil || len(g.decks[0]) != deck {
		t.Fatalf("decision %+v deck %d (was %d)", g.decision, len(g.decks[0]), deck)
	}
}

// Two placements of the only copy: the second finds no card and moves nothing.
func TestPlaceCardGoneMovesNothing(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) {
		_ = api.PlaceCard(ZoneDeck, "pup", StanceAttack)
		_ = api.PlaceCard(ZoneDeck, "pup", StanceAttack)
	})
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	mustApply(t, g, 0, "cast:0")
	mustApply(t, g, 0, "choose:slot:0")
	if d := g.decision; d == nil || !slices.Equal(optionIDs(d), []string{"slot:1", "slot:2"}) {
		t.Fatalf("second placement %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:1")
	if g.fields[0][1] != nil || g.fields[0][0] == nil {
		t.Fatalf("field %+v", g.fields[0])
	}
}

func TestPlaceCardRefusals(t *testing.T) {
	var errs []error
	g := placeGame(t, func(api EffectAPI) {
		errs = append(errs,
			api.PlaceCard(ZoneDeck, "nope", ""),
			api.PlaceCard(Zone("void"), "pup", ""),
			api.PlaceCard(ZoneDeck, "pup", Stance("sideways")),
		)
	})
	g.decks[0] = append([]Card{placePup}, g.decks[0]...)
	mustApply(t, g, 0, "cast:0")
	for i, err := range errs {
		if err == nil {
			t.Errorf("refusal %d: no error", i)
		}
	}
	if g.decision != nil {
		t.Fatalf("a refused placement opened %+v", g.decision)
	}
}

func TestPlaceTokenAsksForTheSlot(t *testing.T) {
	tok := Card{ID: "rock_token", Name: "Rock", DEF: 2}
	g := placeGame(t, func(api EffectAPI) {
		if err := api.PlaceToken(0, tok, StanceDefense); err != nil {
			t.Errorf("PlaceToken: %v", err)
		}
	})
	mustApply(t, g, 0, "cast:0")
	if d := g.decision; d == nil || d.Card.ID != "rock_token" || len(d.Options) != 3 {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:2")
	if u := g.fields[0][2]; u == nil || !u.Card.Token || u.Stance != StanceDefense {
		t.Fatalf("slot2 %+v", u)
	}
}

func TestPlaceTokenOnlyOnOwnField(t *testing.T) {
	var err error
	g := placeGame(t, func(api EffectAPI) { err = api.PlaceToken(1, Card{ID: "rock_token", Name: "Rock"}, "") })
	mustApply(t, g, 0, "cast:0")
	if err == nil || g.decision != nil {
		t.Fatalf("err %v decision %+v", err, g.decision)
	}
}

// The short form works only where an offer may open.
func TestPlaceCardRefusedOutsideOfferHooks(t *testing.T) {
	g := setup(t)
	api := effectAPI{g: g, hook: hookKill, owner: 0}
	if err := api.PlaceCard(ZoneDeck, "pup", ""); err == nil {
		t.Fatal("PlaceCard allowed in a kill hook")
	}
}

// placeTowerFake adds a continuous spell's opp_special_summon to the placement fake.
type placeTowerFake struct {
	*placeFake
	calls int
}

func (f *placeTowerFake) Handles(id string) bool {
	return id == "lookout_tower" || f.placeFake.Handles(id)
}

func (f *placeTowerFake) OnOppSpecialSummon(EffectAPI, PlayerID, Card, int, SpecialSummonInfo) {
	f.calls++
}

// A trigger raised when a placement lands (the slot answer) runs inside that action, not at the next one.
func TestPlacementLandingDrainsRaisedTriggers(t *testing.T) {
	g := placeGame(t, func(api EffectAPI) {
		if err := api.PlaceToken(0, Card{ID: "rock_token", Name: "Rock", DEF: 2}, StanceDefense); err != nil {
			t.Errorf("PlaceToken: %v", err)
		}
	})
	f := &placeTowerFake{placeFake: g.effects.(*placeFake)}
	g.effects = f
	placeZone(g, 1, 0, lookoutTower())
	mustApply(t, g, 0, "cast:0")
	mustApply(t, g, 0, "choose:slot:2")
	if g.fields[0][2] == nil {
		t.Fatal("the token did not land")
	}
	if f.calls != 1 || len(g.triggers) != 0 {
		t.Fatalf("opp_special_summon ran %d times with %d links still queued; want 1 and 0 right after the answer", f.calls, len(g.triggers))
	}
}
