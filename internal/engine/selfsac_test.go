package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// gateFake is a hookFake with an activation gate and an options hook that sees the api.
type gateFake struct {
	*hookFake
	gate    func(api EffectAPI, owner PlayerID, c Card) bool
	optsFor func(api EffectAPI) []ChoiceOption
}

func (f *gateFake) CanActivate(api EffectAPI, owner PlayerID, c Card) bool {
	if f.gate == nil {
		return true
	}
	return f.gate(api, owner, c)
}

func (f *gateFake) ChoiceOptions(api EffectAPI, owner PlayerID, c Card, trigger string) []ChoiceOption {
	if f.optsFor != nil {
		return f.optsFor(api)
	}
	return f.hookFake.ChoiceOptions(api, owner, c, trigger)
}

// perTurnUnit is a per_turn field unit, optionally also Xuống mộ.
func perTurnUnit(triggers ...string) *Unit {
	effs := []Effect{{Trigger: TriggerPerTurn}}
	for _, t := range triggers {
		effs = append(effs, Effect{Trigger: t})
	}
	return &Unit{Card: Card{ID: "whelp", Name: "Whelp", ATK: 2, DEF: 2, Effects: effs}, Stance: StanceAttack, SummonedTurn: 1}
}

func hasAction(g *Game, p PlayerID, id string) bool {
	return slices.ContainsFunc(g.LegalActions(p), func(a Action) bool { return a.ID == id })
}

func TestGateHidesActivation(t *testing.T) {
	open := false
	var counters []int
	var draws []int
	var free [][]int
	var attacked []bool
	f := &gateFake{hookFake: &hookFake{}, gate: func(api EffectAPI, _ PlayerID, _ Card) bool {
		counters = append(counters, api.Counter("growth"))
		draws = append(draws, api.Draw(0, 1))
		free = append(free, api.FreeSlots(0))
		attacked = append(attacked, api.Attacked())
		return open
	}}
	g := setup(t)
	g.effects = f
	u := perTurnUnit()
	u.Counters = map[string]int{"growth": 2}
	u.Attacked = true
	g.setField(0, u)
	if hasAction(g, 0, "activate:field:0") {
		t.Fatal("gate false, activation listed")
	}
	open = true
	if !hasAction(g, 0, "activate:field:0") {
		t.Fatal("gate true, activation missing")
	}
	// Read-only: only Counter and Attacked answer (Attacked since the Battle Mage gate).
	for i := range counters {
		if counters[i] != 2 || draws[i] != 0 || free[i] != nil || !attacked[i] {
			t.Fatalf("gate api: counter %v draws %v free %v attacked %v", counters, draws, free, attacked)
		}
	}
	if len(g.hands[0]) != 0 {
		t.Fatalf("gate drew: %v", g.hands[0])
	}
}

func TestSelfSlotThroughSteps(t *testing.T) {
	var seen []int
	f := &gateFake{hookFake: &hookFake{}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) {
		seen = append(seen, api.SelfSlot())
		api.Offer("", false)
	}
	f.optsFor = func(api EffectAPI) []ChoiceOption {
		seen = append(seen, api.SelfSlot())
		return []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}
	}
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
		seen = append(seen, api.SelfSlot())
		if api.Step() == "" {
			api.Offer("two", false)
		}
	}
	g := setup(t)
	g.effects = f
	g.setField(0, nil, perTurnUnit())
	mustApply(t, g, 0, "activate:field:1")
	mustApply(t, g, 0, "choose:go")
	mustApply(t, g, 0, "choose:go")
	// OnActivate has no decision yet; options and answer of both steps see slot 1.
	if want := []int{-1, 1, 1, 1, 1}; !reflect.DeepEqual(seen, want) {
		t.Fatalf("self slots %v, want %v", seen, want)
	}

	// A decision a non-field effect offered has no self slot.
	seen = nil
	g = setup(t)
	g.effects = f
	f.onActivate = nil
	f.onDestroyed = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	g.effects = &gateFake{hookFake: f.hookFake, optsFor: f.optsFor}
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(9, 9, StanceAttack, 1))
	g.setField(1, goblin(1, 1, StanceAttack))
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 1, "choose:go")
	if len(seen) < 2 {
		t.Fatalf("self slots %v, want at least 2", seen)
	}
	if want := []int{-1, -1}; !reflect.DeepEqual(seen[:2], want) {
		t.Fatalf("self slots %v, want %v", seen, want)
	}
}

// sacSummonFake activates by offering, and answers with SacrificeSelf then SummonCard of
// "big" from the hand into SelfSlot.
func sacSummonFake(errs *[]error) *gateFake {
	f := &gateFake{hookFake: &hookFake{options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
		*errs = append(*errs, api.SacrificeSelf())
		*errs = append(*errs, api.SummonCard(ZoneHand, "big", api.SelfSlot(), StanceAttack))
	}
	return f
}

func TestSacrificeSelfThenSummonSameSlot(t *testing.T) {
	var errs []error
	g := setup(t)
	g.effects = sacSummonFake(&errs)
	u := perTurnUnit("graveyard")
	u.Counters = map[string]int{"growth": 2}
	u.ATKBonus = 3
	g.setField(0, nil, u)
	g.hands[0] = []Card{{ID: "big", Name: "Big", ATK: 9, DEF: 9}}
	mustApply(t, g, 0, "activate:field:1")
	evs := mustApply(t, g, 0, "choose:go")
	if len(errs) != 2 || errs[0] != nil || errs[1] != nil {
		t.Fatalf("errs %v", errs)
	}
	// The answer hook finishes (the summon) before the Xuống mộ it caused (RUL-018 OC1).
	want := []string{"sacrifice", "summon(attack)", "effect(graveyard)"}
	if got := typesOf(evs, EvSacrifice, EvEffect, EvSummon, EvDestroy); !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	for _, e := range evs {
		if e.Type == EvSacrifice && (e.Player != 0 || e.Card.ID != "whelp" || e.Slot == nil || *e.Slot != 1) {
			t.Fatalf("sacrifice event %+v", e)
		}
	}
	nu := g.fields[0][1]
	if nu == nil || nu.Card.ID != "big" || nu.ATKBonus != 0 || len(nu.Counters) != 0 {
		t.Fatalf("slot 1 %+v", nu)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "whelp" {
		t.Fatalf("discard %+v", g.discard[0])
	}
}

func TestSacrificeSelfUnitGone(t *testing.T) {
	var errs []error
	g := setup(t)
	g.effects = sacSummonFake(&errs)
	g.setField(0, perTurnUnit())
	g.hands[0] = []Card{{ID: "big", Name: "Big", ATK: 9, DEF: 9}}
	mustApply(t, g, 0, "activate:field:0")
	g.destroy(0, 0)
	discard := len(g.discard[0])
	evs := mustApply(t, g, 0, "choose:go")
	if len(errs) != 2 || !errors.Is(errs[0], ErrBadSacrifice) || errs[1] == nil {
		t.Fatalf("errs %v", errs)
	}
	if typesOf(evs, EvSacrifice, EvSummon) != nil || len(g.hands[0]) != 1 || g.fields[0][0] != nil || len(g.discard[0]) != discard {
		t.Fatalf("moved: events %v hand %v field %+v", typesOf(evs, EvSacrifice, EvSummon), g.hands[0], g.fields[0][0])
	}

	// A different unit now in the slot is not the source either.
	errs = nil
	g = setup(t)
	g.effects = sacSummonFake(&errs)
	g.setField(0, perTurnUnit())
	mustApply(t, g, 0, "activate:field:0")
	other := unit(1, 1, StanceAttack, 1)
	g.fields[0][0] = other
	mustApply(t, g, 0, "choose:go")
	if !errors.Is(errs[0], ErrBadSacrifice) || g.fields[0][0] != other {
		t.Fatalf("errs %v field %+v", errs, g.fields[0][0])
	}
}

// EFX-055 (Wandering Scholar): a field unit's per_turn activation may sacrifice itself directly,
// once; Xuống mộ fires, no destroy.
func TestSacrificeSelfInPerTurnActivate(t *testing.T) {
	var errs []error
	f := &gateFake{hookFake: &hookFake{}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { errs = append(errs, api.SacrificeSelf(), api.SacrificeSelf()) }
	g := setup(t)
	g.effects = f
	g.setField(0, perTurnUnit())
	discard := len(g.discard[0])
	evs := mustApply(t, g, 0, "activate:field:0")
	if len(errs) != 2 || errs[0] != nil || !errors.Is(errs[1], ErrBadSacrifice) {
		t.Fatalf("errs %v", errs)
	}
	if g.fields[0][0] != nil || len(typesOf(evs, EvSacrifice)) != 1 || typesOf(evs, EvDestroy) != nil || len(g.discard[0]) != discard+1 {
		t.Fatalf("field %+v events %v discard %d", g.fields[0][0], typesOf(evs, EvSacrifice, EvDestroy), len(g.discard[0]))
	}
}

func TestSacrificeSelfOutsideChoice(t *testing.T) {
	// A second SacrificeSelf in the same answer is refused.
	var errs []error
	f := &gateFake{hookFake: &hookFake{options: []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
		errs = append(errs, api.SacrificeSelf(), api.SacrificeSelf())
	}
	g := setup(t)
	g.effects = f
	g.setField(0, perTurnUnit())
	evs := mustApply(t, g, 0, "activate:field:0")
	evs = append(evs, mustApply(t, g, 0, "choose:go")...)
	if errs[0] != nil || !errors.Is(errs[1], ErrBadSacrifice) || len(typesOf(evs, EvSacrifice)) != 1 {
		t.Fatalf("errs %v sacrifices %v", errs, typesOf(evs, EvSacrifice))
	}
}

// TestCounterInChoiceHooksReadsSource: in the choice hooks of a decision a field activation
// offered, Counter reads that unit's counters while it is still in its slot.
func TestCounterInChoiceHooksReadsSource(t *testing.T) {
	var seen []int
	f := &gateFake{hookFake: &hookFake{}}
	f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
	f.optsFor = func(api EffectAPI) []ChoiceOption {
		seen = append(seen, api.Counter("good"))
		return []ChoiceOption{{ID: "go", Label: "Go", LabelEN: "Go"}}
	}
	f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
		seen = append(seen, api.Counter("good"))
		_ = api.SacrificeSelf()
		seen = append(seen, api.Counter("good"))
	}
	g := setup(t)
	g.effects = f
	u := perTurnUnit()
	u.Counters = map[string]int{"good": 2}
	g.setField(0, u)
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:go")
	if want := []int{2, 2, 0}; !reflect.DeepEqual(seen, want) {
		t.Fatalf("counters %v, want %v", seen, want)
	}
}
