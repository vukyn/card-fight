package engine

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// zoneFake is a turnStartFake that also runs continuous-spell zone hooks (ZoneEffects, EFX-062).
// A nil hook does nothing; a nil gate is open.
type zoneFake struct {
	turnStartFake
	onZoneStart    func(api EffectAPI, owner PlayerID, c Card, zone int)
	onZoneEnd      func(api EffectAPI, owner PlayerID, c Card, zone int)
	onZoneActivate func(api EffectAPI, owner PlayerID, c Card, zone int)
	canZone        func(api EffectAPI, owner PlayerID, c Card, zone int) bool
}

func (f *zoneFake) OnZoneTurnStart(api EffectAPI, owner PlayerID, c Card, zone int) {
	if f.onZoneStart != nil {
		f.onZoneStart(api, owner, c, zone)
	}
}

func (f *zoneFake) OnZoneTurnEnd(api EffectAPI, owner PlayerID, c Card, zone int) {
	if f.onZoneEnd != nil {
		f.onZoneEnd(api, owner, c, zone)
	}
}

func (f *zoneFake) OnZoneActivate(api EffectAPI, owner PlayerID, c Card, zone int) {
	if f.onZoneActivate != nil {
		f.onZoneActivate(api, owner, c, zone)
	}
}

func (f *zoneFake) CanActivateZone(api EffectAPI, owner PlayerID, c Card, zone int) bool {
	return f.canZone == nil || f.canZone(api, owner, c, zone)
}

// zoneSpell is a continuous spell with effects on the given triggers; turns 0 = never expires.
func zoneSpell(id string, turns int, triggers ...string) Card {
	c := Card{ID: id, Name: id, Type: CardTypeSpell, Spell: SpellContinuous, Text: "x", Continuous: ContinuousStats{Turns: turns}}
	for _, tr := range triggers {
		c.Effects = append(c.Effects, Effect{Trigger: tr, Text: "x"})
	}
	return c
}

// crossbow is the Divine Crossbow shape: never expires, one per field, enters with 1 bolt.
func crossbow() Card {
	c := zoneSpell("divine_crossbow", 0, TriggerTurnStart, TriggerPerTurn)
	c.Name = "Divine Crossbow"
	c.OnePerField = true
	c.CountersStart = map[string]int{"bolt": 1}
	return c
}

// placeZone puts c, resolved, in p's zone z.
func placeZone(g *Game, p PlayerID, z int, c Card) *SpellSlot {
	s := &SpellSlot{Card: c, EquipTo: -1, TurnsLeft: c.Continuous.Turns}
	g.spells[p][z] = s
	return s
}

// zoneCounterEvents lists every counter event as "<zone>:<kind>=<amount>"; a slot event fails.
func zoneCounterEvents(t *testing.T, evs []Event) []string {
	t.Helper()
	var out []string
	for _, e := range eventsOf(evs, EvCounter) {
		if e.Slot != nil {
			t.Fatalf("zone counter event carries a slot: %+v", e)
		}
		out = append(out, e.Zone+":"+e.Detail+"="+itoa(e.Amount))
	}
	return out
}

func TestZoneCountersStartAndCap(t *testing.T) {
	g := setup(t)
	var errs []error
	var used []bool
	var reads []int
	g.effects = &zoneFake{onZoneActivate: func(api EffectAPI, _ PlayerID, _ Card, _ int) {
		for range 6 {
			errs = append(errs, api.AddZoneCounter("bolt"))
		}
		reads = append(reads, api.ZoneCounter("bolt"))
		used = append(used, api.UseZoneCounter("bolt"))
		reads = append(reads, api.ZoneCounter("bolt"))
		errs = append(errs, api.SetZoneCounter("bolt", 1))
		reads = append(reads, api.ZoneCounter("bolt"))
		used = append(used, api.UseZoneCounter("bolt"), api.UseZoneCounter("bolt"))
		if err := api.SetZoneCounter("bolt", 6); err == nil {
			t.Error("SetZoneCounter above the max accepted")
		}
		if err := api.AddZoneCounter("nope"); err == nil {
			t.Error("unknown kind accepted")
		}
	}}
	g.hands[0] = []Card{crossbow()}
	evs := mustApply(t, g, 0, "cast:0")
	s := g.spells[0][0]
	if s == nil || s.Counters["bolt"] != 1 {
		t.Fatalf("zone 0 after cast %+v", s)
	}
	if got := zoneCounterEvents(t, evs); !reflect.DeepEqual(got, []string{"0:bolt=1"}) {
		t.Fatalf("cast counter events %v", got)
	}
	evs = mustApply(t, g, 0, "activate:zone:0")
	for _, err := range errs {
		if err != nil {
			t.Fatalf("errs %v", errs)
		}
	}
	if want := []int{5, 4, 1}; !reflect.DeepEqual(reads, want) {
		t.Fatalf("reads %v, want %v", reads, want)
	}
	if want := []bool{true, true, false}; !reflect.DeepEqual(used, want) {
		t.Fatalf("uses %v, want %v", used, want)
	}
	want := []string{"0:bolt=2", "0:bolt=3", "0:bolt=4", "0:bolt=5", "0:bolt=4", "0:bolt=1", "0:bolt=0"}
	if got := zoneCounterEvents(t, evs); !reflect.DeepEqual(got, want) {
		t.Fatalf("counter events %v, want %v", got, want)
	}
	if n := s.Counters["bolt"]; n != 0 {
		t.Fatalf("bolt %d", n)
	}
	if counterMax("bolt") != 5 || counterMax("elixir") != 3 || counterMax("growth") != 2 || counterMax("nope") != 0 {
		t.Fatalf("maxes bolt %d elixir %d growth %d", counterMax("bolt"), counterMax("elixir"), counterMax("growth"))
	}
	// Elixir caps at 3.
	g2 := setup(t)
	g2.effects = &zoneFake{onZoneActivate: func(api EffectAPI, _ PlayerID, _ Card, _ int) {
		for range 5 {
			_ = api.AddZoneCounter("elixir")
		}
	}}
	f := placeZone(g2, 0, 1, zoneSpell("furnace", 3, TriggerPerTurn))
	mustApply(t, g2, 0, "activate:zone:1")
	if f.Counters["elixir"] != 3 {
		t.Fatalf("elixir %d", f.Counters["elixir"])
	}
}

func TestZoneTurnStartAfterMonsters(t *testing.T) {
	var ran []string
	g := setup(t)
	g.effects = &zoneFake{
		turnStartFake: turnStartFake{onTurnStart: func(api EffectAPI, owner PlayerID, c Card) {
			ran = append(ran, "unit:"+c.ID)
			if api.Zone() != -1 {
				t.Errorf("monster hook Zone() %d", api.Zone())
			}
		}},
		onZoneStart: func(api EffectAPI, owner PlayerID, c Card, zone int) {
			ran = append(ran, "zone:"+itoa(int(owner))+":"+itoa(zone))
			if api.Zone() != zone {
				t.Errorf("Zone() %d, want %d", api.Zone(), zone)
			}
			if err := api.AddZoneCounter("bolt"); err != nil {
				t.Errorf("AddZoneCounter: %v", err)
			}
			if api.UseZoneCounter("bolt") {
				t.Error("UseZoneCounter allowed in turn_start")
			}
			if err := api.SetZoneCounter("bolt", 1); err == nil {
				t.Error("SetZoneCounter allowed in turn_start")
			}
		},
	}
	placeZone(g, 0, 0, zoneSpell("mine", 0, TriggerTurnStart))
	placeZone(g, 1, 2, zoneSpell("b", 0, TriggerTurnStart))
	placeZone(g, 1, 0, zoneSpell("a", 0, TriggerTurnStart))
	placeZone(g, 1, 1, zoneSpell("other", 0, TriggerPerTurn))
	g.setField(1, turnStartUnit("u"))
	evs := mustApply(t, g, 0, "end_turn")
	if want := []string{"unit:u", "zone:1:0", "zone:1:2"}; !reflect.DeepEqual(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	got := typesOf(evs, EvEffect, EvPhaseStart)
	want := []string{"phase_start(end)", "phase_start(draw)", "effect(turn_start)", "effect(turn_start)", "effect(turn_start)", "phase_start(main1)"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	for _, e := range eventsOf(evs, EvEffect)[1:] {
		if e.Zone == "" || e.Slot != nil {
			t.Fatalf("zone effect event %+v", e)
		}
	}
	if g.spells[1][0].Counters["bolt"] != 1 || g.spells[1][2].Counters["bolt"] != 1 {
		t.Fatal("turn_start counters missing")
	}

	// Game over in a monster's Đầu lượt stops the zone hooks.
	ran = nil
	g = setup(t)
	g.effects = &zoneFake{
		turnStartFake: turnStartFake{onTurnStart: func(api EffectAPI, _ PlayerID, c Card) {
			ran = append(ran, "unit:"+c.ID)
			api.Damage(9)
		}},
		onZoneStart: func(_ EffectAPI, _ PlayerID, c Card, _ int) { ran = append(ran, "zone:"+c.ID) },
	}
	g.hp[0] = 3
	placeZone(g, 1, 0, zoneSpell("a", 0, TriggerTurnStart))
	g.setField(1, turnStartUnit("u"))
	mustApply(t, g, 0, "end_turn")
	if !g.over || !reflect.DeepEqual(ran, []string{"unit:u"}) {
		t.Fatalf("over %v ran %v", g.over, ran)
	}
}

func TestZoneTurnEndBeforeUpkeepTick(t *testing.T) {
	var ran []string
	var seenTurns int
	g := setup(t)
	g.effects = &zoneFake{
		turnStartFake: turnStartFake{hookFake: hookFake{onTurnEnd: func(_ EffectAPI, _ PlayerID, c Card) {
			ran = append(ran, "unit:"+c.ID)
		}}},
		onZoneEnd: func(api EffectAPI, _ PlayerID, c Card, zone int) {
			ran = append(ran, "zone:"+c.ID+":"+itoa(zone))
			seenTurns = g.spells[0][zone].TurnsLeft
			if err := api.AddZoneCounter("elixir"); err != nil {
				t.Errorf("AddZoneCounter: %v", err)
			}
		},
	}
	g.setField(0, &Unit{Card: Card{ID: "u", Name: "u", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: TriggerTurnEnd}}}, Stance: StanceAttack, SummonedTurn: 1})
	s := placeZone(g, 0, 2, zoneSpell("furnace", 2, TriggerTurnEnd))
	placeZone(g, 1, 0, zoneSpell("theirs", 2, TriggerTurnEnd))
	evs := mustApply(t, g, 0, "end_turn")
	if want := []string{"unit:u", "zone:furnace:2"}; !reflect.DeepEqual(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	if seenTurns != 2 || s.TurnsLeft != 1 || s.Counters["elixir"] != 1 {
		t.Fatalf("hook saw %d turns, now %d, elixir %d", seenTurns, s.TurnsLeft, s.Counters["elixir"])
	}
	got := typesOf(evs, EvEffect, EvCounter)
	if want := []string{"effect(turn_end)", "effect(turn_end)", "counter(elixir)"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

func TestActivateZoneOncePerTurn(t *testing.T) {
	var ran []int
	var dealt int
	g := setup(t)
	g.effects = &zoneFake{onZoneActivate: func(api EffectAPI, _ PlayerID, _ Card, zone int) {
		ran = append(ran, zone, api.Zone())
		dealt = api.Damage(12)
	}}
	s := placeZone(g, 0, 1, zoneSpell("bow", 0, TriggerPerTurn))
	placeZone(g, 1, 1, zoneSpell("theirs", 0, TriggerPerTurn))
	if ids := actionIDs(g, 0, "activate:"); !reflect.DeepEqual(ids, []string{"activate:zone:1"}) {
		t.Fatalf("activations %v", ids)
	}
	evs := mustApply(t, g, 0, "activate:zone:1")
	if !reflect.DeepEqual(ran, []int{1, 1}) || dealt != 12 || g.hp[1] != 18 {
		t.Fatalf("ran %v dealt %d hp %v", ran, dealt, g.hp)
	}
	acts := eventsOf(evs, EvActivate)
	if len(acts) != 1 || acts[0].Zone != "1" || acts[0].Slot != nil {
		t.Fatalf("activate events %+v", acts)
	}
	if got := typesOf(evs, EvActivate, EvEffect); !reflect.DeepEqual(got, []string{"activate", "effect(per_turn)"}) {
		t.Fatalf("events %v", got)
	}
	if !s.Activated || hasActionID(g, 0, "activate:zone:1") {
		t.Fatalf("mark %v, legal again %v", s.Activated, hasActionID(g, 0, "activate:zone:1"))
	}
	mustApply(t, g, 0, "end_turn")
	if !s.Activated {
		t.Fatal("mark reset at the opponent's turn start")
	}
	mustApply(t, g, 1, "end_turn")
	if s.Activated || !hasActionID(g, 0, "activate:zone:1") {
		t.Fatalf("mark %v after own turn start", s.Activated)
	}
}

func TestActivateZoneGate(t *testing.T) {
	g := setup(t)
	var gateZone int
	g.effects = &zoneFake{canZone: func(api EffectAPI, _ PlayerID, _ Card, zone int) bool {
		gateZone = api.Zone()
		return api.ZoneCounter("bolt") >= 1
	}}
	s := placeZone(g, 0, 2, zoneSpell("bow", 0, TriggerPerTurn))
	if hasActionID(g, 0, "activate:zone:2") {
		t.Fatal("listed with the gate closed")
	}
	s.Counters = map[string]int{"bolt": 1}
	if !hasActionID(g, 0, "activate:zone:2") {
		t.Fatal("not listed with the gate open")
	}
	if gateZone != 2 {
		t.Fatalf("gate Zone() %d", gateZone)
	}
}

func TestActivateZoneOnlyInMain(t *testing.T) {
	g := setup(t)
	g.effects = &zoneFake{}
	placeZone(g, 0, 0, zoneSpell("bow", 0, TriggerPerTurn))
	if !hasActionID(g, 0, "activate:zone:0") {
		t.Fatal("not legal in main1")
	}
	g.forcePhase(PhaseMain2)
	if !hasActionID(g, 0, "activate:zone:0") {
		t.Fatal("not legal in main2")
	}
	g.forcePhase(PhaseBattle)
	if hasActionID(g, 0, "activate:zone:0") {
		t.Fatal("legal in battle")
	}
	g.forcePhase(PhaseMain1)
	if hasActionID(g, 1, "activate:zone:0") {
		t.Fatal("legal for the opponent")
	}
	g.effects.(*zoneFake).options = []ChoiceOption{{ID: "a", Label: "A", LabelEN: "A"}}
	g.QueueStepOfferForTest(0, perTurnCard("owl"), TriggerPerTurn, "", false)
	if g.decision == nil || hasActionID(g, 0, "activate:zone:0") {
		t.Fatalf("legal with a decision open (%+v)", g.decision)
	}
	// A pending (unresolved) spell and a spell without per_turn never activate.
	g2 := setup(t)
	g2.effects = &zoneFake{}
	placeZone(g2, 0, 0, zoneSpell("bow", 0, TriggerPerTurn)).Pending = true
	placeZone(g2, 0, 1, zoneSpell("start", 0, TriggerTurnStart))
	if ids := actionIDs(g2, 0, "activate:"); len(ids) != 0 {
		t.Fatalf("activations %v", ids)
	}
}

func TestNegatedZoneActivationKeepsMark(t *testing.T) {
	var calls []string
	g := setup(t)
	g.effects = &zoneFake{
		turnStartFake:  turnStartFake{hookFake: *chainFake(&calls, true)},
		onZoneActivate: func(_ EffectAPI, _ PlayerID, c Card, _ int) { calls = append(calls, "zone:"+c.ID) },
	}
	s := placeZone(g, 0, 1, zoneSpell("bow", 0, TriggerPerTurn))
	setChainTrap(g, 1, 0, chainTrap("t1"))
	mustApply(t, g, 0, "activate:zone:1")
	if g.decision == nil {
		t.Fatal("no chain window on a zone activation")
	}
	evs := mustApply(t, g, 1, "choose:trap:0")
	if neg := eventsOf(evs, EvNegate); len(neg) != 1 || neg[0].Player != 0 {
		t.Fatalf("negate events %+v", neg)
	}
	if !reflect.DeepEqual(calls, []string{"chain:t1"}) {
		t.Fatalf("calls %v: the negated hook ran", calls)
	}
	if !s.Activated || hasActionID(g, 0, "activate:zone:1") {
		t.Fatal("once-per-turn mark not kept")
	}
}

// TestNegatedZoneShotKeepsBoltsAndDealsNothing (EFX-062): a Crossbow-shaped activation that is
// negated deals no damage and leaves the counters as they were; unanswered, it fires and resets.
func TestNegatedZoneShotKeepsBoltsAndDealsNothing(t *testing.T) {
	shot := func(api EffectAPI, _ PlayerID, _ Card, _ int) {
		api.Damage(api.ZoneCounter("bolt"))
		_ = api.SetZoneCounter("bolt", 1)
	}
	build := func(calls *[]string, negate bool) (*Game, *SpellSlot) {
		g := setup(t)
		g.effects = &zoneFake{turnStartFake: turnStartFake{hookFake: *chainFake(calls, negate)}, onZoneActivate: shot}
		s := placeZone(g, 0, 0, zoneSpell("bow", 0, TriggerPerTurn))
		s.Counters = map[string]int{"bolt": 3}
		setChainTrap(g, 1, 0, chainTrap("t1"))
		return g, s
	}
	var calls []string
	g, s := build(&calls, true)
	hp := g.hp[1]
	mustApply(t, g, 0, "activate:zone:0")
	mustApply(t, g, 1, "choose:trap:0")
	if g.hp[1] != hp || s.Counters["bolt"] != 3 {
		t.Fatalf("negated shot: HP %d (was %d) bolts %d, want untouched and 3", g.hp[1], hp, s.Counters["bolt"])
	}
	g, s = build(&calls, false)
	hp = g.hp[1]
	mustApply(t, g, 0, "activate:zone:0")
	mustApply(t, g, 1, "choose:skip")
	if g.hp[1] != hp-3 || s.Counters["bolt"] != 1 {
		t.Fatalf("unanswered shot: HP %d (was %d) bolts %d, want -3 and 1", g.hp[1], hp, s.Counters["bolt"])
	}
}

func TestZoneStateClearedOnLeave(t *testing.T) {
	g := setup(t)
	g.effects = &zoneFake{}
	s := placeZone(g, 0, 0, zoneSpell("bow", 0, TriggerPerTurn))
	s.Counters = map[string]int{"bolt": 3}
	s.Activated = true
	g.destroySpellZone(0, 0)
	if g.spells[0][0] != nil {
		t.Fatal("zone not emptied")
	}
	g.hands[0] = []Card{zoneSpell("bow", 0, TriggerPerTurn)}
	mustApply(t, g, 0, "cast:0")
	n := g.spells[0][0]
	if n == nil || len(n.Counters) != 0 || n.Activated {
		t.Fatalf("new spell %+v", n)
	}
	if !hasActionID(g, 0, "activate:zone:0") {
		t.Fatal("new copy cannot activate")
	}
	if v := g.View(0).Me.Spells[0]; v.CounterView != nil || v.Activated {
		t.Fatalf("view %+v", v)
	}
}

func TestOnePerFieldBlocksSecondCast(t *testing.T) {
	g := setup(t)
	g.effects = &zoneFake{}
	placeZone(g, 0, 0, crossbow())
	placeZone(g, 1, 0, crossbow())
	g.hands[0] = []Card{crossbow(), zoneSpell("furnace", 3, TriggerPerTurn)}
	if hasActionID(g, 0, "cast:0") {
		t.Fatal("second Divine Crossbow castable")
	}
	if !hasActionID(g, 0, "cast:1") {
		t.Fatal("another continuous spell blocked")
	}
	// The opponent's copy never blocks.
	g2 := setup(t)
	g2.effects = &zoneFake{}
	placeZone(g2, 1, 0, crossbow())
	g2.hands[0] = []Card{crossbow()}
	if !hasActionID(g2, 0, "cast:0") {
		t.Fatal("the opponent's copy blocks the cast")
	}
	// A pending copy blocks too.
	mustApply(t, g2, 0, "cast:0")
	g2.hands[0] = []Card{crossbow()}
	if hasActionID(g2, 0, "cast:0") {
		t.Fatal("castable beside an own copy")
	}
}

func TestOnePerFieldAfterLeave(t *testing.T) {
	g := setup(t)
	g.effects = &zoneFake{}
	placeZone(g, 0, 1, crossbow())
	g.hands[0] = []Card{crossbow()}
	if hasActionID(g, 0, "cast:0") {
		t.Fatal("castable while one is on the field")
	}
	g.destroySpellZone(0, 1)
	if !hasActionID(g, 0, "cast:0") {
		t.Fatal("not castable once the first left")
	}
	mustApply(t, g, 0, "cast:0")
	if s := g.spells[0][0]; s == nil || s.Counters["bolt"] != 1 {
		t.Fatalf("recast %+v", s)
	}
}

func TestContinuousWithoutTurnsNeverExpires(t *testing.T) {
	g := setup(t)
	g.effects = &zoneFake{}
	g.hands[0] = []Card{crossbow()}
	mustApply(t, g, 0, "cast:0")
	for i := 0; i < 6; i++ {
		p := g.current
		evs := mustApply(t, g, p, "end_turn")
		if d := eventsOf(evs, EvDestroy); len(d) != 0 {
			t.Fatalf("destroy events %+v", d)
		}
		for g.decision != nil || g.mustDiscard() {
			if g.mustDiscard() {
				mustApply(t, g, g.current, "discard:0")
				continue
			}
			t.Fatalf("decision %+v", g.decision)
		}
	}
	if s := g.spells[0][0]; s == nil || s.Card.ID != "divine_crossbow" || s.TurnsLeft != 0 {
		t.Fatalf("zone 0 %+v", s)
	}
}

func TestAddSpellCounterByName(t *testing.T) {
	var got []bool
	var reads []int
	g := setup(t)
	turtle := perTurnCard("golden_turtle")
	g.effects = &zoneFake{turnStartFake: turnStartFake{hookFake: hookFake{
		onActivate: func(api EffectAPI, _ PlayerID, _ Card) {
			got = append(got, api.AddSpellCounter("Divine Crossbow", "bolt"), api.AddSpellCounter("Nothing", "bolt"))
			reads = append(reads, api.SpellCounter("Divine Crossbow", "bolt"), api.SpellCounter("Nothing", "bolt"))
		},
		onTurnEnd: func(api EffectAPI, _ PlayerID, _ Card) {
			got = append(got, api.AddSpellCounter("Divine Crossbow", "bolt"))
		},
	}}}
	g.setField(0, &Unit{Card: turtle, Stance: StanceDefense, SummonedTurn: 1})
	s := placeZone(g, 0, 2, crossbow())
	s.Counters = map[string]int{"bolt": 1}
	theirs := placeZone(g, 1, 0, crossbow())
	theirs.Counters = map[string]int{"bolt": 4}
	evs := mustApply(t, g, 0, "activate:field:0")
	if !reflect.DeepEqual(got, []bool{true, false}) || !reflect.DeepEqual(reads, []int{2, 0}) {
		t.Fatalf("adds %v reads %v", got, reads)
	}
	if c := zoneCounterEvents(t, evs); !reflect.DeepEqual(c, []string{"2:bolt=2"}) {
		t.Fatalf("counter events %v", c)
	}
	if theirs.Counters["bolt"] != 4 {
		t.Fatal("the opponent's crossbow changed")
	}
	// At the max: false, nothing changes.
	s.Counters["bolt"] = 5
	g.fields[0][0].Activated = false
	got, reads = nil, nil
	mustApply(t, g, 0, "activate:field:0")
	if got[0] || s.Counters["bolt"] != 5 || reads[0] != 5 {
		t.Fatalf("at max adds %v reads %v", got, reads)
	}
	// Outside a monster per_turn activation: false.
	s.Counters["bolt"] = 1
	g.fields[0][0].Card.Effects = []Effect{{Trigger: TriggerTurnEnd}}
	got = nil
	mustApply(t, g, 0, "end_turn")
	if len(got) != 1 || got[0] || s.Counters["bolt"] != 1 {
		t.Fatalf("turn_end adds %v bolt %d", got, s.Counters["bolt"])
	}
}

func TestZoneCountersInBothViews(t *testing.T) {
	g := setup(t)
	s := placeZone(g, 0, 1, crossbow())
	s.Counters = map[string]int{"bolt": 2}
	s.Activated = true
	want := []UnitCounter{{Kind: "bolt", Label: "Bolt", Count: 2}}
	for _, v := range []PlayerView{g.View(0), g.View(1)} {
		side := v.Me
		if v.You == 1 {
			side = v.Opponent
		}
		z := side.Spells[1]
		if z == nil || !reflect.DeepEqual(z.CounterView, want) || !z.Activated {
			t.Fatalf("seat %d zone %+v", v.You, z)
		}
		b, err := json.Marshal(z)
		if err != nil {
			t.Fatal(err)
		}
		if js := string(b); !strings.Contains(js, `"counters":[{"kind":"bolt","label":"Bolt","count":2}]`) || !strings.Contains(js, `"activated":true`) {
			t.Fatalf("seat %d json %s", v.You, js)
		}
	}
	// No counters and no mark: both keys omitted.
	s.Counters, s.Activated = nil, false
	b, _ := json.Marshal(g.View(1).Opponent.Spells[1])
	if js := string(b); strings.Contains(js, `"counters"`) || strings.Contains(js, `"activated"`) {
		t.Fatalf("json %s", js)
	}
}

func TestUnitCountersStillCapAtTwo(t *testing.T) {
	for _, kind := range []string{"growth", "good", "evil"} {
		g := setup(t)
		u := unit(1, 1, StanceAttack, 1)
		g.setField(0, u)
		api := effectAPI{g: g, hook: hookKill, owner: 0, card: u.Card, slot: 0, unit: u}
		for range 4 {
			if err := api.AddCounter(kind); err != nil {
				t.Fatal(err)
			}
		}
		if u.Counters[kind] != 2 {
			t.Fatalf("%s: %d", kind, u.Counters[kind])
		}
	}
}

func TestBoostInPerTurnChoice(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(g *Game)
		action  string
		zone    int
	}{
		{"monster", func(g *Game) {
			g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
		}, "activate:field:0", -1},
		{"zone", func(g *Game) {
			g.setField(0, unit(2, 2, StanceAttack, 1))
			placeZone(g, 0, 2, zoneSpell("furnace", 3, TriggerPerTurn))
		}, "activate:zone:2", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var boostErr error
			zone := -9
			g := setup(t)
			f := &zoneFake{
				onZoneActivate: func(api EffectAPI, _ PlayerID, _ Card, _ int) { api.Offer("", false) },
			}
			f.onActivate = func(api EffectAPI, _ PlayerID, _ Card) { api.Offer("", false) }
			f.options = []ChoiceOption{{ID: "atk", Label: "ATK", LabelEN: "ATK"}}
			f.onChoice = func(api EffectAPI, _ PlayerID, _ Card, _ string) {
				zone = api.Zone()
				boostErr = api.Boost(0, 2, 0, api.Turn())
			}
			g.effects = f
			tc.prepare(g)
			mustApply(t, g, 0, tc.action)
			mustApply(t, g, 0, "choose:atk")
			if boostErr != nil {
				t.Fatalf("Boost: %v", boostErr)
			}
			if zone != tc.zone {
				t.Fatalf("choice Zone() %d, want %d", zone, tc.zone)
			}
			if u := g.fields[0][0]; len(u.Mods) != 1 || u.Mods[0].ATK != 2 {
				t.Fatalf("mods %+v", u.Mods)
			}
		})
	}
	// Still refused in a choice of another trigger.
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	api := effectAPI{g: g, hook: hookChoice, owner: 0, slot: -1, trigger: "destroyed"}
	if err := api.Boost(0, 2, 0, g.turn); err == nil {
		t.Fatal("Boost accepted in a destroyed choice")
	}
}

// envZoneFake runs monster and environment Đầu lượt, Đầu lượt của đối thủ and zone hooks together.
type envZoneFake struct {
	zoneFake
	onOppTurnStart func(api EffectAPI, owner PlayerID, c Card)
}

func (f *envZoneFake) OnOppTurnStart(api EffectAPI, owner PlayerID, c Card) {
	if f.onOppTurnStart != nil {
		f.onOppTurnStart(api, owner, c)
	}
}

// TestZoneTurnStartAfterEnvTurnStart: at a turn start the monsters' Đầu lượt run first, then the
// environments' turn_start and opp_turn_start (EFX-071), then the continuous spells' turn_start
// (EFX-062), all before Main 1.
func TestZoneTurnStartAfterEnvTurnStart(t *testing.T) {
	var ran []string
	tag := func(owner PlayerID, id, what string) { ran = append(ran, string(rune('0'+owner))+":"+id+":"+what) }
	g := setup(t)
	g.effects = &envZoneFake{
		zoneFake: zoneFake{
			turnStartFake: turnStartFake{onTurnStart: func(_ EffectAPI, owner PlayerID, c Card) { tag(owner, c.ID, "turn_start") }},
			onZoneStart:   func(_ EffectAPI, owner PlayerID, c Card, _ int) { tag(owner, c.ID, "zone_turn_start") },
		},
		onOppTurnStart: func(_ EffectAPI, owner PlayerID, c Card) { tag(owner, c.ID, "opp_turn_start") },
	}
	g.setField(1, turnStartUnit("m"))
	g.envs[0] = turnEnv("env0", TriggerOppTurnStart)
	g.envs[1] = turnEnv("env1", TriggerTurnStart)
	placeZone(g, 1, 0, zoneSpell("bow", 0, TriggerTurnStart))
	placeZone(g, 0, 0, zoneSpell("foe_bow", 0, TriggerTurnStart))
	evs := mustApply(t, g, 0, "end_turn")
	want := []string{"1:m:turn_start", "1:env1:turn_start", "0:env0:opp_turn_start", "1:bow:zone_turn_start"}
	if !reflect.DeepEqual(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	if g.phase != PhaseMain1 {
		t.Fatalf("phase %s, want main1", g.phase)
	}
	got := typesOf(evs, EvEffect, EvPhaseStart)
	if want := []string{"phase_start(end)", "phase_start(draw)", "effect(turn_start)", "effect(turn_start)", "effect(opp_turn_start)", "effect(turn_start)", "phase_start(main1)"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}
