package engine

import (
	"errors"
	"reflect"
	"testing"
)

// killUnit is a field unit whose card has the kill trigger, summoned on turn 1.
func killUnit(id string, atk, def int, st Stance) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: atk, DEF: def, Effects: []Effect{{Trigger: "kill"}}}, Stance: st, SummonedTurn: 1}
}

// killCounter returns a hookFake whose on_kill records the card and adds n ATK (n 0: none).
func killCounter(n int, kills *[]Card) *hookFake {
	return &hookFake{onKill: func(api EffectAPI, _ PlayerID, c Card) {
		*kills = append(*kills, c)
		if n > 0 {
			_ = api.AddATK(n)
		}
	}}
}

func TestKillFiresAfterDefenderDies(t *testing.T) {
	var kills []Card
	victim := &Unit{Card: Card{ID: "victim", Name: "Victim", ATK: 3, DEF: 3, Effects: []Effect{{Trigger: "graveyard"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g := effectDuel(t, killCounter(1, &kills), killUnit("dragon", 9, 7, StanceAttack), victim)
	evs := mustApply(t, g, 0, "attack:0:0")
	want := []string{"destroy", "effect(graveyard)", "effect(kill)", "buff(atk)"}
	if got := typesOf(evs, EvDestroy, EvEffect, EvBuff); !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if len(kills) != 1 || kills[0].ID != "dragon" {
		t.Fatalf("kills %+v", kills)
	}
	for _, e := range evs {
		if e.Type == EvEffect && e.Detail == "kill" && (e.Player != 0 || e.Card.ID != "dragon") {
			t.Fatalf("kill effect event %+v", e)
		}
		if e.Type == EvBuff && (e.Player != 0 || e.Card.ID != "dragon" || e.Slot == nil || *e.Slot != 0 || e.Amount != 1) {
			t.Fatalf("buff event %+v", e)
		}
	}
	if u := g.fields[0][0]; u == nil || u.ATKBonus != 1 || u.EffectiveATK() != 10 {
		t.Fatalf("attacker %+v", u)
	}
}

func TestKillNotOnTieDirectOrDefending(t *testing.T) {
	cases := map[string]func(f Effects) (*Game, string){
		"tie": func(f Effects) (*Game, string) {
			return effectDuel(t, f, killUnit("dragon", 5, 5, StanceAttack), unit(5, 5, StanceAttack, 1)), "attack:0:0"
		},
		"direct": func(f Effects) (*Game, string) {
			g := effectDuel(t, f, killUnit("dragon", 5, 5, StanceAttack), nil)
			g.setField(1)
			return g, "attack:0:direct"
		},
		"defending": func(f Effects) (*Game, string) {
			// Seat 0 attacks seat 1's dragon and loses its attacker to it.
			return effectDuel(t, f, unit(3, 3, StanceAttack, 1), killUnit("dragon", 9, 7, StanceAttack)), "attack:0:0"
		},
		"attacker loses": func(f Effects) (*Game, string) {
			return effectDuel(t, f, killUnit("dragon", 3, 3, StanceAttack), unit(9, 9, StanceAttack, 1)), "attack:0:0"
		},
		"targeted self-destruct": func(f Effects) (*Game, string) {
			return effectDuel(t, f, killUnit("dragon", 9, 7, StanceAttack), sdUnit("decoy", 1, 1, StanceAttack, SDTargeted)), "attack:0:0"
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			var kills []Card
			g, id := build(killCounter(1, &kills))
			evs := mustApply(t, g, 0, id)
			if len(kills) != 0 {
				t.Fatalf("OnKill ran: %+v", kills)
			}
			if got := typesOf(evs, EvBuff); got != nil {
				t.Fatalf("buff events %v", got)
			}
			for _, e := range evs {
				if e.Type == EvEffect && e.Detail == "kill" {
					t.Fatalf("kill effect event %+v", e)
				}
			}
		})
	}
}

func TestKillOnToken(t *testing.T) {
	var kills []Card
	tok := &Unit{Card: Card{ID: "slime_token", Name: "Baby Slime", ATK: 1, DEF: 1, Token: true}, Stance: StanceAttack, SummonedTurn: 1}
	g := effectDuel(t, killCounter(1, &kills), killUnit("dragon", 9, 7, StanceAttack), tok)
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(kills) != 1 {
		t.Fatalf("kills %+v", kills)
	}
	if got := typesOf(evs, EvDestroy, EvEffect, EvBuff); !reflect.DeepEqual(got, []string{"destroy", "effect(kill)", "buff(atk)"}) {
		t.Fatalf("events %v", got)
	}
}

func TestEffectiveATKInBattle(t *testing.T) {
	// 9+2 against DEF 11 in defense: no change on either side.
	atk := unit(9, 1, StanceAttack, 1)
	atk.ATKBonus = 2
	g := effectDuel(t, nil, atk, unit(0, 11, StanceDefense, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if g.fields[0][0] == nil || g.fields[1][0] == nil || g.hp != [2]int{30, 30} {
		t.Fatalf("fields %+v %+v hp %v", g.fields[0][0], g.fields[1][0], g.hp)
	}
	if got := typesOf(evs, EvDamage, EvDestroy); got != nil {
		t.Fatalf("events %v", got)
	}

	// A direct attack deals the effective ATK.
	atk = unit(9, 1, StanceAttack, 1)
	atk.ATKBonus = 2
	g = effectDuel(t, nil, atk, nil)
	g.setField(1)
	mustApply(t, g, 0, "attack:0:direct")
	if g.hp[1] != 30-11 {
		t.Fatalf("hp %d, want 19", g.hp[1])
	}

	// A defender in attack stance fights with its effective ATK too.
	def := unit(5, 1, StanceAttack, 1)
	def.ATKBonus = 5
	g = effectDuel(t, nil, unit(9, 1, StanceAttack, 1), def)
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[0][0] != nil || g.fields[1][0] == nil || g.hp[0] != 29 {
		t.Fatalf("fields %+v %+v hp %v", g.fields[0][0], g.fields[1][0], g.hp)
	}
}

func TestBonusCap(t *testing.T) {
	var kills []Card
	g := effectDuel(t, killCounter(5, &kills), killUnit("titan", 98, 1, StanceAttack), unit(1, 1, StanceDefense, 1))
	g.hp[1] = 1000 // the 98 ATK attacker's damage must not end the game
	evs := mustApply(t, g, 0, "attack:0:0")
	u := g.fields[0][0]
	if u == nil || u.EffectiveATK() != 99 {
		t.Fatalf("attacker %+v", u)
	}
	var buffs []Event
	for _, e := range evs {
		if e.Type == EvBuff {
			buffs = append(buffs, e)
		}
	}
	if len(buffs) != 1 || buffs[0].Amount != 1 {
		t.Fatalf("buffs %+v, want one with Amount 1", buffs)
	}

	// A further kill at the cap gains nothing and emits no buff.
	u.Attacked = false
	g.setField(1, unit(1, 1, StanceDefense, 1))
	evs = mustApply(t, g, 0, "attack:0:0")
	if len(kills) != 2 {
		t.Fatalf("kills %d", len(kills))
	}
	if got := typesOf(evs, EvBuff); got != nil {
		t.Fatalf("buff at the cap: %v", got)
	}
	if u.EffectiveATK() != 99 {
		t.Fatalf("effective ATK %d", u.EffectiveATK())
	}
}

func TestBonusLostOffField(t *testing.T) {
	g := setup(t)
	d := killUnit("dragon", 9, 7, StanceAttack)
	d.ATKBonus = 2
	g.setField(0, d)
	mustApply(t, g, 0, "stance:0")
	if u := g.fields[0][0]; u == nil || u.ATKBonus != 2 || u.Stance != StanceDefense {
		t.Fatalf("after stance change %+v", u)
	}

	// Seat 1 attacks the defending dragon and bounces off it.
	g.current, g.phase = 1, PhaseBattle
	g.setField(1, unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 1, "attack:0:0")
	if u := g.fields[0][0]; u == nil || u.ATKBonus != 2 {
		t.Fatalf("after surviving an attack %+v", u)
	}

	g.destroy(0, 0)
	if len(g.discard[0]) != 1 || !reflect.DeepEqual(g.discard[0][0], d.Card) || g.discard[0][0].ATK != 9 {
		t.Fatalf("discard %+v", g.discard[0])
	}

	// Summoned again, the card starts with no bonus.
	g.current, g.phase, g.summoned = 0, PhaseMain1, false
	g.hands[0] = []Card{g.discard[0][0]}
	mustApply(t, g, 0, "summon:0:0:attack")
	if u := g.fields[0][0]; u == nil || u.ATKBonus != 0 || u.EffectiveATK() != 9 {
		t.Fatalf("summoned again %+v", u)
	}
}

func TestKillBeforeAfterAttack(t *testing.T) {
	var kills []Card
	berserk := killUnit("berserk", 9, 1, StanceAttack)
	berserk.Card.SelfDestruct = []string{SDAfterAttack}
	g := effectDuel(t, killCounter(1, &kills), berserk, unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	want := []string{"effect(kill)", "buff(atk)", "self_destruct(after_attack)"}
	if got := typesOf(evs, EvEffect, EvBuff, EvSelfDestruct); !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if g.fields[0][0] != nil || len(g.discard[0]) != 1 || g.discard[0][0].ATK != 9 {
		t.Fatalf("field %+v discard %+v", g.fields[0][0], g.discard[0])
	}
}

func TestAddATKRules(t *testing.T) {
	// Outside a kill hook AddATK is refused.
	var errs []error
	f := &hookFake{onGraveyard: func(api EffectAPI, _ PlayerID, _ Card) { errs = append(errs, api.AddATK(1)) }}
	victim := &Unit{Card: Card{ID: "victim", Name: "Victim", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: "graveyard"}}}, Stance: StanceAttack, SummonedTurn: 1}
	g := effectDuel(t, f, unit(9, 1, StanceAttack, 1), victim)
	mustApply(t, g, 0, "attack:0:0")
	if len(errs) != 1 || !errors.Is(errs[0], ErrBadBuff) {
		t.Fatalf("errs %v", errs)
	}

	// n outside 1-9 is refused and changes nothing.
	for _, n := range []int{0, 10, -1} {
		var err error
		f := &hookFake{onKill: func(api EffectAPI, _ PlayerID, _ Card) { err = api.AddATK(n) }}
		g := effectDuel(t, f, killUnit("dragon", 9, 7, StanceAttack), unit(1, 1, StanceAttack, 1))
		evs := mustApply(t, g, 0, "attack:0:0")
		if !errors.Is(err, ErrBadBuff) || g.fields[0][0].ATKBonus != 0 || typesOf(evs, EvBuff) != nil {
			t.Fatalf("n %d: err %v bonus %d", n, err, g.fields[0][0].ATKBonus)
		}
	}

	// A unit that left the field gains nothing, without an error.
	var err error
	var game *Game
	f = &hookFake{onKill: func(api EffectAPI, _ PlayerID, _ Card) {
		game.fields[0][0] = nil
		err = api.AddATK(1)
	}}
	game = effectDuel(t, f, killUnit("dragon", 9, 7, StanceAttack), unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, game, 0, "attack:0:0")
	if err != nil || typesOf(evs, EvBuff) != nil {
		t.Fatalf("err %v buffs %v", err, typesOf(evs, EvBuff))
	}
}
