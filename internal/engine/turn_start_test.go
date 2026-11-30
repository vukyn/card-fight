package engine

import (
	"reflect"
	"testing"
)

// turnStartFake is a hookFake that also runs Đầu lượt effects (TurnStartEffects).
type turnStartFake struct {
	hookFake
	onTurnStart func(api EffectAPI, owner PlayerID, c Card)
}

func (f *turnStartFake) OnTurnStart(api EffectAPI, owner PlayerID, c Card) {
	if f.onTurnStart != nil {
		f.onTurnStart(api, owner, c)
	}
}

// turnStartUnit is a field unit whose card has the turn_start trigger, summoned on turn 1.
func turnStartUnit(id string) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: 1, DEF: 2, Effects: []Effect{{Trigger: TriggerTurnStart}}}, Stance: StanceAttack, SummonedTurn: 1}
}

// TestTurnStartFiresForOwnFieldAfterDraw: seat 0 ends turn 3; in turn 4 only seat 1's Đầu lượt
// units run, in slot order, after the draw and before Main 1.
func TestTurnStartFiresForOwnFieldAfterDraw(t *testing.T) {
	var ran []string
	g := setup(t)
	g.effects = &turnStartFake{onTurnStart: func(_ EffectAPI, owner PlayerID, c Card) {
		ran = append(ran, string(rune('0'+owner))+":"+c.ID)
	}}
	g.setField(0, turnStartUnit("mine"))
	g.setField(1, turnStartUnit("a"), nil, turnStartUnit("c"))
	evs := mustApply(t, g, 0, "end_turn")
	if want := []string{"1:a", "1:c"}; !reflect.DeepEqual(ran, want) {
		t.Fatalf("hooks ran %v, want %v", ran, want)
	}
	got := typesOf(evs, EvDraw, EvEffect, EvPhaseStart)
	want := []string{"phase_start(end)", "phase_start(draw)", "draw", "effect(turn_start)", "effect(turn_start)", "phase_start(main1)"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// TestTurnStartLikeTurnEnd: the hook may draw, summon a token, add a counter to its own unit, heal
// and damage; an offer is dropped and AddATK is refused; nothing holds Main 1.
func TestTurnStartLikeTurnEnd(t *testing.T) {
	var errs []error
	var drawn, healed, dealt int
	var atkErr error
	g := setup(t)
	g.effects = &turnStartFake{onTurnStart: func(api EffectAPI, _ PlayerID, _ Card) {
		api.Offer("", false)
		errs = append(errs, api.AddCounter("good"))
		drawn = api.Draw(1, 1)
		errs = append(errs, api.SummonToken(1, 1, StanceDefense, Card{ID: "t_token", Name: "T", ATK: 1, DEF: 1}))
		healed = api.Heal(2)
		dealt = api.Damage(1)
		atkErr = api.AddATK(1)
	}}
	g.setField(1, turnStartUnit("drummer"))
	g.hp[1] = 20
	mustApply(t, g, 0, "end_turn")
	for _, err := range errs {
		if err != nil {
			t.Fatalf("errs %v", errs)
		}
	}
	if g.decision != nil || len(g.offers) != 0 {
		t.Fatalf("offer went through: decision %+v offers %d", g.decision, len(g.offers))
	}
	if drawn != 1 || healed != 2 || dealt != 1 || g.hp[1] != 22 || g.hp[0] != 29 {
		t.Fatalf("drawn %d healed %d dealt %d hp %v", drawn, healed, dealt, g.hp)
	}
	// EFX-059: AddATK is now allowed in turn_start.
	if atkErr != nil {
		t.Fatalf("AddATK in turn_start: %v", atkErr)
	}
	if u := g.fields[1][0]; u == nil || u.Counters["good"] != 1 {
		t.Fatalf("unit %+v", u)
	}
	if u := g.fields[1][1]; u == nil || u.Card.ID != "t_token" {
		t.Fatalf("token %+v", u)
	}
	if g.Turn() != 4 || g.current != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("turn %d current %d phase %s", g.Turn(), g.current, g.Phase())
	}
}

// TestTurnStartDamageEndsGame: a lethal Đầu lượt stops the rest and never opens Main 1.
func TestTurnStartDamageEndsGame(t *testing.T) {
	var ran []string
	g := setup(t)
	g.effects = &turnStartFake{onTurnStart: func(api EffectAPI, _ PlayerID, c Card) {
		ran = append(ran, c.ID)
		api.Damage(1)
	}}
	g.setField(1, turnStartUnit("a"), turnStartUnit("b"))
	g.hp[0] = 1
	evs := mustApply(t, g, 0, "end_turn")
	if !g.over || !reflect.DeepEqual(ran, []string{"a"}) {
		t.Fatalf("over %v ran %v", g.over, ran)
	}
	for _, e := range evs {
		if e.Type == EvPhaseStart && e.Detail == string(PhaseMain1) {
			t.Fatal("Main 1 opened after game over")
		}
	}
}

// TestTurnStartSkipsTokensAndNeedsTheInterface: a token never fires, and an Effects without
// TurnStartEffects runs nothing and logs no effect event.
func TestTurnStartSkipsTokensAndNeedsTheInterface(t *testing.T) {
	var ran []string
	g := setup(t)
	g.effects = &turnStartFake{onTurnStart: func(_ EffectAPI, _ PlayerID, c Card) { ran = append(ran, c.ID) }}
	tok := turnStartUnit("tok_token")
	tok.Card.Token = true
	g.setField(1, tok)
	mustApply(t, g, 0, "end_turn")
	if len(ran) != 0 {
		t.Fatalf("token fired: %v", ran)
	}

	plain := setup(t)
	plain.effects = &hookFake{}
	plain.setField(1, turnStartUnit("a"))
	evs := mustApply(t, plain, 0, "end_turn")
	if got := typesOf(evs, EvEffect); len(got) != 0 {
		t.Fatalf("effect events without TurnStartEffects: %v", got)
	}
}

// TestTurnStartNotAfterDeckOut: a player who cannot draw loses before any Đầu lượt runs.
func TestTurnStartNotAfterDeckOut(t *testing.T) {
	var ran []string
	g := setup(t)
	g.effects = &turnStartFake{onTurnStart: func(_ EffectAPI, _ PlayerID, c Card) { ran = append(ran, c.ID) }}
	g.setField(1, turnStartUnit("a"))
	g.decks[1] = nil
	mustApply(t, g, 0, "end_turn")
	if !g.over || len(ran) != 0 {
		t.Fatalf("over %v ran %v", g.over, ran)
	}
}
