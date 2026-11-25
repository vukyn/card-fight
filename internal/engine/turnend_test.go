package engine

import (
	"errors"
	"reflect"
	"testing"
)

// turnEndUnit is a field unit whose card has the turn_end trigger (and any self-destruct
// conditions), summoned on turn 1.
func turnEndUnit(id string, conds ...string) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: 3, DEF: 3, Effects: []Effect{{Trigger: TriggerTurnEnd}}, SelfDestruct: conds}, Stance: StanceAttack, SummonedTurn: 1}
}

// turnEndEffects lists "<player>:<card>" for every effect event with detail turn_end.
func turnEndEffects(evs []Event) []string {
	var out []string
	for _, e := range evs {
		if e.Type == EvEffect && e.Detail == TriggerTurnEnd {
			out = append(out, string(rune('0'+e.Player))+":"+e.Card.ID)
		}
	}
	return out
}

func TestTurnEndFiresForOwnField(t *testing.T) {
	var ran []string
	f := &hookFake{onTurnEnd: func(_ EffectAPI, owner PlayerID, c Card) {
		ran = append(ran, string(rune('0'+owner))+":"+c.ID)
	}}
	g := setup(t)
	g.effects = f
	g.setField(0, turnEndUnit("a"), nil, turnEndUnit("c"))
	g.setField(1, turnEndUnit("opp"))
	evs := mustApply(t, g, 0, "end_turn")
	want := []string{"0:a", "0:c"}
	if got := turnEndEffects(evs); !reflect.DeepEqual(got, want) {
		t.Fatalf("effect events %v, want %v", got, want)
	}
	if !reflect.DeepEqual(ran, want) {
		t.Fatalf("hooks ran %v, want %v", ran, want)
	}
}

func TestTurnEndAfterSelfDestruct(t *testing.T) {
	var ran []string
	f := &hookFake{onTurnEnd: func(_ EffectAPI, _ PlayerID, c Card) { ran = append(ran, c.ID) }}
	g := setup(t)
	g.effects = f
	g.setField(0, turnEndUnit("doomed", SDOwnTurnEnd), turnEndUnit("stays"))
	evs := mustApply(t, g, 0, "end_turn")
	if !reflect.DeepEqual(ran, []string{"stays"}) {
		t.Fatalf("hooks ran %v", ran)
	}
	if got := typesOf(evs, EvSelfDestruct, EvEffect); !reflect.DeepEqual(got[:1], []string{"self_destruct(own_turn_end)"}) || got[len(got)-1] != "effect(turn_end)" {
		t.Fatalf("events %v", got)
	}
}

func TestTurnEndAttackedFlag(t *testing.T) {
	got := map[string]bool{}
	f := &hookFake{onTurnEnd: func(api EffectAPI, _ PlayerID, c Card) { got[c.ID] = api.Attacked() }}
	g := setup(t)
	g.effects = f
	g.forcePhase(PhaseBattle)
	g.setField(0, turnEndUnit("fighter"), turnEndUnit("idle"))
	g.hp[1] = 100
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 0, "end_turn")
	if !reflect.DeepEqual(got, map[string]bool{"fighter": true, "idle": false}) {
		t.Fatalf("attacked %v", got)
	}
}

func TestTurnEndCannotOffer(t *testing.T) {
	var errs []error
	var counts []int
	var drawn int
	f := &hookFake{onTurnEnd: func(api EffectAPI, _ PlayerID, _ Card) {
		api.Offer("", false)
		errs = append(errs, api.AddCounter("good"))
		counts = append(counts, api.Counter("good"))
		drawn = api.Draw(0, 1)
		errs = append(errs, api.SummonToken(0, 1, StanceDefense, Card{ID: "t_token", Name: "T", ATK: 1, DEF: 1}))
	}}
	g := setup(t)
	g.effects = f
	g.setField(0, turnEndUnit("squire"))
	evs := mustApply(t, g, 0, "end_turn")
	if g.decision != nil || len(g.offers) != 0 || typesOf(evs, EvDecision) != nil {
		t.Fatalf("offer went through: decision %+v offers %d", g.decision, len(g.offers))
	}
	for _, err := range errs {
		if err != nil {
			t.Fatalf("errs %v", errs)
		}
	}
	if !reflect.DeepEqual(counts, []int{1}) || drawn != 1 {
		t.Fatalf("counts %v drawn %d", counts, drawn)
	}
	// The effect event comes before what the hook did.
	if got := typesOf(evs, EvEffect, EvCounter, EvSummon); !reflect.DeepEqual(got, []string{"effect(turn_end)", "counter(good)", "summon(defense)"}) {
		t.Fatalf("events %v", got)
	}
	if u := g.fields[0][0]; u == nil || u.Counters["good"] != 1 {
		t.Fatalf("unit %+v", u)
	}
	if u := g.fields[0][1]; u == nil || u.Card.ID != "t_token" {
		t.Fatalf("token %+v", u)
	}
	// The turn passed: nothing held the End phase.
	if g.Turn() != 4 || g.current != 1 {
		t.Fatalf("turn %d current %d", g.Turn(), g.current)
	}
	// AddATK stays a kill / per_turn power.
	var atkErr error
	g2 := setup(t)
	g2.effects = &hookFake{onTurnEnd: func(api EffectAPI, _ PlayerID, _ Card) { atkErr = api.AddATK(1) }}
	g2.setField(0, turnEndUnit("squire"))
	mustApply(t, g2, 0, "end_turn")
	if !errors.Is(atkErr, ErrBadBuff) {
		t.Fatalf("AddATK in turn_end: %v", atkErr)
	}
}
