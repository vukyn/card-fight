package engine

import (
	"reflect"
	"slices"
	"testing"
)

// EFX-076: the Cự Thú group (tag_limit: a field holding a unit with the tag refuses the card;
// summon_free: a free Special Summon to your own field while the opponent holds the tag).
// EFX-077: controller_turn_start runs at the start of the turn of the unit's controller, and
// LoseHP makes that controller lose HP. Owner decisions 2026-12-06.

func kaiju(id string) Card {
	return Card{ID: id, Name: id, ATK: 5, DEF: 6, Tags: []string{"kaiju"}, TagLimit: "kaiju", SummonOpp: &SummonOpp{Sacrifice: 1}, SummonFree: &SummonFree{OppTag: "kaiju"}}
}

func kaijuUnit(id string) *Unit {
	return &Unit{Card: kaiju(id), Stance: StanceAttack, SummonedTurn: 1}
}

func idsOfType(g *Game, p PlayerID, t ActionType) []string {
	var out []string
	for _, a := range g.LegalActions(p) {
		if a.Type == t {
			out = append(out, a.ID)
		}
	}
	return out
}

func TestTagLimitRefusesASecondKaijuOnAField(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{kaiju("serpent")}
	if len(idsOfType(g, 0, ActSummon)) == 0 {
		t.Fatal("an empty field must take a Cự Thú")
	}
	g.setField(0, kaijuUnit("other"))
	if ids := idsOfType(g, 0, ActSummon); len(ids) != 0 {
		t.Fatalf("own field holds a Cự Thú: %v", ids)
	}
	if why := g.specialSummonRefusal(0, kaiju("serpent"), nil); why == "" {
		t.Fatal("a Special Summon onto a field holding a Cự Thú must be refused")
	}
	// A foreign Cự Thú counts for its controller's field.
	g.setField(0)
	foreign := kaijuUnit("theirs")
	foreign.Foreign = true
	g.setField(0, foreign)
	if ids := idsOfType(g, 0, ActSummon); len(ids) != 0 {
		t.Fatalf("a foreign Cự Thú on your field: %v", ids)
	}
}

func TestSummonOppChecksTheTagAfterItsSacrifices(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{kaiju("serpent")}
	g.setField(1, kaijuUnit("theirs"), unit(1, 1, StanceAttack, 1))
	got := idsOfType(g, 0, ActSummonOpp)
	// Only the sets that sacrifice their Cự Thú (slot 0) may land another one.
	want := []string{"summon_opp:0:0:attack:0", "summon_opp:0:0:defense:0", "summon_opp:0:2:attack:0", "summon_opp:0:2:defense:0"}
	if !slices.Equal(got, want) {
		t.Fatalf("ids\n got %v\nwant %v", got, want)
	}
}

func TestSummonFreeListing(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{kaiju("serpent")}
	g.setField(0, nil, unit(1, 1, StanceAttack, 1))
	if ids := idsOfType(g, 0, ActSummonFree); len(ids) != 0 {
		t.Fatalf("the opponent holds no Cự Thú: %v", ids)
	}
	g.setField(1, kaijuUnit("theirs"))
	g.summoned = true // a Special Summon: the turn's summon does not matter
	got := idsOfType(g, 0, ActSummonFree)
	want := []string{"summon_free:0:0:attack", "summon_free:0:0:defense", "summon_free:0:2:attack", "summon_free:0:2:defense"}
	if !slices.Equal(got, want) {
		t.Fatalf("ids\n got %v\nwant %v", got, want)
	}
	// tag_limit still holds on your own field.
	g.fields[0][0] = kaijuUnit("mine")
	if ids := idsOfType(g, 0, ActSummonFree); len(ids) != 0 {
		t.Fatalf("own field holds a Cự Thú: %v", ids)
	}
	g.fields[0][0] = nil
	g.forcePhase(PhaseBattle)
	if ids := idsOfType(g, 0, ActSummonFree); len(ids) != 0 {
		t.Fatalf("battle phase: %v", ids)
	}
}

func TestSummonFreeApply(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{kaiju("serpent"), {ID: "keep", Name: "Keep"}}
	g.setField(1, kaijuUnit("theirs"))
	evs := mustApply(t, g, 0, "summon_free:0:1:defense")
	u := g.fields[0][1]
	if u == nil || u.Card.ID != "serpent" || u.Foreign || u.Stance != StanceDefense || u.SummonedTurn != g.turn {
		t.Fatalf("placed %+v", u)
	}
	if g.summoned {
		t.Fatal("summon_free used the turn's summon")
	}
	if len(g.hands[0]) != 1 || g.hands[0][0].ID != "keep" {
		t.Fatalf("hand %v", g.hands[0])
	}
	var sum *Event
	for i := range evs {
		if evs[i].Type == EvSummon {
			sum = &evs[i]
		}
	}
	if sum == nil || sum.Player != 0 || sum.Normal || sum.Foreign || sum.Detail != "defense" {
		t.Fatalf("summon event %+v", sum)
	}
	if g.decision != nil {
		t.Fatalf("a window opened: %+v", g.decision)
	}
}

// controllerFake runs controller_turn_start (ControllerTurnStartEffects).
type controllerFake struct {
	hookFake
	on func(api EffectAPI, owner PlayerID, c Card)
}

func (f *controllerFake) OnControllerTurnStart(api EffectAPI, owner PlayerID, c Card) {
	if f.on != nil {
		f.on(api, owner, c)
	}
}

func giantUnit(foreign bool) *Unit {
	return &Unit{Card: Card{ID: "giant", Name: "Giant", ATK: 6, DEF: 6, Effects: []Effect{{Trigger: TriggerControllerTurnStart}}}, Stance: StanceAttack, SummonedTurn: 1, Foreign: foreign}
}

func TestControllerTurnStartHitsItsController(t *testing.T) {
	var ran []string
	var lost int
	g := setup(t)
	g.effects = &controllerFake{on: func(api EffectAPI, owner PlayerID, c Card) {
		ran = append(ran, string(rune('0'+owner))+":"+c.ID)
		lost = api.LoseHP(2)
	}}
	// Seat 0 owns the giant on seat 1's field: it fires at seat 1's turn start and hits seat 1.
	g.setField(1, giantUnit(true))
	mustApply(t, g, 0, "end_turn")
	if want := []string{"0:giant"}; !reflect.DeepEqual(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	if lost != 2 || g.hp[1] != g.rules.StartHP-2 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("lost %d hp %v", lost, g.hp)
	}
	// Seat 1 ends its turn: seat 0 controls nothing, nothing fires.
	ran = nil
	g.phase = PhaseMain1
	mustApply(t, g, 1, "end_turn")
	if len(ran) != 0 {
		t.Fatalf("ran at the owner's turn start: %v", ran)
	}
}

func TestControllerTurnStartOnItsOwnersField(t *testing.T) {
	g := setup(t)
	g.effects = &controllerFake{on: func(api EffectAPI, _ PlayerID, _ Card) { api.LoseHP(3) }}
	g.setField(1, giantUnit(false))
	mustApply(t, g, 0, "end_turn")
	if g.hp[1] != g.rules.StartHP-3 || g.hp[0] != g.rules.StartHP {
		t.Fatalf("hp %v", g.hp)
	}
}

func TestLoseHPOnlyInControllerTurnStart(t *testing.T) {
	var lost = -1
	g := setup(t)
	g.effects = &turnStartFake{onTurnStart: func(api EffectAPI, _ PlayerID, _ Card) { lost = api.LoseHP(2) }}
	g.setField(1, turnStartUnit("drummer"))
	mustApply(t, g, 0, "end_turn")
	if lost != 0 || g.hp[1] != g.rules.StartHP {
		t.Fatalf("lost %d hp %v", lost, g.hp)
	}
}

func TestLoseHPCanEndTheGame(t *testing.T) {
	g := setup(t)
	g.effects = &controllerFake{on: func(api EffectAPI, _ PlayerID, _ Card) { api.LoseHP(2) }}
	g.setField(1, giantUnit(true))
	g.hp[1] = 2
	mustApply(t, g, 0, "end_turn")
	if !g.over || g.winner != 0 {
		t.Fatalf("over %v winner %v hp %v", g.over, g.winner, g.hp)
	}
}
