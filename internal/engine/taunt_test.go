package engine

import (
	"reflect"
	"testing"
)

// tauntUnit is a 1/1 taunt monster in the given stance, summoned on turn 1.
func tauntUnit(st Stance) *Unit {
	u := unit(1, 1, st, 1)
	u.Card.Taunt = true
	return u
}

// attackIDs lists the attack action ids p can take.
func attackIDs(g *Game, p PlayerID) []string {
	var ids []string
	for _, a := range g.LegalActions(p) {
		if a.Type == ActAttack {
			ids = append(ids, a.ID)
		}
	}
	return ids
}

func TestTauntRestrictsTargets(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), tauntUnit(StanceAttack), unit(1, 1, StanceAttack, 1))
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestTauntDefenseStanceCounts(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), tauntUnit(StanceDefense), unit(1, 1, StanceDefense, 1))
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:1"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestSeveralTaunts(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, tauntUnit(StanceAttack), unit(1, 1, StanceAttack, 1), tauntUnit(StanceDefense))
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0", "attack:0:2"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestTauntGoneFreesTargets(t *testing.T) {
	g := effectDuel(t, nil, unit(5, 5, StanceAttack, 1), nil)
	g.setField(1, unit(1, 1, StanceAttack, 1), tauntUnit(StanceAttack), unit(1, 1, StanceAttack, 1))
	g.fields[0][1] = unit(5, 5, StanceAttack, 1)
	mustApply(t, g, 0, "attack:0:1")
	if g.fields[1][1] != nil {
		t.Fatalf("taunt still on the field")
	}
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:1:0", "attack:1:2"}) {
		t.Fatalf("attacks %v", got)
	}
}

func TestTauntWithTargetedAbsorbs(t *testing.T) {
	decoy := sdUnit("decoy", 1, 1, StanceAttack, SDTargeted)
	decoy.Card.Taunt = true
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), nil)
	g.setField(1, decoy, unit(1, 1, StanceAttack, 1))
	if got := attackIDs(g, 0); !reflect.DeepEqual(got, []string{"attack:0:0"}) {
		t.Fatalf("attacks %v", got)
	}
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil || g.fields[1][1] == nil {
		t.Fatalf("defender field %+v", g.fields[1])
	}
	if u := g.fields[0][0]; u == nil || !u.Attacked {
		t.Fatalf("attacker %+v", u)
	}
	if g.hp[0] != g.rules.StartHP || g.hp[1] != g.rules.StartHP {
		t.Fatalf("hp %v", g.hp)
	}
}
