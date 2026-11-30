package engine

import (
	"errors"
	"fmt"
	"testing"
)

// phaseSeq renders events as "type" or "type detail" for phase/game_over events.
func phaseSeq(evts []Event) []string {
	out := make([]string, 0, len(evts))
	for _, e := range evts {
		s := string(e.Type)
		if e.Detail != "" && (e.Type == EvPhaseStart || e.Type == EvPhaseEnd || e.Type == EvGameOver) {
			s += " " + e.Detail
		}
		out = append(out, s)
	}
	return out
}

func legalIDs(g *Game, p PlayerID) []string {
	var ids []string
	for _, a := range g.LegalActions(p) {
		ids = append(ids, a.ID)
	}
	return ids
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNewStartsInMain1WithTurnStart(t *testing.T) {
	g := newDefault(t, 1)
	if g.Phase() != PhaseMain1 {
		t.Fatalf("phase=%q", g.Phase())
	}
	var got []string
	for _, s := range phaseSeq(g.Log()) {
		switch s {
		case "turn_start", "phase_start draw", "phase_end draw", "phase_start main1":
			got = append(got, s)
		}
	}
	want := []string{"turn_start", "phase_start draw", "phase_end draw", "phase_start main1"}
	if !equalStrings(got, want) {
		t.Fatalf("got %v", got)
	}
	for _, e := range g.Log() {
		if (e.Type == EvPhaseStart || e.Type == EvPhaseEnd) && (e.Player != g.Current() || e.Card != nil) {
			t.Fatalf("bad phase event %+v", e)
		}
	}
}

func TestTurn1HasNoToBattle(t *testing.T) {
	g := newDefault(t, 1)
	cur := g.Current()
	if hasPrefixID(g, cur, "to_battle") {
		t.Fatal("to_battle offered on turn 1")
	}
	if !hasPrefixID(g, cur, "end_turn") {
		t.Fatal("end_turn missing")
	}
}

func TestPhaseFlowFullTurn(t *testing.T) {
	g := setup(t)
	g.hands[0] = []Card{{ID: "a"}}
	if got, want := legalIDs(g, 0), []string{"summon:0:0:attack", "summon:0:0:defense", "summon:0:1:attack", "summon:0:1:defense", "summon:0:2:attack", "summon:0:2:defense", "to_battle", "end_turn"}; !equalStrings(got, want) {
		t.Fatalf("main1 %v", got)
	}
	mustApply(t, g, 0, "to_battle")
	if g.Phase() != PhaseBattle {
		t.Fatalf("phase=%q", g.Phase())
	}
	if hasPrefixID(g, 0, "summon:") || hasPrefixID(g, 0, "stance:") || !hasPrefixID(g, 0, "end_battle") || !hasPrefixID(g, 0, "end_turn") {
		t.Fatalf("battle %v", legalIDs(g, 0))
	}
	mustApply(t, g, 0, "end_battle")
	if g.Phase() != PhaseMain2 {
		t.Fatalf("phase=%q", g.Phase())
	}
	if !hasPrefixID(g, 0, "summon:") || hasPrefixID(g, 0, "attack:") || hasPrefixID(g, 0, "to_battle") || hasPrefixID(g, 0, "end_battle") {
		t.Fatalf("main2 %v", legalIDs(g, 0))
	}
}

func TestActionEventComesFirst(t *testing.T) {
	g := setup(t)
	for _, id := range []string{"to_battle", "end_battle", "end_turn"} {
		evts := mustApply(t, g, 0, id)
		if len(evts) == 0 || string(evts[0].Type) != id {
			t.Fatalf("%s: %v", id, phaseSeq(evts))
		}
	}
}

func TestEndTurnEventOrder(t *testing.T) {
	g := setup(t)
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	evts := mustApply(t, g, 0, "end_turn")
	want := []string{"end_turn", "phase_end main2", "phase_start end", "phase_end end", "turn_start",
		"phase_start draw", "draw", "phase_end draw", "phase_start main1"}
	if got := phaseSeq(evts); !equalStrings(got, want) {
		t.Fatalf("got %v", got)
	}
	// phase_end(end) belongs to the ending turn; turn_start to the new one.
	if e := evts[3]; e.Turn != 3 || e.Player != 0 {
		t.Fatalf("phase_end end: turn=%d player=%d", e.Turn, e.Player)
	}
	if e := evts[4]; e.Turn != 4 || e.Player != 1 {
		t.Fatalf("turn_start: turn=%d player=%d", e.Turn, e.Player)
	}
	if g.Current() != 1 || g.Turn() != 4 || g.Phase() != PhaseMain1 {
		t.Fatalf("cur=%d turn=%d phase=%q", g.Current(), g.Turn(), g.Phase())
	}
}

func TestEndTurnFromMain1SkipsBattle(t *testing.T) {
	g := setup(t)
	for _, s := range phaseSeq(mustApply(t, g, 0, "end_turn")) {
		if s == "phase_start battle" || s == "phase_start main2" {
			t.Fatalf("unexpected %s", s)
		}
	}
}

func TestAttackRejectedAfterEndBattle(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(10, 10, StanceAttack, 1))
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "end_battle")
	if _, err := g.Apply(0, "attack:0:direct"); !errors.Is(err, ErrIllegalAction) {
		t.Fatalf("err=%v", err)
	}
	if g.hp[1] != 30 {
		t.Fatalf("hp=%d", g.hp[1])
	}
}

func TestDeckOutAtDrawPhase(t *testing.T) {
	g := setup(t)
	g.decks[1] = nil
	mustApply(t, g, 0, "end_turn")
	if w, over := g.Winner(); !over || w != 0 {
		t.Fatalf("winner=%d over=%v", w, over)
	}
	seq := phaseSeq(g.Log())
	if last := seq[len(seq)-1]; last != "game_over deck_out" {
		t.Fatalf("last=%s", last)
	}
	if g.Phase() == PhaseMain1 {
		t.Fatal("entered main1 after deck out")
	}
}

func discardIDs(n int) []string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("discard:%d", i)
	}
	return ids
}

func TestEndPhaseDiscardDownToFive(t *testing.T) {
	g := setup(t)
	g.hands[0] = deckOf(7, 1, 1)
	mustApply(t, g, 0, "end_turn")
	if g.Phase() != PhaseEnd || g.Current() != 0 {
		t.Fatalf("phase=%s current=%d", g.Phase(), g.Current())
	}
	if got := legalIDs(g, 0); !equalStrings(got, discardIDs(7)) {
		t.Fatalf("legal=%v", got)
	}
	ev := mustApply(t, g, 0, "discard:0")
	if ev[0].Type != EvDiscard || ev[0].Player != 0 || ev[0].Card == nil {
		t.Fatalf("first event=%+v", ev[0])
	}
	if g.Phase() != PhaseEnd || g.Current() != 0 {
		t.Fatalf("after 1st discard phase=%s current=%d", g.Phase(), g.Current())
	}
	if got := legalIDs(g, 0); !equalStrings(got, discardIDs(6)) {
		t.Fatalf("legal=%v", got)
	}
	ev = mustApply(t, g, 0, "discard:0")
	if ev[0].Type != EvDiscard {
		t.Fatalf("first event=%+v", ev[0])
	}
	last := ev[len(ev)-1]
	if last.Type != EvPhaseStart || last.Detail != string(PhaseMain1) || last.Player != 1 {
		t.Fatalf("last=%+v", last)
	}
	if g.Current() != 1 {
		t.Fatalf("current=%d", g.Current())
	}
	if len(g.discard[0]) != 2 || len(g.hands[0]) != 5 {
		t.Fatalf("discard=%d hand=%d", len(g.discard[0]), len(g.hands[0]))
	}
}

func TestEndPhaseNoDiscardAtFive(t *testing.T) {
	g := setup(t)
	g.hands[0] = deckOf(5, 1, 1)
	ev := mustApply(t, g, 0, "end_turn")
	for _, e := range ev {
		if e.Type == EvDiscard {
			t.Fatal("unexpected discard")
		}
	}
	if g.Current() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("current=%d phase=%s", g.Current(), g.Phase())
	}
}

func TestMaxHandZeroMeansNoLimit(t *testing.T) {
	r := DefaultRuleset()
	r.MaxHand = 0
	g, err := New(r, [2][]Card{deckOf(30, 10, 10), deckOf(30, 10, 10)}, 1)
	if err != nil {
		t.Fatal(err)
	}
	g.forceState(0, 3)
	g.hands[0] = deckOf(9, 1, 1)
	mustApply(t, g, 0, "end_turn")
	if g.Current() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("current=%d phase=%s", g.Current(), g.Phase())
	}
}

func TestLongGameReachesDeckOut(t *testing.T) {
	g := newDefault(t, 1)
	maxHand := g.rules.MaxHand
	for i := 0; i < 200; i++ {
		if _, over := g.Winner(); over {
			break
		}
		p := g.Current()
		id := "end_turn"
		if hasPrefixID(g, p, "discard:0") {
			id = "discard:0"
		}
		ev := mustApply(t, g, p, id)
		for _, e := range ev {
			if e.Type == EvTurnStart && len(g.hands[p]) > maxHand {
				t.Fatalf("player %d passed with hand %d", p, len(g.hands[p]))
			}
		}
	}
	if _, over := g.Winner(); !over {
		t.Fatal("game not over after 200 actions")
	}
	log := g.Log()
	if last := log[len(log)-1]; last.Type != EvGameOver || last.Detail != "deck_out" {
		t.Fatalf("last=%+v", last)
	}
}

// graveFake: an "omen" card offers its owner a skip-only decision when it reaches the
// graveyard (offers per card, default 1); onChoice, when set, runs on every answer.
type graveFake struct {
	offers   int
	onChoice func()
	choices  []string
}

func (f *graveFake) Handles(cardID string) bool            { return cardID == "omen" }
func (f *graveFake) OnDestroyed(EffectAPI, PlayerID, Card) {}
func (f *graveFake) ChoiceOptions(EffectAPI, PlayerID, Card, string) []ChoiceOption {
	return []ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
}

func (f *graveFake) OnKill(EffectAPI, PlayerID, Card)             {}
func (f *graveFake) OnAttack(EffectAPI, PlayerID, Card) AttackMod { return AttackMod{} }
func (f *graveFake) OnCast(EffectAPI, PlayerID, Card)             {}
func (f *graveFake) OnTurnEnd(EffectAPI, PlayerID, Card)          {}
func (f *graveFake) OnActivate(EffectAPI, PlayerID, Card, string) {}

func (f *graveFake) OnGraveyard(api EffectAPI, _ PlayerID, card Card) {
	if card.ID != "omen" {
		return
	}
	for range max(f.offers, 1) {
		api.Offer("", false)
	}
}

func (f *graveFake) OnChoice(_ EffectAPI, _ PlayerID, _ Card, _ string, id string) {
	f.choices = append(f.choices, id)
	if f.onChoice != nil {
		f.onChoice()
	}
}

func omenCard() Card {
	return Card{ID: "omen", Name: "Omen", ATK: 1, DEF: 1, Effects: []Effect{{Trigger: "graveyard"}}}
}

// endWithOmen: player 0 in the End phase of turn 3 holding the omen first, then filler cards
// up to hand cards in all.
func endWithOmen(t *testing.T, f *graveFake, hand int) *Game {
	t.Helper()
	g := setup(t)
	g.effects = f
	g.hands[0] = append([]Card{omenCard()}, deckOf(hand-1, 1, 1)...)
	mustApply(t, g, 0, "end_turn")
	if g.Phase() != PhaseEnd {
		t.Fatalf("phase=%s, want end", g.Phase())
	}
	return g
}

func hasEvent(evts []Event, typ EventType) bool {
	for _, e := range evts {
		if e.Type == typ {
			return true
		}
	}
	return false
}

func TestEndPhaseWaitsForDiscardDecision(t *testing.T) {
	f := &graveFake{}
	g := endWithOmen(t, f, 6)
	mustApply(t, g, 0, "discard:0")
	if g.Phase() != PhaseEnd || g.Turn() != 3 || g.Current() != 0 {
		t.Fatalf("phase=%s turn=%d current=%d, want end 3 0", g.Phase(), g.Turn(), g.Current())
	}
	if g.Actor() != 0 {
		t.Fatalf("actor=%d, want the discarder 0", g.Actor())
	}
	if got := legalIDs(g, 0); !equalStrings(got, []string{"choose:skip"}) {
		t.Fatalf("legal=%v", got)
	}
	mustApply(t, g, 0, "choose:skip")
	if g.Turn() != 4 || g.Current() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("turn=%d current=%d phase=%s, want 4 1 main1", g.Turn(), g.Current(), g.Phase())
	}
	if !equalStrings(f.choices, []string{"skip"}) {
		t.Fatalf("choices=%v", f.choices)
	}
}

func TestEndPhaseWaitsEvenWithoutDiscard(t *testing.T) {
	g := endWithOmen(t, &graveFake{}, 6)
	ev := mustApply(t, g, 0, "discard:0")
	if len(g.hands[0]) != g.rules.MaxHand {
		t.Fatalf("hand=%d, want the limit %d", len(g.hands[0]), g.rules.MaxHand)
	}
	if hasEvent(ev, EvTurnStart) || g.Turn() != 3 || g.Phase() != PhaseEnd {
		t.Fatalf("turn passed before the choice: turn=%d phase=%s events=%v", g.Turn(), g.Phase(), phaseSeq(ev))
	}
	ev = mustApply(t, g, 0, "choose:skip")
	if !hasEvent(ev, EvTurnStart) || g.Turn() != 4 {
		t.Fatalf("turn did not pass after the choice: turn=%d events=%v", g.Turn(), phaseSeq(ev))
	}
}

// After the choice the hand-limit check runs again: still over it, the player discards again.
func TestEndPhaseResumesIntoDiscard(t *testing.T) {
	g := endWithOmen(t, &graveFake{}, 7)
	mustApply(t, g, 0, "discard:0")
	mustApply(t, g, 0, "choose:skip")
	if g.Phase() != PhaseEnd || g.Turn() != 3 {
		t.Fatalf("phase=%s turn=%d, want end 3", g.Phase(), g.Turn())
	}
	if got := legalIDs(g, 0); !equalStrings(got, discardIDs(6)) {
		t.Fatalf("legal=%v", got)
	}
	mustApply(t, g, 0, "discard:0")
	if g.Turn() != 4 || g.Current() != 1 {
		t.Fatalf("turn=%d current=%d, want 4 1", g.Turn(), g.Current())
	}
}

func TestEndPhaseOpponentDecider(t *testing.T) {
	f := &graveFake{}
	g := setup(t)
	g.effects = f
	g.QueueOfferForTest(1, omenCard())
	ev := mustApply(t, g, 0, "end_turn")
	if hasEvent(ev, EvTurnStart) || g.Turn() != 3 || g.Phase() != PhaseEnd || g.Current() != 0 {
		t.Fatalf("turn passed before the choice: turn=%d phase=%s current=%d", g.Turn(), g.Phase(), g.Current())
	}
	if g.Actor() != 1 {
		t.Fatalf("actor=%d, want opponent 1", g.Actor())
	}
	if got := legalIDs(g, 1); !equalStrings(got, []string{"choose:skip"}) {
		t.Fatalf("legal=%v", got)
	}
	if got := legalIDs(g, 0); got != nil {
		t.Fatalf("current player legal=%v, want none", got)
	}
	mustApply(t, g, 1, "choose:skip")
	if g.Turn() != 4 || g.Current() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("turn=%d current=%d phase=%s, want 4 1 main1", g.Turn(), g.Current(), g.Phase())
	}
}

func TestEndPhaseSeveralDecisions(t *testing.T) {
	f := &graveFake{}
	g := setup(t)
	g.effects = f
	g.QueueOfferForTest(0, omenCard())
	g.QueueOfferForTest(1, omenCard())
	mustApply(t, g, 0, "end_turn")
	if g.Actor() != 0 || g.Turn() != 3 {
		t.Fatalf("actor=%d turn=%d, want 0 3", g.Actor(), g.Turn())
	}
	mustApply(t, g, 0, "choose:skip")
	if g.Actor() != 1 || g.Turn() != 3 || g.Phase() != PhaseEnd {
		t.Fatalf("after 1st: actor=%d turn=%d phase=%s, want 1 3 end", g.Actor(), g.Turn(), g.Phase())
	}
	mustApply(t, g, 1, "choose:skip")
	if g.Turn() != 4 || g.Current() != 1 || g.Phase() != PhaseMain1 {
		t.Fatalf("turn=%d current=%d phase=%s, want 4 1 main1", g.Turn(), g.Current(), g.Phase())
	}
	if len(f.choices) != 2 {
		t.Fatalf("choices=%v", f.choices)
	}
}

func TestEndPhaseGameOverStops(t *testing.T) {
	f := &graveFake{offers: 2}
	g := endWithOmen(t, f, 6)
	f.onChoice = func() { g.gameOver(1, "test") }
	mustApply(t, g, 0, "discard:0")
	mustApply(t, g, 0, "choose:skip")
	if _, over := g.Winner(); !over {
		t.Fatal("game not over")
	}
	if g.Turn() != 3 || g.Current() != 0 || g.Phase() != PhaseEnd {
		t.Fatalf("turn=%d current=%d phase=%s, want 3 0 end", g.Turn(), g.Current(), g.Phase())
	}
	if hasPrefixID(g, 0, "choose:") || hasPrefixID(g, 1, "choose:") {
		t.Fatal("choose actions after game over")
	}
	if _, err := g.Apply(0, "choose:skip"); !errors.Is(err, ErrGameOver) {
		t.Fatalf("err=%v, want ErrGameOver", err)
	}
	if len(f.choices) != 1 {
		t.Fatalf("choices=%v, the queued second decision must be dropped", f.choices)
	}
}

// A decision offered from on_graveyard opens and closes like one from on_destroyed: a
// graveyard-trigger card destroyed in battle asks its owner, then play returns to the attacker.
func TestGraveyardOfferOpensLikeDestroyed(t *testing.T) {
	f := &graveFake{}
	omen := omenCard()
	g := effectDuel(t, f, unit(7, 0, StanceAttack, 1), &Unit{Card: omen, Stance: StanceDefense, SummonedTurn: 1})
	mustApply(t, g, 0, "attack:0:0")
	if g.Actor() != 1 || g.viewDecision(1) == nil || g.viewDecision(1).Decider != 1 {
		t.Fatalf("actor=%d decision=%+v, want owner 1 deciding", g.Actor(), g.viewDecision(1))
	}
	if got := legalIDs(g, 1); !equalStrings(got, []string{"choose:skip"}) {
		t.Fatalf("legal=%v", got)
	}
	mustApply(t, g, 1, "choose:skip")
	if g.Actor() != 0 || g.Phase() != PhaseBattle || g.viewDecision(1) != nil {
		t.Fatalf("actor=%d phase=%s decision=%+v", g.Actor(), g.Phase(), g.viewDecision(1))
	}
}
