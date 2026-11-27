package engine

import (
	"reflect"
	"testing"
)

// flyer is a flying monster in attack stance, summoned on turn 1.
func flyer(atk int) *Unit {
	u := unit(atk, 1, StanceAttack, 1)
	u.Card.Flying = true
	return u
}

func TestFlyingAttacksDirectPastMonsters(t *testing.T) {
	g := effectDuel(t, nil, flyer(5), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), nil, unit(1, 1, StanceDefense, 1))
	want := []string{"attack:0:0", "attack:0:2", "attack:0:direct"}
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("attacks %v, want %v", got, want)
	}
}

func TestFlyingBlockedByTaunt(t *testing.T) {
	g := effectDuel(t, nil, flyer(5), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), tauntUnit(StanceDefense))
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("printed taunt: attacks %v", got)
	}

	g = tauntGrantDuel(t)
	g.fields[0][0] = flyer(5)
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("equip taunt: attacks %v", got)
	}
}

func TestNonFlyingNoDirect(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestFlyingEmptyFieldUnchanged(t *testing.T) {
	g := effectDuel(t, nil, flyer(5), nil)
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:direct"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestFlyingDirectDamage(t *testing.T) {
	g := effectDuel(t, nil, flyer(5), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	g.fields[0][0].ATKBonus = 2
	before := g.hp[1]
	mustApply(t, g, 0, "attack:0:direct")
	if g.hp[1] != before-7 {
		t.Fatalf("hp %d -> %d, want -7", before, g.hp[1])
	}
	if g.fields[1][0] == nil {
		t.Fatal("defender destroyed by a direct attack")
	}
}

// directGate is a trap fake whose gate needs an attack target unless allowDirect.
type directGate struct {
	*trapFake
	allowDirect bool
}

func (f *directGate) CanTrigger(_ EffectAPI, _ PlayerID, _ Card, ev AttackInfo) bool {
	return ev.Target != nil || f.allowDirect
}

func TestFlyingDirectOpensNoTargetedTrapWindow(t *testing.T) {
	for _, allow := range []bool{false, true} {
		g, f := trapGame(t, true, 0)
		g.effects = &directGate{trapFake: f, allowDirect: allow}
		g.fields[0][0].Card.Flying = true
		evs := apply(t, g, 0, "attack:0:direct")
		opened := g.decision != nil
		if opened != allow {
			t.Fatalf("allowDirect=%v: window opened=%v", allow, opened)
		}
		if !allow && len(eventsOf(evs, EvAttack)) != 1 {
			t.Fatalf("attack did not resolve: %+v", evs)
		}
	}
}

func TestFlyingExtraAttackKeepsDirect(t *testing.T) {
	u := flyer(5)
	u.ExtraAttacks = 1
	g := effectDuel(t, nil, u, nil)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	want := []string{"attack:0:0", "attack:0:direct"}
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("first attack %v, want %v", got, want)
	}
	mustApply(t, g, 0, "attack:0:direct")
	if g.fields[0][0] == nil {
		t.Fatal("flyer gone after first attack")
	}
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, want) {
		t.Fatalf("second attack %v, want %v", got, want)
	}
}

func TestFlyingDirectSelfDestructAfterAttack(t *testing.T) {
	u := flyer(5)
	u.Card.SelfDestruct = []string{SDAfterAttack}
	g := effectDuel(t, nil, u, nil)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:direct")
	if got := typesOf(evs, EvSelfDestruct); !reflect.DeepEqual(got, []string{"self_destruct(after_attack)"}) {
		t.Fatalf("events %v", got)
	}
	if g.fields[0][0] != nil {
		t.Fatal("flyer still on field")
	}
}

func TestFlyingDirectRecalls(t *testing.T) {
	u := flyer(5)
	u.Card.ID, u.Card.Name, u.Card.Recall = "assassin", "Assassin", true
	g := effectDuel(t, nil, u, nil)
	g.setField(1, unit(1, 1, StanceAttack, 1))
	h, d := len(g.hands[0]), len(g.discard[0])
	evs := mustApply(t, g, 0, "attack:0:direct")
	expectReturned(t, g, evs, h, d)
}
