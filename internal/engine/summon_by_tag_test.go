package engine

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// EFX-061: summon_by_tag and one_per_field on monsters.

func tagged(id string) Card {
	return Card{ID: id, Name: id, ATK: 2, DEF: 2, SummonByTag: "offering"}
}

func offeringSource() Card {
	return Card{ID: "gift", Name: "Gift", Type: CardTypeSpell, Spell: SpellEquip, Tags: []string{"offering"}}
}

func TestSummonByTagNeverNormalSummonedOrSet(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{tagged("mi")}
	if hasPrefixID(g, 0, "summon:") || hasPrefixID(g, 0, "set:") {
		t.Fatalf("legal %v", legalIDs(g, 0))
	}
	// Control: the same card without the flag is listed.
	g.hands[0] = []Card{{ID: "mi", Name: "mi", ATK: 2, DEF: 2}}
	if !hasPrefixID(g, 0, "summon:") {
		t.Fatalf("control: no summon listed, legal %v", legalIDs(g, 0))
	}
}

func TestSummonCardRefusesUntaggedSourceAllowsTagged(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source Card
		ok     bool
	}{
		{"untagged", Card{ID: "other", Name: "Other"}, false},
		{"other tag", Card{ID: "other", Name: "Other", Tags: []string{"nope"}}, false},
		{"tagged", offeringSource(), true},
	} {
		for _, long := range []bool{false, true} {
			g := setup(t)
			g.hands[0] = []Card{tagged("mi")}
			api := effectAPI{g: g, hook: hookChoice, owner: 0, card: tc.source}
			var err error
			if long {
				err = api.SummonCard(ZoneHand, "mi", 0, StanceAttack)
			} else {
				err = api.PlaceCard(ZoneHand, "mi", StanceAttack)
			}
			if tc.ok != (err == nil) || (!tc.ok && !errors.Is(err, ErrBadSummon)) {
				t.Errorf("%s long=%v: err %v", tc.name, long, err)
			}
		}
	}
}

func TestSummonByTagPlacesFromATaggedSource(t *testing.T) {
	g := setup(t)
	g.effects = newCastFake()
	g.hands[0] = []Card{tagged("mi")}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, card: offeringSource()}
	if err := api.PlaceCard(ZoneHand, "mi", StanceAttack); err != nil {
		t.Fatal(err)
	}
	g.openNextDecision()
	if g.decision == nil || g.decision.Window != placeWindow {
		t.Fatalf("decision %+v", g.decision)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if g.fields[0][0] == nil || g.fields[0][0].Card.ID != "mi" {
		t.Fatalf("field %v", g.fields[0])
	}
}

func TestSummonByTagRefusedBySummonSelfAndTraps(t *testing.T) {
	g := setup(t)
	mi := tagged("mi")
	g.discard[0] = []Card{mi}
	gs := &graveSource{owner: 0, idx: 0, card: mi}
	api := effectAPI{g: g, hook: hookActivate, owner: 0, card: offeringSource(), trigger: TriggerFromGraveyard, grave: gs}
	// Even a source that carries the tag does not let summon_self through.
	if err := api.PlaceSelf(StanceAttack); !errors.Is(err, ErrBadSummon) {
		t.Fatalf("PlaceSelf: %v", err)
	}
	chooseAPI := effectAPI{g: g, hook: hookChoice, owner: 0, card: offeringSource(), trigger: TriggerFromGraveyard, grave: gs}
	if err := chooseAPI.SummonSelf(0, StanceAttack); !errors.Is(err, ErrBadSummon) {
		t.Fatalf("SummonSelf: %v", err)
	}
	if trapSummonable(mi, "mi") {
		t.Fatal("a summon trap may special-summon a summon_by_tag card")
	}
	if !trapSummonable(Card{ID: "mi", Name: "mi"}, "mi") {
		t.Fatal("control: an ordinary monster is not trap-summonable")
	}
}

// TestMergeNeedsNoSummonCheck: a merge moves units already on the field (RUL-022), so a
// summon_by_tag unit merges like any other.
func TestMergeNeedsNoSummonCheck(t *testing.T) {
	g := setup(t)
	a, b := &Unit{Card: tagged("mi"), Stance: StanceAttack, SummonedTurn: 1}, unit(1, 1, StanceAttack, 1)
	g.setField(0, a, b)
	if err := castAPI(g, hookChoice, TriggerCast).Merge(1, 0); err != nil {
		t.Fatal(err)
	}
	if g.fields[0][1] == nil || g.fields[0][1].Material == nil || g.fields[0][1].Material.ID != "mi" {
		t.Fatalf("field %v", g.fields[0])
	}
}

func onePerFieldCard(id string) Card {
	c := Card{ID: id, Name: id, ATK: 2, DEF: 2, OnePerField: true}
	return c
}

func TestMonsterOnePerField(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{onePerFieldCard("solo")}
	if !hasPrefixID(g, 0, "summon:") {
		t.Fatalf("control: not listed on an empty field: %v", legalIDs(g, 0))
	}
	g.setField(0, &Unit{Card: onePerFieldCard("solo"), Stance: StanceAttack, SummonedTurn: 1})
	if hasPrefixID(g, 0, "summon:") {
		t.Fatalf("listed while a copy is on the field: %v", legalIDs(g, 0))
	}
	// The opponent's copy does not count.
	g.setField(0)
	g.setField(1, &Unit{Card: onePerFieldCard("solo"), Stance: StanceAttack, SummonedTurn: 1})
	if !hasPrefixID(g, 0, "summon:") {
		t.Fatalf("an opposing copy blocked it: %v", legalIDs(g, 0))
	}
	// Placements are refused while the owner's field holds a copy.
	g.setField(0, &Unit{Card: onePerFieldCard("solo"), Stance: StanceAttack, SummonedTurn: 1})
	g.hands[0] = []Card{onePerFieldCard("solo")}
	g.discard[0] = []Card{onePerFieldCard("solo")}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, card: Card{ID: "src"}}
	for _, zone := range []Zone{ZoneHand, ZoneGrave} {
		if err := api.PlaceCard(zone, "solo", StanceAttack); !errors.Is(err, ErrBadSummon) || !strings.Contains(err.Error(), "one per field") {
			t.Errorf("PlaceCard %s: %v", zone, err)
		}
		if err := api.SummonCard(zone, "solo", 1, StanceAttack); !errors.Is(err, ErrBadSummon) {
			t.Errorf("SummonCard %s: %v", zone, err)
		}
	}
	// A summon trap's source step does not open for a copy it could not place.
	if zones := g.trapSummonZones(0, "solo"); len(zones) != 0 {
		t.Errorf("trapSummonZones with a copy on the field = %v", zones)
	}
	g.setField(0)
	if zones := g.trapSummonZones(0, "solo"); !slices.Equal(zones, []Zone{ZoneHand}) {
		t.Errorf("trapSummonZones on an empty field = %v", zones)
	}
	// Once it is gone the placement works.
	g.setField(0)
	if err := api.PlaceCard(ZoneHand, "solo", StanceAttack); err != nil {
		t.Fatal(err)
	}
}
