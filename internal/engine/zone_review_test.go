package engine

import (
	"testing"
)

// zoneCostFake is a zoneFake with a cost hook, for a continuous spell's per_turn cost (EFX-062).
type zoneCostFake struct {
	zoneFake
	cost func(api EffectAPI, c Card, trigger string) bool
}

func (f *zoneCostFake) Cost(api EffectAPI, _ PlayerID, c Card, trigger string) bool {
	return f.cost == nil || f.cost(api, c, trigger)
}

// TestZoneCostReadsItsZone: the cost hook of a zone activation runs with its zone, so it reads and
// uses that zone's counters.
func TestZoneCostReadsItsZone(t *testing.T) {
	g := setup(t)
	var zone, before int
	var used bool
	ran := false
	f := &zoneCostFake{cost: func(api EffectAPI, _ Card, _ string) bool {
		zone, before = api.Zone(), api.ZoneCounter("bolt")
		used = api.UseZoneCounter("bolt")
		return true
	}}
	f.onZoneActivate = func(EffectAPI, PlayerID, Card, int) { ran = true }
	g.effects = f
	s := placeZone(g, 0, 2, crossbow())
	s.Counters = map[string]int{"bolt": 3}
	mustApply(t, g, 0, "activate:zone:2")
	if zone != 2 || before != 3 || !used || s.Counters["bolt"] != 2 || !ran {
		t.Fatalf("cost zone %d before %d used %v after %d ran %v", zone, before, used, s.Counters["bolt"], ran)
	}
}

// TestSetStanceDefenseStaysCastOnly: Boost takes a per_turn choice, SetStanceDefense still only a
// cast choice.
func TestSetStanceDefenseStaysCastOnly(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	perTurn := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerPerTurn}
	if err := perTurn.SetStanceDefense(0); err == nil {
		t.Fatal("SetStanceDefense accepted in a per_turn choice")
	}
	if err := perTurn.Boost(0, 1, 0, g.turn); err != nil {
		t.Fatalf("Boost in a per_turn choice: %v", err)
	}
	if err := perTurn.Boost(3, 1, 0, g.turn); err == nil {
		t.Fatal("Boost accepted an empty slot")
	}
	cast := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
	if err := cast.SetStanceDefense(0); err != nil || g.fields[0][0].Stance != StanceDefense {
		t.Fatalf("SetStanceDefense in a cast choice: %v, stance %v", err, g.fields[0][0].Stance)
	}
}

// TestUnitCallsRefuseZoneKinds: the unit counter calls refuse a zone kind.
func TestUnitCallsRefuseZoneKinds(t *testing.T) {
	for _, kind := range []string{"bolt", "elixir"} {
		g := setup(t)
		u := unit(1, 1, StanceAttack, 1)
		g.setField(0, u)
		kill := effectAPI{g: g, hook: hookKill, owner: 0, card: u.Card, slot: 0, unit: u}
		if err := kill.AddCounter(kind); err == nil {
			t.Fatalf("AddCounter(%s) accepted on a unit", kind)
		}
		cast := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: TriggerCast}
		if err := cast.AddCounterAt(kind, 0); err == nil {
			t.Fatalf("AddCounterAt(%s) accepted on a unit", kind)
		}
		if len(u.Counters) != 0 {
			t.Fatalf("%s: unit counters %v", kind, u.Counters)
		}
	}
}

// TestZoneCallsRefuseUnitKinds: the zone counter calls refuse a unit kind.
func TestZoneCallsRefuseUnitKinds(t *testing.T) {
	for _, kind := range []string{"growth", "good", "evil"} {
		g := setup(t)
		s := placeZone(g, 0, 0, crossbow())
		src := &zoneSource{owner: 0, zone: 0, slot: s}
		start := effectAPI{g: g, hook: hookTurnStart, owner: 0, card: s.Card, slot: -1, trigger: TriggerTurnStart, zone: src}
		if err := start.AddZoneCounter(kind); err == nil {
			t.Fatalf("AddZoneCounter(%s) accepted", kind)
		}
		act := effectAPI{g: g, hook: hookActivate, owner: 0, card: s.Card, slot: -1, trigger: TriggerPerTurn, zone: src}
		if err := act.SetZoneCounter(kind, 1); err == nil {
			t.Fatalf("SetZoneCounter(%s) accepted", kind)
		}
		s.Counters = map[string]int{kind: 1}
		if act.UseZoneCounter(kind) {
			t.Fatalf("UseZoneCounter(%s) used a unit kind", kind)
		}
		s.Counters = nil
		u := unit(1, 1, StanceAttack, 1)
		g.setField(0, u)
		mon := effectAPI{g: g, hook: hookActivate, owner: 0, card: u.Card, slot: 0, unit: u, trigger: TriggerPerTurn}
		if mon.AddSpellCounter("Divine Crossbow", kind) {
			t.Fatalf("AddSpellCounter(%s) accepted", kind)
		}
		if len(s.Counters) != 0 {
			t.Fatalf("%s: zone counters %v", kind, s.Counters)
		}
	}
	// A zone kind still works.
	g := setup(t)
	s := placeZone(g, 0, 0, crossbow())
	start := effectAPI{g: g, hook: hookTurnStart, owner: 0, card: s.Card, slot: -1, trigger: TriggerTurnStart, zone: &zoneSource{owner: 0, zone: 0, slot: s}}
	if err := start.AddZoneCounter("bolt"); err != nil || s.Counters["bolt"] != 1 {
		t.Fatalf("AddZoneCounter(bolt): %v, %v", err, s.Counters)
	}
}

// TestNegatedZoneActivationLosesCostCounter pins the owner decision (2026-11-30): a zone activation
// that is negated has already paid its cost, so a counter spent there stays spent and the effect
// does not run.
func TestNegatedZoneActivationLosesCostCounter(t *testing.T) {
	var calls []string
	ran := false
	g := setup(t)
	f := &zoneCostFake{cost: func(api EffectAPI, _ Card, _ string) bool { return api.UseZoneCounter("elixir") }}
	f.turnStartFake = turnStartFake{hookFake: *chainFake(&calls, true)}
	f.onZoneActivate = func(EffectAPI, PlayerID, Card, int) { ran = true }
	g.effects = f
	s := placeZone(g, 0, 1, zoneSpell("furnace", 0, TriggerPerTurn))
	s.Counters = map[string]int{"elixir": 2}
	setChainTrap(g, 1, 0, chainTrap("t1"))
	mustApply(t, g, 0, "activate:zone:1")
	mustApply(t, g, 1, "choose:trap:0")
	if s.Counters["elixir"] != 1 {
		t.Fatalf("elixir %d after a negated activation, want 1", s.Counters["elixir"])
	}
	if ran {
		t.Fatal("the negated effect ran")
	}
	if !s.Activated {
		t.Fatal("once-per-turn mark not kept")
	}
}
