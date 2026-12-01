package engine

import "testing"

// RUL-026: a battle won against a Defense monster destroys it but deals no HP damage.
func TestDefenseLossDealsNoDamage(t *testing.T) {
	g := duel(t, 5, 0, 3, StanceDefense)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[1] != 30 || occupied(g, 1) != 0 || len(g.discard[1]) != 1 {
		t.Fatalf("hp=%d occupied=%d", g.hp[1], occupied(g, 1))
	}
	for _, e := range g.Log() {
		if e.Type == EvDamage {
			t.Fatalf("unexpected damage event %+v", e)
		}
	}
}

// DEF above ATK still hurts the attacker's owner.
func TestDefenseBounceStillHurtsAttacker(t *testing.T) {
	g := duel(t, 2, 0, 4, StanceDefense)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[0] != 28 || g.hp[1] != 30 || occupied(g, 1) != 1 {
		t.Fatalf("hp=%v", g.hp)
	}
}
