package engine

import (
	"errors"
	"reflect"
	"testing"
)

// envTurnFake runs Đầu lượt (TurnStartEffects) and Đầu lượt của đối thủ (OppTurnStartEffects).
type envTurnFake struct {
	turnStartFake
	onOppTurnStart func(api EffectAPI, owner PlayerID, c Card)
}

func (f *envTurnFake) OnOppTurnStart(api EffectAPI, owner PlayerID, c Card) {
	if f.onOppTurnStart != nil {
		f.onOppTurnStart(api, owner, c)
	}
}

// turnEnv is an environment card listing the given triggers (EFX-071).
func turnEnv(id string, triggers ...string) *Card {
	c := &Card{ID: id, Name: id, Type: CardTypeSpell, Spell: SpellEnvironment}
	for _, tr := range triggers {
		c.Effects = append(c.Effects, Effect{Trigger: tr})
	}
	return c
}

// TestEnvTurnStartOrder: at seat 1's turn start its monsters' Đầu lượt run first (slot order),
// then its own environment's turn_start, then seat 0's environment's opp_turn_start; each emits
// effect with the trigger and Zone env. Seat 0's turn_start and seat 1's opp_turn_start stay quiet.
func TestEnvTurnStartOrder(t *testing.T) {
	var ran []string
	g := setup(t)
	g.effects = &envTurnFake{
		turnStartFake: turnStartFake{onTurnStart: func(_ EffectAPI, owner PlayerID, c Card) {
			ran = append(ran, string(rune('0'+owner))+":"+c.ID+":turn_start")
		}},
		onOppTurnStart: func(_ EffectAPI, owner PlayerID, c Card) {
			ran = append(ran, string(rune('0'+owner))+":"+c.ID+":opp_turn_start")
		},
	}
	g.setField(1, turnStartUnit("m"))
	g.envs[0] = turnEnv("env0", TriggerTurnStart, TriggerOppTurnStart)
	g.envs[1] = turnEnv("env1", TriggerTurnStart, TriggerOppTurnStart)
	evs := mustApply(t, g, 0, "end_turn")
	want := []string{"1:m:turn_start", "1:env1:turn_start", "0:env0:opp_turn_start"}
	if !reflect.DeepEqual(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	var zones []string
	for _, e := range evs {
		if e.Type == EvEffect && e.Zone == ZoneEnv {
			zones = append(zones, string(rune('0'+e.Player))+":"+e.Card.ID+":"+e.Detail)
		}
	}
	if want := []string{"1:env1:turn_start", "0:env0:opp_turn_start"}; !reflect.DeepEqual(zones, want) {
		t.Fatalf("env effect events %v, want %v", zones, want)
	}
	got := typesOf(evs, EvDraw, EvEffect, EvPhaseStart)
	if want := []string{"phase_start(end)", "phase_start(draw)", "draw", "effect(turn_start)", "effect(turn_start)", "effect(opp_turn_start)", "phase_start(main1)"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

// TestOppTurnStartDamagesPlayerWhoseTurnStarts: owner is the environment's owner; Damage hits the
// player whose turn starts, through the damage path (a ward stops it).
func TestOppTurnStartDamagesPlayerWhoseTurnStarts(t *testing.T) {
	g := setup(t)
	g.effects = &envTurnFake{onOppTurnStart: func(api EffectAPI, owner PlayerID, _ Card) {
		if owner != 0 {
			t.Errorf("owner = %d", owner)
		}
		api.Damage(1)
	}}
	g.envs[0] = turnEnv("burn", TriggerOppTurnStart)
	mustApply(t, g, 0, "end_turn")
	if g.hp[1] != 29 || g.hp[0] != 30 {
		t.Fatalf("hp %v", g.hp)
	}
}

// TestEnvTurnStartSkipsLeftEnvironment: a Đầu lượt monster that replaces or destroys the
// environment before its link resolves stops it.
func TestEnvTurnStartSkipsLeftEnvironment(t *testing.T) {
	var ran int
	g := setup(t)
	g.effects = &envTurnFake{
		turnStartFake: turnStartFake{onTurnStart: func(_ EffectAPI, _ PlayerID, c Card) {
			if c.ID == "m" {
				g.envs[0] = nil
				g.envs[1] = turnEnv("other", TriggerTurnStart)
				return
			}
			ran++
		}},
		onOppTurnStart: func(EffectAPI, PlayerID, Card) { ran++ },
	}
	g.setField(1, turnStartUnit("m"))
	g.envs[0] = turnEnv("env0", TriggerOppTurnStart)
	g.envs[1] = turnEnv("env1", TriggerTurnStart)
	mustApply(t, g, 0, "end_turn")
	if ran != 0 {
		t.Fatalf("a left environment ran %d times", ran)
	}
}

// TestEnvTurnStartStopsAtGameOver: a Đầu lượt monster that wins the game stops the environments.
func TestEnvTurnStartStopsAtGameOver(t *testing.T) {
	var ran int
	g := setup(t)
	g.effects = &envTurnFake{
		turnStartFake: turnStartFake{onTurnStart: func(api EffectAPI, _ PlayerID, c Card) {
			if c.ID == "m" {
				api.Damage(5)
				return
			}
			ran++
		}},
		onOppTurnStart: func(EffectAPI, PlayerID, Card) { ran++ },
	}
	g.setField(1, turnStartUnit("m"))
	g.hp[0] = 3
	g.envs[0] = turnEnv("env0", TriggerOppTurnStart)
	g.envs[1] = turnEnv("env1", TriggerTurnStart)
	mustApply(t, g, 0, "end_turn")
	if !g.over || ran != 0 {
		t.Fatalf("over %v, environments ran %d", g.over, ran)
	}
}

// TestEnvTurnStartUnitCallsRefused: an environment has no unit, so AddATK, AddDEF and the
// one-argument AddCounter refuse; Draw, Heal and Damage work.
func TestEnvTurnStartUnitCallsRefused(t *testing.T) {
	var atk, def, ctr error
	var drawn, healed, dealt int
	g := setup(t)
	g.effects = &envTurnFake{turnStartFake: turnStartFake{onTurnStart: func(api EffectAPI, _ PlayerID, _ Card) {
		atk, def, ctr = api.AddATK(1), api.AddDEF(1), api.AddCounter("good")
		drawn, healed, dealt = api.Draw(1, 1), api.Heal(2), api.Damage(1)
	}}}
	g.hp[1] = 20
	g.envs[1] = turnEnv("env1", TriggerTurnStart)
	mustApply(t, g, 0, "end_turn")
	if !errors.Is(atk, ErrBadBuff) || !errors.Is(def, ErrBadBuff) || !errors.Is(ctr, ErrBadCounter) {
		t.Fatalf("atk %v def %v counter %v", atk, def, ctr)
	}
	if drawn != 1 || healed != 2 || dealt != 1 {
		t.Fatalf("drawn %d healed %d dealt %d", drawn, healed, dealt)
	}
}
