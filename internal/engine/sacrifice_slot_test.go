package engine

import (
	"errors"
	"reflect"
	"testing"
)

// slotSacFake activates a per_turn unit by offering, and answers by sacrificing slot target.
func slotSacFake(target int, defs *[]int, errs *[]error) *gateFake {
	f := &gateFake{hookFake: &hookFake{options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
		def, err := api.Sacrifice(target)
		*defs = append(*defs, def)
		*errs = append(*errs, err)
	}
	return f
}

func TestSacrificeSlotReturnsPrintedDEF(t *testing.T) {
	var defs []int
	var errs []error
	g := setup(t)
	g.effects = slotSacFake(2, &defs, &errs)
	victim := unit(1, 7, StanceAttack, 1)
	victim.ATKBonus = 4
	g.setField(0, perTurnUnit(), nil, victim)
	mustApply(t, g, 0, "activate:field:0")
	evs := mustApply(t, g, 0, "choose:go")
	if !reflect.DeepEqual(defs, []int{7}) || errs[0] != nil {
		t.Fatalf("defs %v errs %v", defs, errs)
	}
	if g.fields[0][2] != nil || g.fields[0][0] == nil {
		t.Fatalf("field %+v", g.fields[0])
	}
	if got := typesOf(evs, EvSacrifice, EvDestroy); !reflect.DeepEqual(got, []string{"sacrifice"}) {
		t.Fatalf("events %v", got)
	}
}

func TestSacrificeSlotFiresGraveyardNotDestroyed(t *testing.T) {
	var defs []int
	var errs []error
	f := slotSacFake(1, &defs, &errs)
	var fired []string
	f.onDestroyed = func(EffectAPI, PlayerID, Card) { fired = append(fired, "destroyed") }
	f.onGraveyard = func(EffectAPI, PlayerID, Card) { fired = append(fired, "graveyard") }
	g := setup(t)
	g.effects = f
	victim := &Unit{Card: Card{ID: "v", Name: "V", ATK: 1, DEF: 3, Effects: []Effect{{Trigger: "destroyed"}, {Trigger: "graveyard"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(0, perTurnUnit(), victim)
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:go")
	if errs[0] != nil || !reflect.DeepEqual(fired, []string{"graveyard"}) {
		t.Fatalf("errs %v fired %v", errs, fired)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "v" {
		t.Fatalf("discard %+v", g.discard[0])
	}
}

func TestSacrificeSlotIgnoresUndying(t *testing.T) {
	var defs []int
	var errs []error
	g := setup(t)
	g.effects = slotSacFake(1, &defs, &errs)
	victim := &Unit{Card: Card{ID: "v", Name: "V", ATK: 1, DEF: 3, Undying: 2}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(0, perTurnUnit(), victim)
	evs := func() []Event {
		mustApply(t, g, 0, "activate:field:0")
		return mustApply(t, g, 0, "choose:go")
	}()
	if errs[0] != nil || g.fields[0][1] != nil || typesOf(evs, EvProtect) != nil {
		t.Fatalf("errs %v field %+v protect %v", errs, g.fields[0][1], typesOf(evs, EvProtect))
	}
	if len(g.discard[0]) != 1 {
		t.Fatalf("discard %+v", g.discard[0])
	}
}

func TestSacrificeSlotTokenVanishes(t *testing.T) {
	var defs []int
	var errs []error
	f := slotSacFake(1, &defs, &errs)
	var fired []string
	f.onGraveyard = func(EffectAPI, PlayerID, Card) { fired = append(fired, "graveyard") }
	g := setup(t)
	g.effects = f
	tok := &Unit{Card: Card{ID: "t_token", Name: "T", ATK: 1, DEF: 2, Token: true, Effects: []Effect{{Trigger: "graveyard"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(0, perTurnUnit(), tok)
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:go")
	if errs[0] != nil || defs[0] != 2 || g.fields[0][1] != nil || len(g.discard[0]) != 0 || fired != nil {
		t.Fatalf("errs %v defs %v discard %+v fired %v", errs, defs, g.discard[0], fired)
	}
}

func TestSacrificeSlotRefusesSelfEmptyOutOfRange(t *testing.T) {
	for name, target := range map[string]int{"self": 0, "empty": 2, "negative": -1, "past end": 99} {
		t.Run(name, func(t *testing.T) {
			var defs []int
			var errs []error
			g := setup(t)
			g.effects = slotSacFake(target, &defs, &errs)
			g.setField(0, perTurnUnit(), unit(1, 1, StanceAttack, 1))
			mustApply(t, g, 0, "activate:field:0")
			evs := mustApply(t, g, 0, "choose:go")
			if len(errs) != 1 || !errors.Is(errs[0], ErrBadSacrifice) || defs[0] != 0 {
				t.Fatalf("errs %v defs %v", errs, defs)
			}
			if typesOf(evs, EvSacrifice) != nil || g.fields[0][0] == nil || g.fields[0][1] == nil || len(g.discard[0]) != 0 {
				t.Fatalf("moved: field %+v", g.fields[0])
			}
		})
	}

	// Outside a per_turn choice (here: a Bị phá decision) it is refused.
	var errs []error
	f := &gateFake{hookFake: &hookFake{options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}}}
	f.onDestroyed = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
		_, err := api.Sacrifice(1)
		errs = append(errs, err)
	}
	g := setup(t)
	g.effects = f
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(9, 9, StanceAttack, 1))
	g.setField(1, goblin(1, 1, StanceAttack), unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 1, "choose:go")
	if len(errs) != 1 || !errors.Is(errs[0], ErrBadSacrifice) || g.fields[1][1] == nil {
		t.Fatalf("errs %v field %+v", errs, g.fields[1])
	}
}

// TestSacrificeSlotThenHealOrderWithOfferingVictim: a per_turn choice sacrifices a unit whose
// Xuong mo offers a decision, then heals. The events run sacrifice, heal, effect(graveyard) (the
// hook finishes before the Xuống mộ it caused, RUL-018 OC1), and the victim's offered decision
// opens only after the answering decision has closed.
func TestSacrificeSlotThenHealOrderWithOfferingVictim(t *testing.T) {
	g := setup(t)
	f := &gateFake{hookFake: &hookFake{options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.onGraveyard = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	var sacErr error
	var healed int
	f.onChoice = func(api EffectAPI, _ PlayerID, c Card, _ string) {
		if c.ID != "whelp" {
			return
		}
		_, sacErr = api.Sacrifice(1)
		healed = api.Heal(3)
	}
	g.effects = f
	g.hp[0] = 20
	victim := &Unit{Card: Card{ID: "v", Name: "V", ATK: 1, DEF: 3, Effects: []Effect{{Trigger: "graveyard"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(0, perTurnUnit(), victim)
	mustApply(t, g, 0, "activate:field:0")
	if g.decision == nil || g.decision.Card.ID != "whelp" {
		t.Fatalf("decision %+v, want the source's", g.decision)
	}
	evs := mustApply(t, g, 0, "choose:go")
	if sacErr != nil || healed != 3 || g.hp[0] != 23 {
		t.Fatalf("err %v healed %d hp %d", sacErr, healed, g.hp[0])
	}
	want := []string{"sacrifice", "heal", "effect(graveyard)"}
	if got := typesOf(evs, EvSacrifice, EvEffect, EvHeal, EvDestroy); !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if g.decision == nil || g.decision.Card.ID != "v" || g.decision.Trigger != "graveyard" {
		t.Fatalf("after answer, decision %+v, want the victim's graveyard offer", g.decision)
	}
}
