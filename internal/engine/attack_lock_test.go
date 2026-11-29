package engine

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

// TestAttackLockedNeverAtTurnZero (EFX-052): a unit that was never locked (AttackLockTurn 0) is
// not locked in turn 0, the setup phase.
func TestAttackLockedNeverAtTurnZero(t *testing.T) {
	g := setup(t)
	g.turn = 0
	if g.attackLocked(&Unit{}) {
		t.Fatal("a never-locked unit reads as locked in turn 0")
	}
}

// lockOpp locks seat 1's unit in slot through the cast-choice API of seat 0 (turn 3, seat 0 current).
func lockOpp(t *testing.T, g *Game, slot int) {
	t.Helper()
	if err := castAPI(g, hookChoice, TriggerCast).LockAttack(slot); err != nil {
		t.Fatal(err)
	}
}

func TestLockAttackBlocksThroughOpponentsNextTurn(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(3, 3, StanceAttack, 1))
	lockOpp(t, g, 0)
	u := g.fields[1][0]
	if u.AttackLockTurn != 4 {
		t.Fatalf("lock turn %d, want 4", u.AttackLockTurn)
	}
	e := g.log[len(g.log)-1]
	if e.Type != EvLock || e.Player != 1 || e.Slot == nil || *e.Slot != 0 || e.Detail != "attack" || e.Card == nil || e.Card.ID != u.Card.ID {
		t.Fatalf("event %+v", e)
	}
	if !g.View(0).Opponent.Field[0].AttackLocked || !g.View(1).Me.Field[0].AttackLocked {
		t.Fatal("views miss attack_locked")
	}

	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if got := actionIDs(g, 1, "attack:0:"); len(got) != 0 {
		t.Fatalf("turn 4: locked unit attacks %v", got)
	}
	if !g.View(1).Me.Field[0].AttackLocked {
		t.Fatal("turn 4: attack_locked gone")
	}

	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if got := actionIDs(g, 1, "attack:0:"); len(got) != 1 || got[0] != "attack:0:direct" {
		t.Fatalf("turn 6: attacks %v, want attack:0:direct", got)
	}
	if g.View(1).Me.Field[0].AttackLocked || g.View(0).Opponent.Field[0].AttackLocked {
		t.Fatal("turn 6: attack_locked still shown")
	}
}

func TestLockAttackCoversExtraAndFlyingDirect(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(1, 1, StanceAttack, 1))
	flyer := unit(3, 3, StanceAttack, 1)
	flyer.Card.Flying = true
	g.setField(1, flyer)
	lockOpp(t, g, 0)
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	// EFX-051: a locked flyer that has not attacked gets no attack, not even direct past the monster.
	if got := actionIDs(g, 1, "attack:0:"); len(got) != 0 {
		t.Fatalf("locked flyer that has not attacked: %v", got)
	}
	// Control: the same flyer unlocked has the direct attack past the monster.
	lockTurn := flyer.AttackLockTurn
	flyer.AttackLockTurn = 0
	if !hasActionID(g, 1, "attack:0:direct") {
		t.Fatalf("unlocked flyer has no direct attack: %v", actionIDs(g, 1, "attack:"))
	}
	flyer.AttackLockTurn = lockTurn
	flyer.Attacked, flyer.ExtraAttacks = true, 1
	if got := actionIDs(g, 1, "attack:0:"); len(got) != 0 {
		t.Fatalf("locked flyer with an extra attack: %v", got)
	}
	// A unit that attacked may not change stance anyway; a locked one that did not still may.
	flyer.Attacked, flyer.ExtraAttacks = false, 0
	g.forcePhase(PhaseMain2)
	if !hasActionID(g, 1, "stance:0") {
		t.Fatalf("stance change not legal: %v", actionIDs(g, 1, ""))
	}
}

func TestLockAttackKeptByUndyingGoneOnLeave(t *testing.T) {
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1))
	lockOpp(t, g, 0)
	saved := g.fields[1][0]
	mustApply(t, g, 0, "attack:0:0")
	if u := g.fields[1][0]; u != saved || u.AttackLockTurn != 4 || !g.View(1).Me.Field[0].AttackLocked {
		t.Fatalf("after the Bất tử save: %+v", u)
	}

	g = effectDuel(t, nil, unit(7, 0, StanceAttack, 1), unit(2, 0, StanceAttack, 1))
	lockOpp(t, g, 0)
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatal("defender not destroyed")
	}
	g.setField(1, unit(2, 2, StanceAttack, 1))
	if g.fields[1][0].AttackLockTurn != 0 || g.View(1).Me.Field[0].AttackLocked {
		t.Fatal("a new unit in the slot starts locked")
	}
}

// TestLockAttackGoneAfterRecallAndResummon (EFX-051): a locked Thu hồi unit waits out its lock,
// attacks, goes back to the hand, and is summoned again through Apply: the new unit starts unlocked
// and attacks the next turn.
func TestLockAttackGoneAfterRecallAndResummon(t *testing.T) {
	g := setup(t)
	g.setField(0)
	rec := unit(2, 2, StanceAttack, 1)
	rec.Card.ID, rec.Card.Name, rec.Card.Recall = "rogue", "Rogue", true
	g.setField(1, rec)
	g.hands[1] = nil
	lockOpp(t, g, 0)
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn") // turn 4: still locked
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle") // turn 6: the lock has ended
	mustApply(t, g, 1, "attack:0:direct")
	if g.fields[1][0] != nil {
		t.Fatal("Thu hồi did not return the unit")
	}
	mustApply(t, g, 1, "end_battle")
	h := slices.IndexFunc(g.hands[1], func(c Card) bool { return c.ID == "rogue" })
	if h < 0 {
		t.Fatalf("Rogue not in hand: %+v", g.hands[1])
	}
	mustApply(t, g, 1, fmt.Sprintf("summon:%d:0:attack", h))
	u := g.fields[1][0]
	if u == nil || u == rec || u.AttackLockTurn != 0 || g.View(1).Me.Field[0].AttackLocked || g.View(0).Opponent.Field[0].AttackLocked {
		t.Fatalf("the summoned again unit %+v carries a lock", u)
	}
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "to_battle")
	if got := actionIDs(g, 1, "attack:0:"); len(got) == 0 {
		t.Fatal("turn 8: the summoned again unit cannot attack")
	}
}

func TestLockAttackRefused(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(3, 3, StanceAttack, 1))
	for name, c := range map[string]struct {
		api  effectAPI
		slot int
	}{
		"cast hook":    {castAPI(g, hookCast, TriggerCast), 0},
		"per turn":     {castAPI(g, hookChoice, TriggerPerTurn), 0},
		"empty slot":   {castAPI(g, hookChoice, TriggerCast), 1},
		"negative":     {castAPI(g, hookChoice, TriggerCast), -1},
		"out of range": {castAPI(g, hookChoice, TriggerCast), g.rules.MaxField},
	} {
		before := len(g.log)
		if err := c.api.LockAttack(c.slot); !errors.Is(err, ErrBadLock) {
			t.Errorf("%s: err %v", name, err)
		}
		if len(g.log) != before || g.fields[1][0].AttackLockTurn != 0 {
			t.Errorf("%s: changed state", name)
		}
	}
}

func TestLockAttackAfterGameOverNoop(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(3, 3, StanceAttack, 1))
	g.over = true
	before := len(g.log)
	if err := castAPI(g, hookChoice, TriggerCast).LockAttack(0); err != nil {
		t.Fatal(err)
	}
	if len(g.log) != before || g.fields[1][0].AttackLockTurn != 0 {
		t.Fatal("locked after game over")
	}
}

func TestOppFieldListsOpponentUnits(t *testing.T) {
	g := setup(t)
	knight := unit(3, 4, StanceDefense, 1)
	knight.Card.ID, knight.Card.Name, knight.Card.Faction = "squire", "Squire", "knight"
	tok := unit(1, 1, StanceAttack, 1)
	tok.Card.ID, tok.Card.Name, tok.Card.Faction, tok.Card.Token = "slime_token", "Baby Slime", "goblin", true
	g.setField(1, nil, knight, tok)
	lockOpp(t, g, 1)
	got := castAPI(g, hookOptions, TriggerCast).OppField()
	want := []FieldUnit{
		{Slot: 1, ID: "squire", Name: "Squire", DEF: 4, Faction: "knight", AttackLocked: true},
		{Slot: 2, ID: "slime_token", Name: "Baby Slime", DEF: 1, Faction: ""},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("opp field %+v, want %+v", got, want)
	}
	// hookCast since Lua API v34 (CRD-015): on_cast reads both public fields.
	for _, h := range []hookKind{hookChoice, hookGate, hookCastGate, hookCast} {
		if len(castAPI(g, h, TriggerCast).OppField()) != 2 {
			t.Errorf("hook %v: no entries", h)
		}
	}
	for _, h := range []hookKind{hookField} {
		if castAPI(g, h, TriggerCast).OppField() != nil {
			t.Errorf("hook %v: entries outside the allowed hooks", h)
		}
	}
}
