package engine

import (
	"errors"
	"testing"
)

// EFX-065: a card an effect creates into the hand. It is public (the create event), only its
// owner learns where it sits, and it never reaches the graveyard or the deck: it vanishes.

var cake = Card{ID: "cake", Name: "Cake", Type: CardTypeSpell, Spell: SpellInstant}

func TestCreateInHandInsertsCreatedCopy(t *testing.T) {
	g := setup(t)
	before := len(g.hands[0])
	api := effectAPI{g: g, hook: hookSummoned, owner: 0, trigger: TriggerSummoned}
	idx, err := api.CreateInHand(cake)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.hands[0]) != before+1 || g.hands[0][idx].ID != "cake" || !g.hands[0][idx].Created {
		t.Fatalf("hand %+v idx %d", g.hands[0], idx)
	}
	if cake.Created {
		t.Fatal("the source card was changed")
	}
	evs := ViewEvents(g.log, 0)
	last := evs[len(evs)-1]
	if last.Type != EvCreate || last.Card == nil || last.Card.ID != "cake" || last.HandIdx == nil || *last.HandIdx != idx {
		t.Fatalf("owner event %+v", last)
	}
	opp := ViewEvents(g.log, 1)
	if e := opp[len(opp)-1]; e.Type != EvCreate || e.Card == nil || e.Card.ID != "cake" || e.HandIdx != nil {
		t.Fatalf("opponent event %+v", e)
	}
}

func TestCreateInHandRefusesToken(t *testing.T) {
	g := setup(t)
	api := effectAPI{g: g, hook: hookSummoned, owner: 0, trigger: TriggerSummoned}
	if _, err := api.CreateInHand(Card{ID: "t_token", Token: true}); !errors.Is(err, ErrBadCreate) {
		t.Fatalf("err %v", err)
	}
}

func TestCreatedCardNeverReachesGraveyard(t *testing.T) {
	g := setup(t)
	var fired int
	g.effects = &hookFake{onGraveyard: func(EffectAPI, PlayerID, Card) { fired++ }}
	c := cake
	c.Created = true
	c.Effects = []Effect{{Trigger: "graveyard"}}
	before := len(g.discard[0])
	g.toGraveyard(0, c)
	if len(g.discard[0]) != before || len(g.triggers) != 0 {
		t.Fatalf("discard %+v triggers %d", g.discard[0], len(g.triggers))
	}
}

func TestCreatedUnitVanishesOnDestroyAndDeckRecall(t *testing.T) {
	g := setup(t)
	g.effects = &hookFake{}
	m := Card{ID: "m", Name: "M", ATK: 1, DEF: 1, Created: true, Effects: []Effect{{Trigger: "destroyed"}}}
	g.setField(0, &Unit{Card: m, Stance: StanceAttack}, &Unit{Card: m, Stance: StanceAttack})
	d0, deck0 := len(g.discard[0]), len(g.decks[0])
	g.destroy(0, 0)
	g.recall(0, 1, RecallDeck)
	if len(g.discard[0]) != d0 || len(g.decks[0]) != deck0 || len(g.triggers) != 0 {
		t.Fatalf("discard %d deck %d triggers %d", len(g.discard[0]), len(g.decks[0]), len(g.triggers))
	}
	if g.fields[0][0] != nil || g.fields[0][1] != nil {
		t.Fatalf("field %+v", g.fields[0])
	}
}
