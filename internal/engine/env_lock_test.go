package engine

import "testing"

// EFX-083: an environment with the larger_side lock stops the side with more monsters from
// attacking, and is destroyed at a turn end when both sides hold the same number.

func lockEnv() Card {
	return Card{ID: "barren_waste", Name: "Barren Waste", Type: CardTypeSpell, Spell: SpellEnvironment, Environment: EnvStats{Lock: EnvLockLargerSide}, Text: "Khoá."}
}

// putLockEnv places a lock environment in p's environment zone.
func putLockEnv(g *Game, p PlayerID) {
	c := lockEnv()
	g.envs[p] = &c
}

// fieldOf sets p's field to n plain units.
func fieldOf(g *Game, p PlayerID, n int) {
	us := make([]*Unit, n)
	for i := range us {
		us[i] = unit(2, 2, StanceAttack, 1)
	}
	g.setField(p, us...)
}

func TestEnvLockLargerSide(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 0)
	fieldOf(g, 0, 2)
	fieldOf(g, 1, 1)
	g.forcePhase(PhaseBattle)
	if !g.attacksLocked(0) || len(actionIDs(g, 0, "attack:")) != 0 || g.attacksLocked(1) {
		t.Fatal("owner ahead 2-1: want owner locked only")
	}
	fieldOf(g, 1, 2)
	if g.attacksLocked(0) || g.attacksLocked(1) {
		t.Fatal("2-2: nobody locked")
	}
	fieldOf(g, 1, 3)
	if g.attacksLocked(0) || !g.attacksLocked(1) {
		t.Fatal("opponent ahead: want only the opponent locked")
	}
}

func TestEnvLockCountsTokensAndFaceDown(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 0)
	fieldOf(g, 1, 1)
	tok := unit(1, 1, StanceAttack, 1)
	tok.Card.Token = true
	// the engine has no face-down monster: a defense-stance unit stands for any non-attack unit
	fd := unit(1, 1, StanceDefense, 1)
	g.setField(0, unit(2, 2, StanceAttack, 1), tok)
	if !g.attacksLocked(0) {
		t.Fatal("a token must count")
	}
	g.setField(0, unit(2, 2, StanceAttack, 1), fd)
	if !g.attacksLocked(0) {
		t.Fatal("a defense-stance unit must count")
	}
}

func TestEnvLockInEitherZone(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 1)
	fieldOf(g, 0, 2)
	fieldOf(g, 1, 1)
	if !g.attacksLocked(0) || g.attacksLocked(1) {
		t.Fatal("env in the opponent's zone must lock the larger side")
	}
	putLockEnv(g, 0)
	if !g.attacksLocked(0) || g.attacksLocked(1) {
		t.Fatal("two envs lock as one")
	}
}

func TestEnvLockView(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 0)
	fieldOf(g, 0, 2)
	fieldOf(g, 1, 1)
	if !g.View(0).Me.AttacksLocked || !g.View(1).Opponent.AttacksLocked {
		t.Fatal("views disagree with the lock")
	}
	if g.View(0).Opponent.AttacksLocked || g.View(1).Me.AttacksLocked {
		t.Fatal("the smaller side must not show locked")
	}
}

func TestEnvLockReadLive(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 0)
	fieldOf(g, 0, 2)
	fieldOf(g, 1, 1)
	g.forcePhase(PhaseBattle)
	if len(actionIDs(g, 0, "attack:")) != 0 {
		t.Fatal("locked while ahead")
	}
	g.fields[0][1] = nil
	if len(actionIDs(g, 0, "attack:")) == 0 {
		t.Fatal("attacks must reappear at 1-1 without a phase change")
	}
	g.fields[0][1] = unit(2, 2, StanceAttack, 1)
	if len(actionIDs(g, 0, "attack:")) != 0 {
		t.Fatal("attacks must vanish again at 2-1")
	}
}

func lockDestroys(evs []Event) []Event {
	var out []Event
	for _, e := range eventsOf(evs, EvDestroy) {
		if e.Zone == ZoneEnv {
			out = append(out, e)
		}
	}
	return out
}

func TestEnvLockDestroyedAtEqualTurnEnd(t *testing.T) {
	for _, tc := range []struct {
		name          string
		cur, owner    PlayerID
		n0, n1        int
		wantDestroyed bool
	}{
		{"own turn 1-1", 0, 0, 1, 1, true},
		{"opponent's turn 1-1", 1, 0, 1, 1, true},
		{"0-0", 0, 0, 0, 0, true},
		{"2-1 stays", 0, 0, 2, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := setup(t)
			g.forceState(tc.cur, 3)
			putLockEnv(g, tc.owner)
			fieldOf(g, 0, tc.n0)
			fieldOf(g, 1, tc.n1)
			evs := mustApply(t, g, tc.cur, "end_turn")
			ds := lockDestroys(evs)
			if !tc.wantDestroyed {
				if len(ds) != 0 || g.envs[tc.owner] == nil {
					t.Fatalf("env must stay: %+v", ds)
				}
				return
			}
			if len(ds) != 1 || ds[0].Detail != "even" || ds[0].Player != tc.owner || ds[0].Card.ID != "barren_waste" {
				t.Fatalf("destroy events %+v", ds)
			}
			if g.envs[tc.owner] != nil || len(g.discard[tc.owner]) != 1 || g.discard[tc.owner][0].ID != "barren_waste" {
				t.Fatalf("env %v graveyard %v", g.envs[tc.owner], g.discard[tc.owner])
			}
		})
	}
}

func TestEnvLockCheckOrder(t *testing.T) {
	g := setup(t)
	g.forceState(1, 3)
	putLockEnv(g, 0)
	putLockEnv(g, 1)
	fieldOf(g, 0, 1)
	fieldOf(g, 1, 1)
	ds := lockDestroys(mustApply(t, g, 1, "end_turn"))
	if len(ds) != 2 || ds[0].Player != 1 || ds[1].Player != 0 {
		t.Fatalf("want current player's first: %+v", ds)
	}
}

func TestEnvLockCheckAfterTurnEndLinks(t *testing.T) {
	// the hook removes an opponent unit: 1-2 becomes 1-1
	g := setup(t)
	g.effects = &hookFake{onTurnEnd: func(EffectAPI, PlayerID, Card) { g.fields[1][1] = nil }}
	putLockEnv(g, 0)
	g.setField(0, trigUnit("sentry", TriggerTurnEnd, 1, 1))
	fieldOf(g, 1, 2)
	if ds := lockDestroys(mustApply(t, g, 0, "end_turn")); len(ds) != 1 {
		t.Fatalf("env must die once the hook made it even: %+v", ds)
	}
	// the hook adds an own unit: 1-1 becomes 2-1
	g = setup(t)
	g.effects = &hookFake{onTurnEnd: func(EffectAPI, PlayerID, Card) { g.fields[0][2] = unit(1, 1, StanceAttack, 3) }}
	putLockEnv(g, 0)
	g.setField(0, trigUnit("sentry", TriggerTurnEnd, 1, 1))
	fieldOf(g, 1, 1)
	if ds := lockDestroys(mustApply(t, g, 0, "end_turn")); len(ds) != 0 || g.envs[0] == nil {
		t.Fatalf("env must stay once the hook made it uneven: %+v", ds)
	}
}

func TestEnvLockNoChainWindow(t *testing.T) {
	var calls []string
	g := setup(t)
	g.effects = chainFake(&calls, false)
	putLockEnv(g, 0)
	fieldOf(g, 0, 1)
	fieldOf(g, 1, 1)
	setChainTrap(g, 1, 0, chainTrap("t1"))
	evs := mustApply(t, g, 0, "end_turn")
	if len(lockDestroys(evs)) != 1 || g.decision != nil || len(eventsOf(evs, EvEffect)) != 0 || len(calls) != 0 {
		t.Fatalf("destroy must be a rule check: decision %+v calls %v", g.decision, calls)
	}
}

func TestEnvLockAfterGameOver(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 0)
	fieldOf(g, 0, 1)
	fieldOf(g, 1, 1)
	g.over = true
	g.envLockCheck()
	if g.envs[0] == nil {
		t.Fatal("no destroy after game over")
	}
}

// A kill in the Battle phase flips the lock at once: 2-2 is free, 2-1 locks the attacker's side.
func TestEnvLockFlipsAfterKillInBattle(t *testing.T) {
	g := setup(t)
	putLockEnv(g, 1)
	g.setField(0, unit(5, 5, StanceAttack, 1), unit(5, 5, StanceAttack, 1))
	g.setField(1, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	mustApply(t, g, 0, "to_battle")
	if len(actionIDs(g, 0, "attack:")) == 0 {
		t.Fatal("2-2: attacks must be listed")
	}
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatal("defender not destroyed")
	}
	if !g.attacksLocked(0) || len(actionIDs(g, 0, "attack:")) != 0 {
		t.Fatalf("2-1: the remaining attacker must be locked, got %v", actionIDs(g, 0, "attack:"))
	}
}
