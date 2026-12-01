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

// RUL-026 with Bất tử: a Defense monster with a save stays, and its owner still loses no HP.
func TestDefenseUndyingSavedNoDamage(t *testing.T) {
	g := duel(t, 5, 0, 3, StanceDefense)
	g.fields[1][0].Card.Undying = 1
	evs := mustApply(t, g, 0, "attack:0:0")
	if g.hp[1] != 30 || occupied(g, 1) != 1 || len(eventsOf(evs, EvProtect)) != 1 || len(eventsOf(evs, EvDamage)) != 0 {
		t.Fatalf("hp=%v occupied=%d events=%v", g.hp, occupied(g, 1), evs)
	}
}
