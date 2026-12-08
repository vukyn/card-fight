package engine

import (
	"testing"
)

// allyFake also runs a continuous spell's Khi quái của bạn bị phá (AllyDestroyedEffects, EFX-069).
type allyFake struct {
	zoneFake
	calls  []AttackSide
	onAlly func(api EffectAPI, owner PlayerID, c Card, zone int, d AttackSide)
}

func (f *allyFake) OnAllyDestroyed(api EffectAPI, owner PlayerID, c Card, zone int, d AttackSide) {
	f.calls = append(f.calls, d)
	if f.onAlly != nil {
		f.onAlly(api, owner, c, zone, d)
	}
}

func tribulations() Card {
	c := zoneSpell("eighty_one_tribulations", 0, TriggerAllyDestroyed)
	c.Name = "Eighty-One Tribulations"
	return c
}

func monk(id string) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: 1, DEF: 1, Faction: "tay_du"}, Stance: StanceAttack}
}

func TestAllyDestroyedFiresAfterTheUnitsOwnEffects(t *testing.T) {
	g := setup(t)
	f := &allyFake{}
	g.effects = f
	placeZone(g, 0, 1, tribulations())
	u := monk("wukong")
	u.Card.Effects = []Effect{{Trigger: "destroyed"}, {Trigger: "graveyard"}}
	g.setField(0, nil, u)
	g.destroy(0, 1)
	if n := len(g.triggers); n == 0 || g.triggers[n-1].trigger != TriggerAllyDestroyed {
		t.Fatalf("the ally_destroyed link must be raised last, after Bị phá / Xuống mộ: %d links", n)
	}
	g.settle()
	if len(f.calls) != 1 || f.calls[0].ID != "wukong" || f.calls[0].Faction != "tay_du" || f.calls[0].Slot != 1 {
		t.Fatalf("calls = %+v", f.calls)
	}
	var seen bool
	for _, e := range eventsOf(g.Log(), EvEffect) {
		if e.Detail == TriggerAllyDestroyed && e.Zone == "1" && e.Card != nil && e.Card.ID == "eighty_one_tribulations" {
			seen = true
		}
	}
	if !seen {
		t.Fatal("no effect event with detail ally_destroyed and the zone")
	}
}

// Only the spell owner's own field counts; the opponent's destroyed monster fires nothing.
func TestAllyDestroyedOwnFieldOnly(t *testing.T) {
	g := setup(t)
	f := &allyFake{}
	g.effects = f
	placeZone(g, 0, 0, tribulations())
	g.setField(1, monk("enemy"))
	g.destroy(1, 0)
	g.settle()
	if len(f.calls) != 0 {
		t.Fatalf("opponent's destroy fired: %+v", f.calls)
	}
}

// Hiến tế, Thu hồi and a Bất tử save are not destroys.
func TestAllyDestroyedNotOnSacrificeRecallOrSave(t *testing.T) {
	g := setup(t)
	f := &allyFake{}
	g.effects = f
	placeZone(g, 0, 0, tribulations())
	saved := monk("saved")
	saved.Card.Undying = 1
	g.setField(0, monk("a"), monk("b"), saved)
	g.sacrificeUnit(0, 0)
	g.recall(0, 1, RecallHand)
	if !g.battleDestroy(0, 2) {
		t.Fatal("Bất tử did not save")
	}
	g.settle()
	if len(f.calls) != 0 {
		t.Fatalf("fired on a non-destroy: %+v", f.calls)
	}
}

// A token is destroyed too: it fires with no faction.
func TestAllyDestroyedTokenFiresWithoutFaction(t *testing.T) {
	g := setup(t)
	f := &allyFake{}
	g.effects = f
	placeZone(g, 0, 0, tribulations())
	g.setField(0, &Unit{Card: Card{ID: "pearl_token", Name: "Pearl", Token: true}, Stance: StanceDefense})
	g.destroy(0, 0)
	g.settle()
	if len(f.calls) != 1 || f.calls[0].Faction != "" {
		t.Fatalf("calls = %+v", f.calls)
	}
}

// Retire sends the spell to its owner's graveyard with a retire event and no destroy event.
func TestRetireSendsSpellToGraveyardWithoutDestroy(t *testing.T) {
	g := setup(t)
	var first, second error
	f := &allyFake{onAlly: func(api EffectAPI, _ PlayerID, _ Card, _ int, _ AttackSide) {
		first = api.Retire()
		second = api.Retire()
	}}
	g.effects = f
	placeZone(g, 0, 2, tribulations())
	g.setField(0, monk("bajie"))
	mark := len(g.Log())
	g.destroy(0, 0)
	g.settle()
	if first != nil || second == nil {
		t.Fatalf("Retire = %v, second = %v (want ok, then an error)", first, second)
	}
	if g.spells[0][2] != nil {
		t.Fatal("zone not emptied")
	}
	if top := g.discard[0][len(g.discard[0])-1]; top.ID != "eighty_one_tribulations" {
		t.Fatalf("graveyard top = %s", top.ID)
	}
	evs := g.Log()[mark:]
	ret := eventsOf(evs, EvRetire)
	if len(ret) != 1 || ret[0].Zone != "2" || ret[0].Player != 0 || ret[0].Card == nil || ret[0].Card.ID != "eighty_one_tribulations" {
		t.Fatalf("retire events = %+v", ret)
	}
	for _, e := range eventsOf(evs, EvDestroy) {
		if e.Zone != "" {
			t.Fatalf("a zone destroy event was emitted: %+v", e)
		}
	}
}

// Retire works in a live zone's ally_destroyed hook and, since Lua API v73 (EFX-094), its
// turn_start hook; it is refused elsewhere (turn_end here).
func TestRetireRefusedElsewhere(t *testing.T) {
	g := setup(t)
	var err error
	f := &allyFake{}
	f.onZoneEnd = func(api EffectAPI, _ PlayerID, _ Card, _ int) { err = api.Retire() }
	g.effects = f
	placeZone(g, 0, 0, zoneSpell("x", 0, TriggerTurnEnd))
	g.raiseZoneHooks(0, TriggerTurnEnd)
	g.settle()
	if err == nil || g.spells[0][0] == nil {
		t.Fatalf("Retire in on_turn_end: err %v, zone %+v", err, g.spells[0][0])
	}
}

// EFX-094: a continuous spell's Đầu lượt may retire it (Eighty-One Tribulations reaching 9 Nạn).
func TestRetireAtZoneTurnStart(t *testing.T) {
	g := setup(t)
	var err error
	f := &allyFake{}
	f.onZoneStart = func(api EffectAPI, _ PlayerID, _ Card, _ int) { err = api.Retire() }
	g.effects = f
	placeZone(g, 0, 1, zoneSpell("x", 0, TriggerTurnStart))
	mark := len(g.Log())
	g.raiseZoneHooks(0, TriggerTurnStart)
	g.settle()
	if err != nil || g.spells[0][1] != nil || g.discard[0][len(g.discard[0])-1].ID != "x" {
		t.Fatalf("Retire in on_turn_start: err %v, zone %+v", err, g.spells[0][1])
	}
	if ret := eventsOf(g.Log()[mark:], EvRetire); len(ret) != 1 || ret[0].Zone != "1" {
		t.Fatalf("retire events = %+v", ret)
	}
}

func TestTribulationCounterKind(t *testing.T) {
	if CounterMax("tribulation") != 9 {
		t.Fatalf("max = %d, want 9", CounterMax("tribulation"))
	}
	for _, k := range CounterKinds {
		if k.ID == "tribulation" {
			if !k.Zone || k.Label != "Nạn" || k.LabelEN != "Tribulation" {
				t.Fatalf("kind = %+v", k)
			}
			return
		}
	}
	t.Fatal("no tribulation counter kind")
}
