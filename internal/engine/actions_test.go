package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func mustApply(t *testing.T, g *Game, p PlayerID, id string) []Event {
	t.Helper()
	ev, err := g.Apply(p, id)
	if err != nil {
		t.Fatalf("Apply(%s): %v", id, err)
	}
	// Between actions nothing is left half done (RUL-018): pending steps only wait on an open
	// decision, and a chain is open only while a decision is.
	if len(g.pending) != 0 && g.decision == nil && !g.over {
		t.Fatalf("Apply(%s): %d steps pending with no decision open", id, len(g.pending))
	}
	if len(g.chain) != 0 && g.decision == nil {
		t.Fatalf("Apply(%s): chain of %d open with no decision", id, len(g.chain))
	}
	return ev
}

func TestTurn1NoAttackActions(t *testing.T) {
	g := setup(t)
	g.forceState(0, 1)
	g.hands[0] = []Card{{ID: "a", ATK: 5, DEF: 5}}
	mustApply(t, g, 0, "summon:0:0:attack")
	g.fields[0][0].SummonedTurn = 0
	if hasPrefixID(g, 0, "to_battle") || hasPrefixID(g, 0, "attack:") {
		t.Fatal("battle offered on turn 1")
	}
}

func TestSummonOncePerTurn(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}, {ID: "b"}}
	mustApply(t, g, 0, "summon:0:0:attack")
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("second summon offered")
	}
}

func TestSummonBlockedWhenFieldFull(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	g.setField(0, unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1), unit(1, 1, StanceAttack, 1))
	if hasPrefixID(g, 0, "summon:") {
		t.Fatal("summon offered with full field")
	}
}

func TestSummonedCanAttackSameTurnByDefault(t *testing.T) {
	g := setup(t)
	g.forceState(0, 3)
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	g.setField(1)
	mustApply(t, g, 0, "summon:0:0:attack")
	mustApply(t, g, 0, "to_battle")
	if !hasPrefixID(g, 0, "attack:0:direct") {
		t.Fatal("new attack-stance unit should attack the turn it is summoned")
	}
}

func TestTurn1StillNoBattle(t *testing.T) {
	g := setup(t)
	g.forceState(0, 1)
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	mustApply(t, g, 0, "summon:0:0:attack")
	if hasPrefixID(g, 0, "to_battle") {
		t.Fatal("battle offered on turn 1")
	}
}

func TestRulesetCanDisableSameTurnAttack(t *testing.T) {
	g := setup(t)
	g.forceState(0, 3)
	g.rules.SummonedCanAttack = false
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	mustApply(t, g, 0, "summon:0:0:attack")
	mustApply(t, g, 0, "to_battle")
	if hasPrefixID(g, 0, "attack:") {
		t.Fatal("new unit attacks although the ruleset forbids it")
	}
}

func TestSummonedCanAttackTwoTurnsLater(t *testing.T) {
	g := setup(t)
	g.rules.SummonedCanAttack = false
	g.hands[0] = []Card{{ID: "a", ATK: 5}}
	mustApply(t, g, 0, "summon:0:0:attack")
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
	mustApply(t, g, 0, "summon:0:0:defense")
	if hasPrefixID(g, 0, "stance:") {
		t.Fatal("stance offered for new unit")
	}
}

func TestStanceOncePerCard(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(5, 5, StanceAttack, 1))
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
	g.setField(1, unit(5, 5, StanceAttack, 1))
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
	mustApply(t, g, 0, "summon:0:0:attack")
	if _, err := g.Apply(0, "summon:0:0:attack"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("err=%v", err)
	}
}

func TestLegalActionsOrder(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	g.setField(0, unit(5, 5, StanceAttack, 1))
	var ids []string
	for _, a := range g.LegalActions(0) {
		ids = append(ids, a.ID)
	}
	want := []string{"summon:0:1:attack", "summon:0:1:defense", "summon:0:2:attack", "summon:0:2:defense", "stance:0", "to_battle", "end_turn"}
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
	g.setField(0, unit(10, 10, StanceAttack, 1))
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 0, "end_battle")
	if hasPrefixID(g, 0, "stance:0") {
		t.Fatal("unit that attacked can change stance in main2")
	}
}

func TestAttackerRegainsStanceNextOwnTurn(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(5, 5, StanceAttack, 1))
	g.setField(1, unit(1, 10, StanceDefense, 1))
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
	g.setField(0, unit(5, 5, StanceAttack, 1))
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	if !hasPrefixID(g, 0, "stance:0") {
		t.Fatal("unit that did not attack cannot change stance")
	}
}

func TestSummonChoosesSlot(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a", ATK: 5, DEF: 5}}
	mustApply(t, g, 0, "summon:0:2:attack")
	if len(g.fields[0]) != g.rules.MaxField {
		t.Fatalf("field length %d, want %d", len(g.fields[0]), g.rules.MaxField)
	}
	if g.fields[0][0] != nil || g.fields[0][1] != nil {
		t.Fatal("summon filled the wrong slot")
	}
	if u := g.fields[0][2]; u == nil || u.Card.ID != "a" || u.Stance != StanceAttack || u.SummonedTurn != g.turn {
		t.Fatalf("slot 2 = %+v", u)
	}
}

func TestSummonIntoFreedMiddleSlot(t *testing.T) {
	g := setup(t)
	g.forcePhase(PhaseBattle)
	g.hands[0] = []Card{{ID: "new", ATK: 4, DEF: 4}}
	g.setField(0, unit(3, 3, StanceAttack, 1), unit(1, 0, StanceAttack, 1), unit(2, 2, StanceDefense, 1))
	g.setField(1, unit(5, 0, StanceAttack, 1))
	mustApply(t, g, 0, "attack:1:0") // slot 1 loses and is destroyed
	if g.fields[0][1] != nil {
		t.Fatal("slot 1 not emptied")
	}
	mustApply(t, g, 0, "end_battle")
	var summons []string
	for _, id := range legalIDs(g, 0) {
		if len(id) > 7 && id[:7] == "summon:" {
			summons = append(summons, id)
		}
	}
	if want := []string{"summon:0:1:attack", "summon:0:1:defense"}; !equalStrings(summons, want) {
		t.Fatalf("summons %v, want %v", summons, want)
	}
	mustApply(t, g, 0, "summon:0:1:defense")
	if u := g.fields[0][1]; u == nil || u.Card.ID != "new" || u.Stance != StanceDefense {
		t.Fatalf("slot 1 = %+v", u)
	}
	if g.fields[0][0].Card.ATK != 3 || g.fields[0][2].Card.ATK != 2 {
		t.Fatal("neighbouring slots changed")
	}
}

func TestOldSummonIDRejected(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	n := len(g.Log())
	for _, id := range []string{"summon:0:attack", "summon:0:defense", "summon:0:3:attack", "summon:0:-1:attack"} {
		if _, err := g.Apply(0, id); !errors.Is(err, ErrIllegalAction) {
			t.Fatalf("%s: err=%v", id, err)
		}
	}
	if len(g.Log()) != n || len(g.hands[0]) != 1 || occupied(g, 0) != 0 {
		t.Fatal("state changed")
	}
}

func TestLegalSummonListsOnlyEmptySlots(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}, {ID: "b"}}
	g.fields[0][1] = unit(5, 5, StanceAttack, 1)
	var got []Action
	for _, a := range g.LegalActions(0) {
		if a.Type == ActSummon {
			got = append(got, a)
		}
	}
	type want struct {
		id         string
		hand, slot int
		stance     Stance
	}
	wants := []want{
		{"summon:0:0:attack", 0, 0, StanceAttack}, {"summon:0:0:defense", 0, 0, StanceDefense},
		{"summon:0:2:attack", 0, 2, StanceAttack}, {"summon:0:2:defense", 0, 2, StanceDefense},
		{"summon:1:0:attack", 1, 0, StanceAttack}, {"summon:1:0:defense", 1, 0, StanceDefense},
		{"summon:1:2:attack", 1, 2, StanceAttack}, {"summon:1:2:defense", 1, 2, StanceDefense},
	}
	if len(got) != len(wants) {
		t.Fatalf("got %d summons: %+v", len(got), got)
	}
	for i, w := range wants {
		a := got[i]
		if a.ID != w.id || a.HandIdx != w.hand || a.FieldIdx != w.slot || a.Stance != w.stance || a.AttackerIdx != -1 || a.TargetIdx != -1 {
			t.Fatalf("summon %d = %+v, want %+v", i, a, w)
		}
	}
}

func TestSummonEventCarriesSlot(t *testing.T) {
	for _, slot := range []int{0, 2} {
		g := setup(t)
		g.hands[0] = []Card{{ID: "a"}}
		evts := mustApply(t, g, 0, fmt.Sprintf("summon:0:%d:attack", slot))
		if len(evts) == 0 || evts[0].Type != EvSummon || evts[0].Slot == nil || *evts[0].Slot != slot {
			t.Fatalf("slot %d: events %+v", slot, evts)
		}
		b, err := json.Marshal(evts[0])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), fmt.Sprintf(`"slot":%d`, slot)) {
			t.Fatalf("slot %d: json %s", slot, b)
		}
		// Log and ViewEvents hand out their own copy of the slot.
		for _, e := range append(g.Log(), ViewEvents(g.Log(), 1)...) {
			if e.Type == EvSummon {
				*e.Slot = 99
			}
		}
		for _, e := range g.log {
			if e.Type == EvSummon && *e.Slot != slot {
				t.Fatal("event copies share the Slot pointer")
			}
		}
	}
	// Events other than summon carry no slot.
	g := setup(t)
	for _, e := range mustApply(t, g, 0, "end_turn") {
		if e.Slot != nil {
			t.Fatalf("%s carries a slot", e.Type)
		}
	}
}
