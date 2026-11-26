package engine

import (
	"reflect"
	"testing"
)

// undyingUnit is a field unit with Bất tử n, summoned on turn 1.
func undyingUnit(atk, def int, st Stance, n int) *Unit {
	u := unit(atk, def, st, 1)
	u.Card.ID, u.Card.Name, u.Card.Undying = "phoenix", "Phoenix", n
	return u
}

func TestUndyingSavedAsDefender(t *testing.T) {
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1))
	hp := g.hp[1]
	evs := mustApply(t, g, 0, "attack:0:0")
	if u := g.fields[1][0]; u == nil || u.UndyingUsed != 1 {
		t.Fatalf("defender %+v", u)
	}
	if g.hp[1] != hp-5 {
		t.Fatalf("hp %d, want %d", g.hp[1], hp-5)
	}
	if got := typesOf(evs, EvProtect, EvDestroy); !reflect.DeepEqual(got, []string{"protect"}) {
		t.Fatalf("events %v", got)
	}
	for _, e := range evs {
		if e.Type == EvProtect && (e.Player != 1 || e.Slot == nil || *e.Slot != 0 || e.Card == nil || e.Card.ID != "phoenix") {
			t.Fatalf("protect event %+v", e)
		}
	}
	if len(g.discard[1]) != 0 {
		t.Fatalf("discard %v", g.discard[1])
	}
}

func TestUndyingSavedAsAttacker(t *testing.T) {
	g := effectDuel(t, nil, undyingUnit(2, 0, StanceAttack, 1), unit(7, 0, StanceAttack, 1))
	hp := g.hp[0]
	mustApply(t, g, 0, "attack:0:0")
	if u := g.fields[0][0]; u == nil || u.UndyingUsed != 1 {
		t.Fatalf("attacker %+v", u)
	}
	if g.hp[0] != hp-5 {
		t.Fatalf("hp %d, want %d", g.hp[0], hp-5)
	}
}

func TestUndyingTieBothSaved(t *testing.T) {
	g := effectDuel(t, nil, undyingUnit(5, 0, StanceAttack, 1), undyingUnit(5, 0, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if a, d := g.fields[0][0], g.fields[1][0]; a == nil || d == nil || a.UndyingUsed != 1 || d.UndyingUsed != 1 {
		t.Fatalf("attacker %+v defender %+v", a, d)
	}
	if got := typesOf(evs, EvProtect, EvDestroy); !reflect.DeepEqual(got, []string{"protect", "protect"}) {
		t.Fatalf("events %v", got)
	}
}

func TestUndyingTieOtherDestroyed(t *testing.T) {
	g := effectDuel(t, nil, undyingUnit(5, 0, StanceAttack, 1), unit(5, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[0][0] == nil || g.fields[1][0] != nil {
		t.Fatalf("fields %+v / %+v", g.fields[0][0], g.fields[1][0])
	}
}

func TestUndyingNoKillOnSave(t *testing.T) {
	var kills []Card
	g := effectDuel(t, killCounter(1, &kills), killUnit("dragon", 9, 7, StanceAttack), undyingUnit(3, 3, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if len(kills) != 0 {
		t.Fatalf("kills %+v", kills)
	}
}

func TestUndyingSecondBattleDestroys(t *testing.T) {
	atk := unit(7, 0, StanceAttack, 1)
	atk.ExtraAttacks = 1
	g := effectDuel(t, nil, atk, undyingUnit(2, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] == nil {
		t.Fatal("first battle destroyed the Bất tử unit")
	}
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect, EvDestroy); !reflect.DeepEqual(got, []string{"destroy"}) {
		t.Fatalf("events %v", got)
	}
	if g.fields[1][0] != nil || len(g.discard[1]) != 1 {
		t.Fatalf("field %+v discard %v", g.fields[1][0], g.discard[1])
	}
}

func TestUndyingResetsEveryTurnStart(t *testing.T) {
	g := effectDuel(t, nil, undyingUnit(2, 2, StanceAttack, 1), undyingUnit(2, 2, StanceAttack, 1))
	g.fields[0][0].UndyingUsed, g.fields[1][0].UndyingUsed = 1, 1
	g.drawPhase()
	if g.fields[0][0].UndyingUsed != 0 || g.fields[1][0].UndyingUsed != 0 {
		t.Fatalf("used %d / %d", g.fields[0][0].UndyingUsed, g.fields[1][0].UndyingUsed)
	}
}

func TestViewCarriesUndyingUsed(t *testing.T) {
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	if u := g.View(1).Me.Field[0]; u == nil || u.UndyingUsed != 1 || u.Card.Undying != 1 {
		t.Fatalf("owner view %+v", u)
	}
	if u := g.View(0).Opponent.Field[0]; u == nil || u.UndyingUsed != 1 {
		t.Fatalf("opponent view %+v", u)
	}
}

// TestUndyingNotAgainstSacrifice: Hiến tế takes a Bất tử unit like any other; no save.
func TestUndyingNotAgainstSacrifice(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{costCard("tribute1", 1, 0)}
	g.setField(0, undyingUnit(1, 1, StanceAttack, 1), nil, nil)
	evs := mustApply(t, g, 0, "summon:0:0:attack:0")
	if got := typesOf(evs, EvProtect, EvSacrifice); !reflect.DeepEqual(got, []string{"sacrifice"}) {
		t.Fatalf("events %v", got)
	}
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "phoenix" {
		t.Fatalf("discard %+v", g.discard[0])
	}
}

func TestUndyingNotAgainstSelfDestruct(t *testing.T) {
	target := sdUnit("bomb", 1, 1, StanceAttack, SDTargeted)
	target.Card.Undying = 1
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), target)
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect, EvDestroy); !reflect.DeepEqual(got, []string{"destroy"}) {
		t.Fatalf("events %v", got)
	}
	if g.fields[1][0] != nil {
		t.Fatal("self-destruct was stopped")
	}
}

// TestBattleDamageBeforeDestroyEvents: the battle's HP damage is applied first, then the
// destroy (or the Bất tử protect), for a win and for a loss of the attacker.
func TestBattleDamageBeforeDestroyEvents(t *testing.T) {
	cases := []struct {
		name  string
		agent *Unit
		human *Unit
		want  []string
	}{
		{"defender destroyed", unit(7, 0, StanceAttack, 1), unit(2, 0, StanceAttack, 1), []string{"attack", "damage", "destroy"}},
		{"attacker destroyed", unit(2, 0, StanceAttack, 1), unit(7, 0, StanceAttack, 1), []string{"attack", "damage", "destroy"}},
		{"defender saved", unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1), []string{"attack", "damage", "protect"}},
		{"attacker saved", undyingUnit(2, 0, StanceAttack, 1), unit(7, 0, StanceAttack, 1), []string{"attack", "damage", "protect"}},
	}
	for _, c := range cases {
		g := effectDuel(t, nil, c.agent, c.human)
		evs := mustApply(t, g, 0, "attack:0:0")
		if got := typesOf(evs, EvAttack, EvDamage, EvDestroy, EvProtect); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: events %v, want %v", c.name, got, c.want)
		}
	}
}

// A lethal battle ends the game before Bất tử is checked, so a saved unit neither spends its
// save nor emits protect after game_over: it is destroyed like any other unit.
func TestUndyingNoProtectAfterLethalDamage(t *testing.T) {
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1))
	g.hp[1] = 5
	evs := mustApply(t, g, 0, "attack:0:0")
	if got, want := typesOf(evs, EvDamage, EvGameOver, EvDestroy, EvProtect), []string{"damage", "game_over(hp_zero)", "destroy"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if g.fields[1][0] != nil || len(g.discard[1]) != 1 {
		t.Fatalf("field %v, discard %d: the unit should be destroyed", g.fields[1][0], len(g.discard[1]))
	}
}

// A saved defender does not stop the attacker's own after_attack self-destruct: the attacker is
// destroyed through a self_destruct event while the defender stays with its protect.
func TestUndyingSavedDefenderAttackerStillSelfDestructs(t *testing.T) {
	g := effectDuel(t, nil, sdUnit("kamikaze", 7, 0, StanceAttack, SDAfterAttack), undyingUnit(2, 0, StanceAttack, 1))
	evs := mustApply(t, g, 0, "attack:0:0")
	if got := typesOf(evs, EvProtect, EvSelfDestruct, EvDestroy); !reflect.DeepEqual(got, []string{"protect", "self_destruct(after_attack)", "destroy"}) {
		t.Fatalf("events %v", got)
	}
	if u := g.fields[1][0]; u == nil || u.UndyingUsed != 1 {
		t.Fatalf("defender %+v", u)
	}
	if g.fields[0][0] != nil || len(g.discard[0]) != 1 || g.discard[0][0].ID != "kamikaze" {
		t.Fatalf("attacker field %+v discard %v", g.fields[0][0], g.discard[0])
	}
}

// The same reset as TestUndyingResetsEveryTurnStart, reached through real end_turn actions: the
// owner's saves come back at the start of the next turn of either seat.
func TestUndyingResetsAcrossRealTurns(t *testing.T) {
	g := effectDuel(t, nil, unit(7, 0, StanceAttack, 1), undyingUnit(2, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:0:0")
	defender := g.fields[1][0]
	if defender == nil || defender.UndyingUsed != 1 {
		t.Fatalf("defender not saved: %+v", defender)
	}
	mustApply(t, g, 0, "end_turn")
	if g.current != 1 || defender.UndyingUsed != 0 {
		t.Fatalf("current %d used %d after opponent turn start", g.current, defender.UndyingUsed)
	}
	// The save is spent again, then seat 1 passes: it must be back at seat 0's turn start too.
	defender.UndyingUsed = 1
	mustApply(t, g, 1, "end_turn")
	if g.current != 0 || defender.UndyingUsed != 0 {
		t.Fatalf("current %d used %d after owner next turn", g.current, defender.UndyingUsed)
	}
}
