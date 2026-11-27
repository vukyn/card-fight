package engine

import (
	"slices"
	"testing"
)

// labyrinth is Forest Labyrinth's data: 3 turns, 3 HP upkeep, the side attack lock.
func labyrinth() Card {
	return Card{
		ID: "forest_labyrinth", Name: "Forest Labyrinth", Type: CardTypeSpell, Spell: SpellContinuous,
		Text:       "Tồn tại tối đa 3 lượt.",
		Continuous: ContinuousStats{Turns: 3, UpkeepHP: 3, LockOpponentAttacks: true},
	}
}

// castLabyrinth puts a Forest Labyrinth in seat 0's hand (turn 3, Main 1) and casts it; it
// returns the zone it took.
func castLabyrinth(t *testing.T, g *Game) int {
	t.Helper()
	g.hands[0] = append(g.hands[0], labyrinth())
	evs := mustApply(t, g, 0, "cast:"+itoa(len(g.hands[0])-1))
	for _, e := range evs {
		if e.Type == EvCast {
			return atoiZone(t, e.Zone)
		}
	}
	t.Fatal("no cast event")
	return -1
}

func itoa(n int) string { return string(rune('0' + n)) }

func atoiZone(t *testing.T, z string) int {
	t.Helper()
	if len(z) != 1 || z[0] < '0' || z[0] > '9' {
		t.Fatalf("zone %q", z)
	}
	return int(z[0] - '0')
}

func TestContinuousCastTakesLowestFreeZone(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1))
	g.spells[0][0] = &SpellSlot{Card: swordCard(), EquipTo: 0}
	g.hands[0] = []Card{labyrinth()}
	if !hasActionID(g, 0, "cast:0") {
		t.Fatalf("cast:0 not legal: %v", actionIDs(g, 0, ""))
	}
	evs := mustApply(t, g, 0, "cast:0")
	casts := eventsOf(evs, EvCast)
	if len(casts) != 1 || casts[0].Detail != SpellContinuous || casts[0].Zone != "1" {
		t.Fatalf("cast events %+v", casts)
	}
	if s := g.spells[0][1]; s == nil || s.EquipTo != -1 || s.TurnsLeft != 3 || s.Card.ID != "forest_labyrinth" {
		t.Fatalf("zone 1 %+v", s)
	}
	for _, v := range []PlayerView{g.View(0), g.View(1)} {
		side := v.Me
		if v.You == 1 {
			side = v.Opponent
		}
		if s := side.Spells[1]; s == nil || s.TurnsLeft != 3 {
			t.Fatalf("seat %d view zone 1 %+v", v.You, s)
		}
	}

	full := setup(t)
	for z := range full.spells[0] {
		full.spells[0][z] = &SpellSlot{Card: labyrinth(), EquipTo: -1, TurnsLeft: 1}
	}
	full.hands[0] = []Card{labyrinth()}
	if hasActionID(full, 0, "cast:0") {
		t.Fatal("cast listed with every zone full")
	}
}

func TestContinuousLockLifecycle(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(4, 4, StanceAttack, 1))
	z := castLabyrinth(t, g)

	// End of turn 3: pay 3, tick to 2.
	mustApply(t, g, 0, "end_turn")
	if g.hp[0] != 27 || g.spells[0][z] == nil || g.spells[0][z].TurnsLeft != 2 {
		t.Fatalf("after turn 3: hp %d zone %+v", g.hp[0], g.spells[0][z])
	}
	for _, turn := range []int{4, 6} {
		mustApply(t, g, 1, "to_battle")
		if got := actionIDs(g, 1, "attack:"); len(got) != 0 {
			t.Fatalf("turn %d: attacks %v under the lock", turn, got)
		}
		if !g.View(1).Me.AttacksLocked || !g.View(0).Opponent.AttacksLocked || g.View(0).Me.AttacksLocked {
			t.Fatalf("turn %d: attacks_locked views wrong", turn)
		}
		mustApply(t, g, 1, "end_turn")
		if turn == 4 {
			if g.hp[0] != 27 || g.spells[0][z].TurnsLeft != 2 {
				t.Fatalf("turn 4 end charged or ticked seat 0: hp %d left %d", g.hp[0], g.spells[0][z].TurnsLeft)
			}
			mustApply(t, g, 0, "end_turn") // turn 5: pay 3, tick to 1
			if g.hp[0] != 24 || g.spells[0][z].TurnsLeft != 1 {
				t.Fatalf("after turn 5: hp %d left %d", g.hp[0], g.spells[0][z].TurnsLeft)
			}
		}
	}

	// End of turn 7: pay 3, tick to 0, expire.
	evs := mustApply(t, g, 0, "end_turn")
	if g.hp[0] != 21 || g.spells[0][z] != nil {
		t.Fatalf("after turn 7: hp %d zone %+v", g.hp[0], g.spells[0][z])
	}
	destroys := eventsOf(evs, EvDestroy)
	if len(destroys) != 1 || destroys[0].Detail != "expired" || destroys[0].Zone != itoa(z) || destroys[0].Card.ID != "forest_labyrinth" {
		t.Fatalf("destroy events %+v", destroys)
	}
	if !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "forest_labyrinth" }) {
		t.Fatal("not in the graveyard")
	}
	mustApply(t, g, 1, "to_battle")
	if len(actionIDs(g, 1, "attack:")) == 0 || g.View(1).Me.AttacksLocked {
		t.Fatal("turn 8: still locked")
	}
}

func TestContinuousUpkeepPaysWithCostEvent(t *testing.T) {
	g := setup(t)
	z := castLabyrinth(t, g)
	evs := mustApply(t, g, 0, "end_turn")
	costs := eventsOf(evs, EvCost)
	if len(costs) != 1 || costs[0].Player != 0 || costs[0].Amount != 3 || costs[0].Card == nil || costs[0].Card.ID != "forest_labyrinth" || costs[0].Zone != itoa(z) || costs[0].Detail != "upkeep" {
		t.Fatalf("cost events %+v", costs)
	}
}

// assertOnePayment checks that the upkeep ran exactly once over evs: one 3 HP cost, HP 27, 2
// turns left.
func assertOnePayment(t *testing.T, g *Game, z int, evs []Event) {
	t.Helper()
	if costs := eventsOf(evs, EvCost); len(costs) != 1 || costs[0].Amount != 3 {
		t.Fatalf("cost events %+v", costs)
	}
	if g.hp[0] != 27 || g.spells[0][z] == nil || g.spells[0][z].TurnsLeft != 2 {
		t.Fatalf("hp %d zone %+v", g.hp[0], g.spells[0][z])
	}
}

// The End phase pauses for a discard; resuming it must not run the upkeep again.
func TestContinuousUpkeepOnceAcrossDiscardPause(t *testing.T) {
	g := setup(t)
	g.hands[0] = deckOf(6, 1, 1)
	z := castLabyrinth(t, g)
	var evs []Event
	evs = append(evs, mustApply(t, g, 0, "end_turn")...)
	if g.Phase() != PhaseEnd {
		t.Fatalf("phase=%s, want end (discard pause)", g.Phase())
	}
	evs = append(evs, mustApply(t, g, 0, "discard:0")...)
	if g.Turn() != 4 {
		t.Fatalf("turn=%d, want 4", g.Turn())
	}
	assertOnePayment(t, g, z, evs)
}

// The End phase pauses for a decision (a discarded card's Xuống mộ), then for a second discard;
// the upkeep still runs once.
func TestContinuousUpkeepOnceAcrossDecisionPause(t *testing.T) {
	g := setup(t)
	g.effects = &graveFake{}
	g.hands[0] = append([]Card{omenCard()}, deckOf(6, 1, 1)...)
	z := castLabyrinth(t, g)
	var evs []Event
	evs = append(evs, mustApply(t, g, 0, "end_turn")...)
	evs = append(evs, mustApply(t, g, 0, "discard:0")...)
	if g.decision == nil {
		t.Fatal("no End-phase decision open")
	}
	evs = append(evs, mustApply(t, g, 0, "choose:skip")...)
	if g.Phase() != PhaseEnd || g.Turn() != 3 {
		t.Fatalf("phase=%s turn=%d, want end 3 (second discard)", g.Phase(), g.Turn())
	}
	evs = append(evs, mustApply(t, g, 0, "discard:0")...)
	if g.Turn() != 4 {
		t.Fatalf("turn=%d, want 4", g.Turn())
	}
	assertOnePayment(t, g, z, evs)
}

func TestContinuousUpkeepUnpaidDestroys(t *testing.T) {
	g := setup(t)
	g.setField(1, unit(4, 4, StanceAttack, 1))
	z := castLabyrinth(t, g)
	g.hp[0] = 3
	evs := mustApply(t, g, 0, "end_turn")
	if len(eventsOf(evs, EvCost)) != 0 || g.hp[0] != 3 || g.spells[0][z] != nil {
		t.Fatalf("hp %d zone %+v events %+v", g.hp[0], g.spells[0][z], evs)
	}
	destroys := eventsOf(evs, EvDestroy)
	if len(destroys) != 1 || destroys[0].Detail != "upkeep" || destroys[0].Zone != itoa(z) {
		t.Fatalf("destroy events %+v", destroys)
	}
	mustApply(t, g, 1, "to_battle")
	if len(actionIDs(g, 1, "attack:")) == 0 {
		t.Fatal("turn 4: still locked after the unpaid upkeep")
	}
}

func TestContinuousDestroyedLiftsLockAtOnce(t *testing.T) {
	g := setup(t)
	z := castLabyrinth(t, g)
	if !g.attacksLocked(1) {
		t.Fatal("not locked after the cast")
	}
	g.destroySpellZone(0, z)
	if g.attacksLocked(1) || g.View(1).Me.AttacksLocked || g.View(0).Me.Spells[z] != nil {
		t.Fatal("lock or countdown left after the destroy")
	}
}

func TestTwoContinuousPayInZoneOrder(t *testing.T) {
	g := setup(t)
	z0 := castLabyrinth(t, g)
	z1 := castLabyrinth(t, g)
	if z0 != 0 || z1 != 1 {
		t.Fatalf("zones %d %d", z0, z1)
	}
	g.hp[0] = 5
	evs := mustApply(t, g, 0, "end_turn")
	var got []string
	for _, e := range evs {
		if e.Type == EvCost || e.Type == EvDestroy {
			got = append(got, string(e.Type)+":"+e.Zone+":"+e.Detail)
		}
	}
	if !slices.Equal(got, []string{"cost:0:upkeep", "destroy:1:upkeep"}) || g.hp[0] != 2 {
		t.Fatalf("order %v hp %d", got, g.hp[0])
	}
	if g.spells[0][0] == nil || g.spells[0][0].TurnsLeft != 2 || g.spells[0][1] != nil {
		t.Fatalf("zones %+v %+v", g.spells[0][0], g.spells[0][1])
	}
}

func TestSideLockKeepsBattleAndStance(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(1, 1, StanceAttack, 1))
	flyer := unit(3, 3, StanceAttack, 1)
	flyer.Card.Flying = true
	g.setField(1, flyer, unit(2, 2, StanceAttack, 1))
	castLabyrinth(t, g)
	mustApply(t, g, 0, "end_turn")
	if !hasActionID(g, 1, "to_battle") {
		t.Fatal("to_battle not legal under the lock")
	}
	g.forcePhase(PhaseMain2)
	if !hasActionID(g, 1, "stance:1") {
		t.Fatalf("stance not legal: %v", actionIDs(g, 1, ""))
	}
	g.forcePhase(PhaseBattle)
	if got := actionIDs(g, 1, "attack:"); len(got) != 0 {
		t.Fatalf("attacks %v", got)
	}
	flyer.Attacked, flyer.ExtraAttacks = true, 1
	if got := actionIDs(g, 1, "attack:"); len(got) != 0 {
		t.Fatalf("attacks with an extra attack %v", got)
	}
}
