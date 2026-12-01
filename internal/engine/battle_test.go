package engine

import "testing"

// duel: p0 attacker (attack stance), p1 defender.
func duel(t *testing.T, atk int, defAtk, defDef int, st Stance) *Game {
	t.Helper()
	g := setup(t)
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(atk, 0, StanceAttack, 1))
	g.setField(1, unit(defAtk, defDef, st, 1))
	return g
}

func TestDirectAttackOnlyWhenFieldEmpty(t *testing.T) {
	g := duel(t, 7, 1, 1, StanceAttack)
	if hasPrefixID(g, 0, "attack:0:direct") || !hasPrefixID(g, 0, "attack:0:0") {
		t.Fatal("wrong targets")
	}
}

func TestDirectAttackDamage(t *testing.T) {
	g := setup(t)
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(7, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:direct")
	if g.hp[1] != 23 || !g.fields[0][0].Attacked {
		t.Fatalf("hp=%d", g.hp[1])
	}
	if hasPrefixID(g, 0, "attack:") {
		t.Fatal("attacked unit can attack again")
	}
}

func TestAttackVsAttackWin(t *testing.T) {
	g := duel(t, 7, 5, 0, StanceAttack)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[1] != 28 || occupied(g, 1) != 0 || len(g.discard[1]) != 1 || occupied(g, 0) != 1 {
		t.Fatalf("hp=%d f=%d d=%d", g.hp[1], occupied(g, 1), len(g.discard[1]))
	}
}

func TestAttackVsAttackMutual(t *testing.T) {
	g := duel(t, 5, 5, 0, StanceAttack)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[0] != 30 || g.hp[1] != 30 || occupied(g, 0)+occupied(g, 1) != 0 || len(g.discard[0]) != 1 || len(g.discard[1]) != 1 {
		t.Fatal("mutual failed")
	}
}

func TestAttackVsAttackLose(t *testing.T) {
	g := duel(t, 3, 6, 0, StanceAttack)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[0] != 27 || occupied(g, 0) != 0 || len(g.discard[0]) != 1 || occupied(g, 1) != 1 {
		t.Fatalf("hp=%d", g.hp[0])
	}
}

func TestAttackVsDefenseLose(t *testing.T) {
	g := duel(t, 3, 0, 6, StanceDefense)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[0] != 27 || occupied(g, 0) != 1 || !g.fields[0][0].Attacked || occupied(g, 1) != 1 {
		t.Fatalf("hp=%d", g.hp[0])
	}
}

func TestAttackVsDefenseWinPierces(t *testing.T) {
	g := duel(t, 7, 0, 4, StanceDefense)
	mustApply(t, g, 0, "attack:0:0")
	// RUL-026: the win destroys the monster but no longer pierces to HP.
	if g.hp[1] != 30 || occupied(g, 1) != 0 || len(g.discard[1]) != 1 {
		t.Fatalf("hp=%d", g.hp[1])
	}
}

func TestAttackVsDefenseEqual(t *testing.T) {
	g := duel(t, 5, 0, 5, StanceDefense)
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[0] != 30 || g.hp[1] != 30 || occupied(g, 0) != 1 || occupied(g, 1) != 1 {
		t.Fatal("state changed")
	}
}

func TestDestroyLeavesSlotEmpty(t *testing.T) {
	g := setup(t)
	g.forcePhase(PhaseBattle)
	g.setField(0, unit(9, 0, StanceAttack, 1))
	g.setField(1, unit(1, 0, StanceAttack, 1), unit(2, 0, StanceAttack, 1), unit(3, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if len(g.fields[1]) != g.rules.MaxField {
		t.Fatalf("field length %d, want %d", len(g.fields[1]), g.rules.MaxField)
	}
	if g.fields[1][0] != nil {
		t.Fatalf("slot 0 = %+v, want empty", g.fields[1][0])
	}
	if g.fields[1][1] == nil || g.fields[1][1].Card.ATK != 2 || g.fields[1][2] == nil || g.fields[1][2].Card.ATK != 3 {
		t.Fatal("surviving units moved")
	}
}

func TestAttackTargetsSlotIds(t *testing.T) {
	g := setup(t)
	g.forcePhase(PhaseBattle)
	g.fields[0][2] = unit(9, 0, StanceAttack, 1)
	g.fields[1][1] = unit(1, 0, StanceAttack, 1)
	g.fields[1][2] = unit(2, 0, StanceAttack, 1)
	var attacks []string
	for _, id := range legalIDs(g, 0) {
		if len(id) > 7 && id[:7] == "attack:" {
			attacks = append(attacks, id)
		}
	}
	if want := []string{"attack:2:1", "attack:2:2"}; !equalStrings(attacks, want) {
		t.Fatalf("attacks %v, want %v", attacks, want)
	}
	mustApply(t, g, 0, "attack:2:2")
	if g.fields[1][2] != nil || g.fields[1][1] == nil || g.fields[1][1].Card.ATK != 1 || g.fields[0][2] == nil {
		t.Fatal("attack hit the wrong slot")
	}
	if g.hp[1] != 23 {
		t.Fatalf("hp=%d", g.hp[1])
	}
}

func TestHPZeroEndsGame(t *testing.T) {
	g := setup(t)
	g.forcePhase(PhaseBattle)
	g.hp[1] = 5
	g.setField(0, unit(7, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:direct")
	w, over := g.Winner()
	ev := g.Log()
	if !over || w != 0 || g.hp[1] != 0 || ev[len(ev)-1].Type != EvGameOver || ev[len(ev)-1].Detail != "hp_zero" {
		t.Fatalf("w=%d over=%v hp=%d", w, over, g.hp[1])
	}
}

func TestAttackerLosesLastHP(t *testing.T) {
	g := duel(t, 3, 0, 6, StanceDefense)
	g.hp[0] = 3
	mustApply(t, g, 0, "attack:0:0")
	if w, over := g.Winner(); !over || w != 1 {
		t.Fatal("defender should win")
	}
}
