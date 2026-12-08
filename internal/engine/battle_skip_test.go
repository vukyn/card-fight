package engine

import (
	"errors"
	"slices"
	"testing"
)

func TestSkipBattleRemovesToBattleThisTurn(t *testing.T) {
	g := setup(t)
	if !hasAction(g, 0, "to_battle") {
		t.Fatal("setup: to_battle should be legal before the skip")
	}
	start := len(g.log)
	if err := castAPI(g, hookCast, TriggerCast).SkipBattle(); err != nil {
		t.Fatal(err)
	}
	if hasAction(g, 0, "to_battle") || !hasAction(g, 0, "end_turn") {
		t.Fatalf("legal after skip: %+v", g.LegalActions(0))
	}
	evs := g.log[start:]
	if len(evs) != 1 || evs[0].Type != EvBattleSkip || evs[0].Player != 0 || evs[0].Card == nil || evs[0].Card.ID != "bolt" {
		t.Fatalf("events %+v, want one battle_skip of bolt", evs)
	}
}

func TestSkipBattleResetsNextTurn(t *testing.T) {
	g := setup(t)
	if err := castAPI(g, hookCast, TriggerCast).SkipBattle(); err != nil {
		t.Fatal(err)
	}
	mustApply(t, g, 0, "end_turn")
	if g.Current() != 1 || !hasAction(g, 1, "to_battle") {
		t.Fatalf("opponent turn: current %d, legal %+v", g.Current(), g.LegalActions(1))
	}
	mustApply(t, g, 1, "end_turn")
	if g.Current() != 0 || !hasAction(g, 0, "to_battle") {
		t.Fatalf("caster's next turn: current %d, legal %+v", g.Current(), g.LegalActions(0))
	}
}

func TestSkipBattleRefusedOutsideCast(t *testing.T) {
	g := setup(t)
	for _, hook := range []hookKind{hookChoice, hookActivate, hookCastGate, hookDestroyed, hookOptions} {
		before := len(g.log)
		err := castAPI(g, hook, TriggerCast).SkipBattle()
		if !errors.Is(err, ErrBadSkipBattle) || g.noBattle || len(g.log) != before {
			t.Fatalf("hook %d: err %v noBattle %v", hook, err, g.noBattle)
		}
	}
	if !hasAction(g, 0, "to_battle") {
		t.Fatal("a refused skip removed to_battle")
	}
}

func TestSkipBattleAfterGameOverDoesNothing(t *testing.T) {
	g := setup(t)
	g.ForceGameOverForTest(1)
	before := len(g.log)
	if err := castAPI(g, hookCast, TriggerCast).SkipBattle(); err != nil || g.noBattle || len(g.log) != before {
		t.Fatalf("err %v noBattle %v events %d", err, g.noBattle, len(g.log)-before)
	}
}

func TestPhaseReadsCurrentPhase(t *testing.T) {
	g := setup(t)
	for _, hook := range allHooks {
		if got := castAPI(g, hook, TriggerCast).Phase(); got != PhaseMain1 {
			t.Fatalf("hook %d: phase %q, want main1", hook, got)
		}
	}
	g.forcePhase(PhaseMain2)
	if got := castAPI(g, hookCast, TriggerCast).Phase(); got != PhaseMain2 {
		t.Fatalf("phase %q, want main2", got)
	}
}

func TestPayHPInCastChoice(t *testing.T) {
	g := setup(t)
	g.hp[0] = 30
	if err := castAPI(g, hookChoice, TriggerCast).PayHP(5); err != nil {
		t.Fatal(err)
	}
	if e := g.log[len(g.log)-1]; g.hp[0] != 25 || e.Type != EvCost || e.Amount != 5 || e.Detail != "hp" {
		t.Fatalf("hp %d event %+v", g.hp[0], e)
	}
	before := len(g.log)
	if err := castAPI(g, hookChoice, TriggerPerTurn).PayHP(5); !errors.Is(err, ErrBadPayment) || g.hp[0] != 25 || len(g.log) != before {
		t.Fatalf("per_turn choice: err %v hp %d", err, g.hp[0])
	}
}

func TestGraveCardsZeroPresenceListsAllMonsters(t *testing.T) {
	g := setup(t)
	whelp := Card{ID: "whelp", Name: "Whelp", Faction: "dragon"}
	goblin := Card{ID: "goblin", Name: "Goblin"}
	spell := Card{ID: "spell", Name: "Spell", Type: CardTypeSpell, Spell: SpellInstant}
	g.discard[0] = []Card{goblin, spell, whelp, goblin}
	got := graveIDs(effectAPI{g: g, hook: hookCastGate, owner: 0}.GraveCards("", Presence{}))
	if !slices.Equal(got, []string{"goblin", "whelp", "goblin"}) { // every copy since EFX-092
		t.Fatalf("grave %v, want [goblin whelp goblin]", got)
	}
}
