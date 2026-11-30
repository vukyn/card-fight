package engine

import (
	"slices"
	"testing"
)

// EFX-072: a unit with AttackNeeds attacks only while another own unit matches; read live.

func sleeper() *Unit {
	return &Unit{Card: Card{ID: "sb", Name: "Sleeper", ATK: 6, DEF: 6, AttackNeeds: &Presence{Name: "Prince"}}, Stance: StanceAttack, SummonedTurn: 0}
}

func attackActIDs(g *Game, p PlayerID) []string {
	var ids []string
	for _, a := range g.attackActions(p) {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestAttackNeedsBlocksUntilMatchOnField(t *testing.T) {
	g := setup(t)
	g.turn = 3
	s := sleeper()
	g.setField(0, s)
	if ids := attackActIDs(g, 0); len(ids) != 0 {
		t.Fatalf("asleep unit attacks: %v", ids)
	}
	if v := g.View(0); !v.Me.Field[0].AttackAsleep {
		t.Fatalf("view %+v", v.Me.Field[0])
	}
	g.setField(0, s, &Unit{Card: Card{ID: "pc", Name: "Prince", ATK: 1, DEF: 1}, Stance: StanceDefense})
	if ids := attackActIDs(g, 0); !slices.Contains(ids, "attack:0:direct") {
		t.Fatalf("awake unit cannot attack: %v", ids)
	}
	if v := g.View(1); v.Opponent.Field[0].AttackAsleep {
		t.Fatal("still asleep in the opponent's view")
	}
}

// The unit never satisfies its own condition, and a token with the name counts.
func TestAttackNeedsNotSelfTokenCounts(t *testing.T) {
	g := setup(t)
	g.turn = 3
	self := sleeper()
	self.Card.Name = "Prince"
	g.setField(0, self)
	if ids := attackActIDs(g, 0); len(ids) != 0 {
		t.Fatalf("the unit woke itself: %v", ids)
	}
	g.setField(0, self, &Unit{Card: Card{ID: "p_token", Name: "Prince", Token: true}, Stance: StanceDefense})
	if ids := attackActIDs(g, 0); len(ids) == 0 {
		t.Fatal("a Prince token did not wake it")
	}
}
