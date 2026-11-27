package engine

import (
	"slices"
	"testing"
)

// equipFake is a castFake that also runs Khi quái được gắn bị phá: each call records the equip, the
// log length at the call and the api's owner, then heals heal HP when heal > 0.
type equipFake struct {
	*castFake
	calls []equipCall
	heal  int
}

type equipCall struct {
	equip  string
	logLen int
	owner  PlayerID
}

func (f *equipFake) OnEquipDestroyed(api EffectAPI, owner PlayerID, equip Card) {
	a := api.(effectAPI)
	f.calls = append(f.calls, equipCall{equip: equip.ID, logLen: len(a.g.log), owner: owner})
	if f.heal > 0 {
		api.Heal(f.heal)
	}
}

var _ EquipEffects = (*equipFake)(nil)

// seedCard is an equip whose only effect is equip_destroyed.
func seedCard(id string) Card {
	return Card{ID: id, Name: "Seed " + id, Type: CardTypeSpell, Spell: SpellEquip, Text: "x",
		Effects: []Effect{{Trigger: TriggerEquipDestroyed, Text: "hồi 4 HP."}}}
}

// equipDuel: seat 0 attacks from slot 0 with atk; seat 1 defends in slot 0 with def, wearing a seed
// equip in each of zones; seat 1's HP is 20 so a heal shows.
func equipDuel(t *testing.T, atk, def int, defender *Unit, zones ...int) (*Game, *equipFake) {
	t.Helper()
	ids := []string{}
	for _, z := range zones {
		ids = append(ids, "seed"+itoaZ(z))
	}
	fx := &equipFake{castFake: newCastFake(ids...)}
	if defender == nil {
		defender = unit(0, def, StanceAttack, 1)
	}
	g := effectDuel(t, fx, unit(atk, 0, StanceAttack, 1), defender)
	for _, z := range zones {
		g.spells[1][z] = &SpellSlot{Card: seedCard("seed" + itoaZ(z)), EquipTo: 0}
	}
	g.hp[1] = 20
	return g, fx
}

func itoaZ(z int) string { return string(rune('0' + z)) }

func TestEquipTriggerFiresOnBattleDestroy(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	fx.heal = 4
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.calls) != 1 || fx.calls[0].equip != "seed0" || fx.calls[0].owner != 1 {
		t.Fatalf("calls %+v", fx.calls)
	}
	var got []string
	for _, e := range evs {
		switch e.Type {
		case EvDestroy, EvEffect, EvHeal:
			got = append(got, string(e.Type)+":"+e.Card.ID+":"+e.Zone+":"+e.Detail)
		}
	}
	want := []string{"destroy:u::", "effect:seed0:0:equip_destroyed", "heal:seed0::", "destroy:seed0:0:"}
	if !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if g.hp[1] != 24-9 {
		// the defender (DEF 0, attack stance ATK 0) takes 9 battle damage first, then heals 4
		t.Fatalf("hp %d, want %d", g.hp[1], 24-9)
	}
}

func TestEquipTriggerNotOnUndyingSave(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, undyingUnit(0, 0, StanceAttack, 1), 0)
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.calls) != 0 || len(eventsOf(evs, EvEffect)) != 0 || g.spells[1][0] == nil {
		t.Fatalf("calls %+v effects %v", fx.calls, eventsOf(evs, EvEffect))
	}
}

func TestEquipTriggerNotOnSacrificeOrReturn(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.sacrificeUnit(1, 0)
	g.setField(1, unit(0, 0, StanceAttack, 1))
	g.spells[1][1] = &SpellSlot{Card: seedCard("seed1"), EquipTo: 0}
	fx.handled["seed1"] = true
	g.returnToHand(1, 0)
	if len(fx.calls) != 0 {
		t.Fatalf("calls %+v", fx.calls)
	}
	if g.spells[1][0] != nil || g.spells[1][1] != nil {
		t.Fatal("equips did not leave with their unit")
	}
}

func TestEquipTriggerSelfDestructAndDirectDestroy(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.selfDestruct(1, 0, SDOwnTurnEnd)
	if len(fx.calls) != 1 {
		t.Fatalf("self-destruct calls %+v", fx.calls)
	}
	// Goblin Trap's destroy branch calls g.destroy directly (summon_trap.go).
	g.setField(1, unit(0, 0, StanceAttack, 1))
	g.spells[1][2] = &SpellSlot{Card: seedCard("seed2"), EquipTo: 0}
	fx.handled["seed2"] = true
	g.destroy(1, 0)
	if len(fx.calls) != 2 || fx.calls[1].equip != "seed2" {
		t.Fatalf("destroy calls %+v", fx.calls)
	}
}

func TestEquipTriggerNotAfterGameOver(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	g.hp[1] = 5
	mustApply(t, g, 0, "attack:0:0")
	if !g.over || len(fx.calls) != 0 {
		t.Fatalf("over %v calls %+v", g.over, fx.calls)
	}
	if g.spells[1][0] != nil || !slices.ContainsFunc(g.discard[1], func(c Card) bool { return c.ID == "seed0" }) {
		t.Fatal("equip not in the graveyard")
	}
}

func TestTwoEquipTriggersInZoneOrder(t *testing.T) {
	g, _ := equipDuel(t, 9, 0, nil, 0, 2)
	evs := mustApply(t, g, 0, "attack:0:0")
	var got []string
	for _, e := range evs {
		if (e.Type == EvEffect || e.Type == EvDestroy) && e.Zone != "" {
			got = append(got, string(e.Type)+":"+e.Zone)
		}
	}
	if !slices.Equal(got, []string{"effect:0", "destroy:0", "effect:2", "destroy:2"}) {
		t.Fatalf("order %v", got)
	}
}

func TestEquipTriggerUnhandledOrNoTriggerSilent(t *testing.T) {
	g, fx := equipDuel(t, 9, 0, nil, 0)
	delete(fx.handled, "seed0")
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(fx.calls) != 0 || len(eventsOf(evs, EvEffect)) != 0 {
		t.Fatalf("unhandled equip fired: %+v", fx.calls)
	}
}
