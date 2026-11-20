package engine

import (
	"errors"
	"testing"
)

func mustApply(t *testing.T, g *Game, p PlayerID, id string) []Event {
	t.Helper()
	ev, err := g.Apply(p, id)
	if err != nil {
		t.Fatalf("Apply(%s): %v", id, err)
	}
	return ev
}

func TestTurn1NoAttackActions(t *testing.T) {
	g := setup(t)
	g.forceState(0, 1)
	g.hands[0] = []Card{{ID: "a", ATK: 5, DEF: 5}}
	mustApply(t, g, 0, "summon:0:attack")
	g.fields[0][0].SummonedTurn = 0
	if hasPrefixID(g, 0, "to_battle") || hasPrefixID(g, 0, "attack:") {
		t.Fatal("battle offered on turn 1")
	}
}

func TestSummonOncePerTurn(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}, {ID: "b"}}
	mustApply(t, g, 0, "summon:0:attack")
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("second summon offered")
	}
}

func TestSummonBlockedWhenFieldFull(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	g.fields[0] = []Unit{unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1)}
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("summon offered with full field")
	}
}

func TestSummonedCanAttackSameTurnByDefault(t *testing.T) {
	g := setup(t)
	g.forceState(0, 3)
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	g.fields[1] = nil
	mustApply(t, g, 0, "summon:0:attack")
	mustApply(t, g, 0, "to_battle")
	if !hasPrefixID(g, 0, "attack:0:direct") {
		t.Fatal("new attack-stance unit should attack the turn it is summoned")
	}
}

func TestTurn1StillNoBattle(t *testing.T) {
	g := setup(t)
	g.forceState(0, 1)
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	mustApply(t, g, 0, "summon:0:attack")
	if hasPrefixID(g, 0, "to_battle") {
		t.Fatal("battle offered on turn 1")
	}
}

func TestRulesetCanDisableSameTurnAttack(t *testing.T) {
	g := setup(t)
	g.forceState(0, 3)
	g.rules.SummonedCanAttack = false
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	mustApply(t, g, 0, "summon:0:attack")
	mustApply(t, g, 0, "to_battle")
	if hasPrefixID(g, 0, "attack:") {
		t.Fatal("new unit attacks although the ruleset forbids it")
	}
}

func TestSummonedCanAttackTwoTurnsLater(t *testing.T) {
	g := setup(t)
	g.rules.SummonedCanAttack = false
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	mustApply(t, g, 0, "summon:0:attack")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	if !hasPrefixID(g, 0, "attack:0:") {
		t.Fatal("unit should attack at turn t+2")
	}
}

func TestSummonedStillCannotChangeStance(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	mustApply(t, g, 0, "summon:0:defense")
	if hasPrefixID(g, 0, "stance:") {
		t.Fatal("stance offered for new unit")
	}
}

func TestStanceOncePerCard(t *testing.T) {
	g := setup(t)
	g.fields[0] = []Unit{unit(5, 5, StanceAttack, 1)}
	mustApply(t, g, 0, "stance:0")
	if g.fields[0][0].Stance != StanceDefense {
		t.Fatal("stance not toggled")
	}
	if hasPrefixID(g, 0, "stance:") {
		t.Fatal("second stance offered")
	}
}

func TestEndTurnAlwaysLegal(t *testing.T) {
	g := setup(t)
	mustApply(t, g, 0, "end_turn")
	if g.Current() != 1 || g.Turn() != 4 {
		t.Fatalf("cur=%d turn=%d", g.Current(), g.Turn())
	}
}

func TestEndTurnResetsFlagsAndDraws(t *testing.T) {
	g := setup(t)
	g.fields[1] = []Unit{unit(5, 5, StanceAttack, 1)}
	g.fields[1][0].Attacked = true
	g.fields[1][0].StanceChanged = true
	n := len(g.hands[1])
	mustApply(t, g, 0, "end_turn")
	u := g.fields[1][0]
	if u.Attacked || u.StanceChanged || len(g.hands[1]) != n+1 {
		t.Fatal("reset or draw failed")
	}
	if !hasPrefixID(g, 1, "summon:") {
		t.Fatal("summon flag not reset")
	}
}

func TestDeckOutLoses(t *testing.T) {
	g := setup(t)
	g.decks[1] = nil
	mustApply(t, g, 0, "end_turn")
	w, over := g.Winner()
	if !over || w != 0 {
		t.Fatalf("winner=%d over=%v", w, over)
	}
	ev := g.Log()
	if last := ev[len(ev)-1]; last.Type != EvGameOver || last.Detail != "deck_out" {
		t.Fatalf("last=%+v", last)
	}
}

func TestApplyRejectsUnknownID(t *testing.T) {
	g := setup(t)
	n := len(g.Log())
	if _, err := g.Apply(0, "attack:9:direct"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("err=%v", err)
	}
	if len(g.Log()) != n {
		t.Fatal("log changed")
	}
}

func TestApplyWrongPlayer(t *testing.T) {
	g := setup(t)
	if _, err := g.Apply(1, "end_turn"); !errors.Is(err, ErrNotYourTurn) {
		t.Fatalf("err=%v", err)
	}
}

func TestApplyAfterGameOver(t *testing.T) {
	g := setup(t)
	g.decks[1] = nil
	mustApply(t, g, 0, "end_turn")
	n := len(g.Log())
	if _, err := g.Apply(0, "end_turn"); !errors.Is(err, ErrGameOver) {
		t.Fatalf("err=%v", err)
	}
	if g.LegalActions(0) != nil || g.LegalActions(1) != nil {
		t.Fatal("legal actions after game over")
	}
	if len(g.Log()) != n {
		t.Fatal("log changed")
	}
}

func TestStaleActionIDRejected(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}, {ID: "b"}}
	mustApply(t, g, 0, "summon:0:attack")
	if _, err := g.Apply(0, "summon:0:attack"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("err=%v", err)
	}
}

func TestLegalActionsOrder(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	g.fields[0] = []Unit{unit(5, 5, StanceAttack, 1)}
	var ids []string
	for _, a := range g.LegalActions(0) {
		ids = append(ids, a.ID)
	}
	want := []string{"summon:0:attack", "summon:0:defense", "stance:0", "to_battle", "end_turn"}
	if len(ids) != len(want) {
		t.Fatalf("%v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("%v", ids)
		}
	}
	if g.LegalActions(1) != nil {
		t.Fatal("non-current player has actions")
	}
}

func TestAttackedCannotChangeStanceInMain2(t *testing.T) {
	g := setup(t)
	g.fields[0] = []Unit{unit(10, 10, StanceAttack, 1)}
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 0, "end_battle")
	if hasPrefixID(g, 0, "stance:0") {
		t.Fatal("unit that attacked can change stance in main2")
	}
}

func TestAttackerRegainsStanceNextOwnTurn(t *testing.T) {
	g := setup(t)
	g.fields[0] = []Unit{unit(5, 5, StanceAttack, 1)}
	g.fields[1] = []Unit{unit(1, 10, StanceDefense, 1)}
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	if hasPrefixID(g, 0, "stance:0") {
		t.Fatal("attacker can change stance in the turn it attacked")
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	if g.Current() != 0 || g.Phase() != PhaseMain1 {
		t.Fatalf("cur=%d phase=%q", g.Current(), g.Phase())
	}
	if !hasPrefixID(g, 0, "stance:0") {
		t.Fatal("attacker cannot change stance on its owner's next turn")
	}
}

func TestUnattackedCanChangeStanceInMain2(t *testing.T) {
	g := setup(t)
	g.fields[0] = []Unit{unit(5, 5, StanceAttack, 1)}
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	if !hasPrefixID(g, 0, "stance:0") {
		t.Fatal("unit that did not attack cannot change stance")
	}
}
