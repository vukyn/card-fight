package engine

import (
	"errors"
	"testing"
)

// EFX-093: special_by_tag lifts no_special_summon for a summon_card run by a card carrying that
// tag; every other Triệu hồi ĐB still refuses the monster.

func oathCommander() Card {
	return Card{ID: "kc", Name: "KC", ATK: 9, DEF: 8, NoSpecialSummon: true, SpecialByTag: "oath"}
}

func oathSpell() Card {
	return Card{ID: "oath_spell", Name: "Oath", Type: CardTypeSpell, Spell: SpellInstant, Tags: []string{"oath"}}
}

func TestOathTagKnown(t *testing.T) {
	if !ValidTag("oath") {
		t.Fatal("oath is not a known tag")
	}
}

func TestSpecialByTagRefusal(t *testing.T) {
	g := setup(t)
	kc := oathCommander()
	oath := oathSpell()
	other := Card{ID: "other", Name: "Other", Type: CardTypeSpell, Spell: SpellInstant, Tags: []string{"offering"}}
	if why := g.specialSummonRefusal(0, kc, &oath); why != "" {
		t.Fatalf("oath source refused: %q", why)
	}
	if why := g.specialSummonRefusal(0, kc, &other); why == "" {
		t.Fatal("a source without the tag summons it")
	}
	if why := g.specialSummonRefusal(0, kc, nil); why == "" {
		t.Fatal("no source (trap, summon_self) summons it")
	}
	plain := kc
	plain.SpecialByTag = ""
	if why := g.specialSummonRefusal(0, plain, &oath); why == "" {
		t.Fatal("a no_special_summon card without special_by_tag is summoned by an oath card")
	}
}

// TestSpecialByTagSummonCard: summon_card (long and short form) from hand and deck by an oath card
// lands the monster; the same call by another card, and summon_self from the graveyard, refuse it.
func TestSpecialByTagSummonCard(t *testing.T) {
	kc := oathCommander()
	oath := oathSpell()
	plain := Card{ID: "plain", Name: "Plain", Type: CardTypeSpell, Spell: SpellInstant}

	g := setup(t)
	g.hands[0] = []Card{kc}
	api := effectAPI{g: g, hook: hookChoice, owner: 0, card: oath, slot: -1, trigger: TriggerCast}
	if err := api.SummonCard(ZoneHand, "kc", 0, StanceAttack); err != nil {
		t.Fatalf("oath summon_card from hand: %v", err)
	}
	if u := g.fields[0][0]; u == nil || u.Card.ID != "kc" {
		t.Fatalf("slot 0 %+v", u)
	}

	g = setup(t)
	g.decks[0] = []Card{kc}
	api = effectAPI{g: g, hook: hookChoice, owner: 0, card: oath, slot: -1, trigger: TriggerCast}
	if err := api.PlaceCard(ZoneDeck, "kc", StanceDefense); err != nil {
		t.Fatalf("oath short-form summon_card from deck: %v", err)
	}

	g = setup(t)
	g.hands[0] = []Card{kc}
	api = effectAPI{g: g, hook: hookChoice, owner: 0, card: plain, slot: -1, trigger: TriggerCast}
	if err := api.SummonCard(ZoneHand, "kc", 0, StanceAttack); !errors.Is(err, ErrBadSummon) || g.fields[0][0] != nil {
		t.Fatalf("plain summon_card: err %v slot %+v", err, g.fields[0][0])
	}
	if err := api.PlaceCard(ZoneHand, "kc", StanceAttack); !errors.Is(err, ErrBadSummon) {
		t.Fatalf("plain short-form summon_card: err %v", err)
	}

	// A revive from the graveyard (summon_self of the activated card) still refuses it.
	g = setup(t)
	g.discard[0] = []Card{kc}
	gs := &graveSource{owner: 0, idx: 0, card: kc}
	api = effectAPI{g: g, hook: hookActivate, owner: 0, card: kc, slot: -1, trigger: TriggerFromGraveyard, grave: gs}
	if err := api.SummonSelf(0, StanceAttack); !errors.Is(err, ErrBadSummon) || g.fields[0][0] != nil {
		t.Fatalf("summon_self revive: err %v", err)
	}
}

// TestSpecialByTagNormalSummonUnchanged: the card data changes no normal summon rule.
func TestSpecialByTagNormalSummonUnchanged(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{oathCommander()}
	if !hasPrefixID(g, 0, "summon:0:") {
		t.Fatal("a special_by_tag card lost its normal summon")
	}
}

// TestSacrificeAllowedInCastChoice (EFX-093): ctx.sacrifice works in on_choice of a cast (no
// source unit, so every own unit is valid); outside per_turn and cast it is still refused.
func TestSacrificeAllowedInCastChoice(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(1, 3, StanceAttack, 1), unit(2, 4, StanceAttack, 1))
	api := effectAPI{g: g, hook: hookChoice, owner: 0, card: oathSpell(), slot: -1, trigger: TriggerCast}
	def, err := api.Sacrifice(1)
	if err != nil || def != 4 || g.fields[0][1] != nil || len(g.discard[0]) != 1 {
		t.Fatalf("err %v def %d field %+v", err, def, g.fields[0])
	}
	if _, err := api.Sacrifice(1); !errors.Is(err, ErrBadSacrifice) {
		t.Fatalf("empty slot: %v", err)
	}
	api.hook = hookCast
	if _, err := api.Sacrifice(0); !errors.Is(err, ErrBadSacrifice) || g.fields[0][0] == nil {
		t.Fatalf("on_cast: %v", err)
	}
	api.hook, api.trigger = hookChoice, TriggerDestroyed
	if _, err := api.Sacrifice(0); !errors.Is(err, ErrBadSacrifice) || g.fields[0][0] == nil {
		t.Fatalf("destroyed choice: %v", err)
	}
}

// TestHasCardInCastGate (EFX-093): a cast gate may ask its owner's own hand and deck, like
// deck_cards; only its owner sees the legal list.
func TestHasCardInCastGate(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{oathCommander()}
	g.decks[0] = []Card{{ID: "dk", Name: "DK", ATK: 1, DEF: 1}}
	api := effectAPI{g: g, hook: hookCastGate, owner: 0, card: oathSpell(), slot: -1, trigger: TriggerCast}
	if !api.HasCard(ZoneHand, "kc") || !api.HasCard(ZoneDeck, "dk") || api.HasCard(ZoneHand, "dk") {
		t.Fatal("cast gate has_card")
	}
	api.hook = hookGate
	if api.HasCard(ZoneHand, "kc") {
		t.Fatal("can_activate reads the hand")
	}
}
