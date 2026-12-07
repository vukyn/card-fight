package engine

import (
	"reflect"
	"slices"
	"testing"
)

// Hand traps (RUL-030): a Từ tay monster answers a chain from the hand.

// handTrapCard is a monster with a from_hand effect; graveyard adds a Xuống mộ effect too.
func handTrapCard(id string, graveyard bool) Card {
	c := Card{ID: id, Name: "Moth " + id, ATK: 1, DEF: 1, Effects: []Effect{{Trigger: TriggerFromHand, Text: "x"}}}
	if graveyard {
		c.Effects = append(c.Effects, Effect{Trigger: TriggerGraveyard, Text: "y"})
	}
	return c
}

// plainCard is a monster with no effect.
func plainCard(id string) Card { return Card{ID: id, Name: id, ATK: 1, DEF: 1} }

// handFake is a chainFake that also runs hand traps: open says whether a card's gate is open
// (nil = always), negate decides what every hand trap returns. calls records each hand trap's
// gate as "gate:<id>" and each answer as "hand:<id>".
type handFake struct {
	*hookFake
	calls  *[]string
	open   func(c Card) bool
	negate bool
	seen   []LinkInfo // the link each OnTriggerHand answered
}

func (f *handFake) CanTriggerHand(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) bool {
	*f.calls = append(*f.calls, "gate:"+c.ID)
	return f.open == nil || f.open(c)
}

func (f *handFake) OnTriggerHand(_ EffectAPI, _ PlayerID, c Card, ev LinkInfo) ChainTrapResult {
	*f.calls = append(*f.calls, "hand:"+c.ID)
	f.seen = append(f.seen, ev)
	return ChainTrapResult{Negate: f.negate}
}

// handGame: seat 0 (the current player) has the per_turn owl in slot 0; seat 1 holds hand.
// Neither seat has a set trap; seat 0's hand is empty.
func handGame(t *testing.T, calls *[]string, negate bool, hand ...Card) (*Game, *handFake) {
	t.Helper()
	g := setup(t)
	hf := chainFake(calls, false)
	hf.onGraveyard = func(_ EffectAPI, _ PlayerID, c Card) { *calls = append(*calls, "graveyard:"+c.ID) }
	f := &handFake{hookFake: hf, calls: calls, negate: negate}
	g.effects = f
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1})
	g.hands[1] = slices.Clone(hand)
	return g, f
}

// TestHandWindowOpensForAnyHand: a non-empty hand opens the private window even with no hand
// trap in it, offering only skip; skip resolves the link.
func TestHandWindowOpensForAnyHand(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false, plainCard("twig"))
	mustApply(t, g, 0, "activate:field:0")
	d := g.decision
	if d == nil || d.Window != chainWindow || d.Decider != 1 || !d.Private || d.Card.ID != "owl" {
		t.Fatalf("decision %+v, want seat 1's private chain window on owl", d)
	}
	if got := optionIDs(d); !reflect.DeepEqual(got, []string{"skip"}) {
		t.Fatalf("options %v, want only skip", got)
	}
	if v := g.View(0).Decision; v == nil || len(v.Options) != 0 {
		t.Fatalf("seat 0 sees %+v, want the window with no options", v)
	}
	mustApply(t, g, 1, "choose:skip")
	if g.decision != nil || !slices.Contains(calls, "activate:owl") {
		t.Fatalf("decision %+v calls %v", g.decision, calls)
	}
}

// TestHandWindowClosedForEmptyHand: no hand card and no trap, no window.
func TestHandWindowClosedForEmptyHand(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false)
	mustApply(t, g, 0, "activate:field:0")
	if g.decision != nil || !slices.Contains(calls, "activate:owl") {
		t.Fatalf("decision %+v calls %v", g.decision, calls)
	}
}

// TestHandWindowClosedOnceUsed: with the mark spent and no set trap, a full hand opens nothing.
func TestHandWindowClosedOnceUsed(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false, handTrapCard("moth", false))
	g.handTrapUsed[1] = true
	mustApply(t, g, 0, "activate:field:0")
	if g.decision != nil || slices.Contains(calls, "gate:moth") {
		t.Fatalf("decision %+v calls %v", g.decision, calls)
	}
}

// TestHandWindowStillOpensForTrapOnceUsed: the mark closes only the hand rule; a firable trap
// still opens the window, without hand options.
func TestHandWindowStillOpensForTrapOnceUsed(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false, handTrapCard("moth", false))
	setChainTrap(g, 1, 0, chainTrap("t1"))
	g.handTrapUsed[1] = true
	mustApply(t, g, 0, "activate:field:0")
	if g.decision == nil {
		t.Fatal("no window")
	}
	if got := optionIDs(g.decision); !reflect.DeepEqual(got, []string{"trap:0", "skip"}) {
		t.Fatalf("options %v", got)
	}
}

// TestHandOptionOnlyForPassingHandTrap: a hand option names only a non-token monster with a
// from_hand effect whose gate is open; its label is the card name and card its id.
func TestHandOptionOnlyForPassingHandTrap(t *testing.T) {
	var calls []string
	token := handTrapCard("tok", false)
	token.Token = true
	spell := handTrapCard("spl", false)
	spell.Type = CardTypeSpell
	g, f := handGame(t, &calls, false, plainCard("twig"), handTrapCard("moth", false), handTrapCard("shut", false), token, spell)
	f.open = func(c Card) bool { return c.ID != "shut" }
	mustApply(t, g, 0, "activate:field:0")
	d := g.decision
	if d == nil {
		t.Fatal("no window")
	}
	if got := optionIDs(d); !reflect.DeepEqual(got, []string{"hand:1", "skip"}) {
		t.Fatalf("options %v, want hand:1 and skip", got)
	}
	if o := d.Options[0]; o.Label != "Moth moth" || o.LabelEN != "Moth moth" || o.Card != "moth" {
		t.Fatalf("hand option %+v", o)
	}
	if !slices.Contains(calls, "gate:shut") || slices.Contains(calls, "gate:tok") || slices.Contains(calls, "gate:spl") || slices.Contains(calls, "gate:twig") {
		t.Fatalf("gates run %v", calls)
	}
	legal := g.LegalActions(1)
	if !slices.ContainsFunc(legal, func(a Action) bool { return a.ID == "choose:hand:1" }) {
		t.Fatalf("choose:hand:1 not legal: %v", legal)
	}
	if _, err := g.Apply(1, "choose:hand:2"); err == nil {
		t.Fatal("choose:hand:2 (closed gate) accepted")
	}
}

// TestHandOptionOnePerCardID (final review Minor 5): two copies of one hand trap are one option, at
// the lowest index; another hand trap still gets its own. The second copy's gate is not asked.
func TestHandOptionOnePerCardID(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false, plainCard("twig"), handTrapCard("moth", false), handTrapCard("crow", false), handTrapCard("moth", false))
	mustApply(t, g, 0, "activate:field:0")
	d := g.decision
	if d == nil {
		t.Fatal("no window")
	}
	if got := optionIDs(d); !reflect.DeepEqual(got, []string{"hand:1", "hand:2", "skip"}) {
		t.Fatalf("options %v, want hand:1 (moth), hand:2 (crow) and skip", got)
	}
	if n := len(slices.DeleteFunc(slices.Clone(calls), func(c string) bool { return c != "gate:moth" })); n != 1 {
		t.Fatalf("moth gate asked %d times, want once: %v", n, calls)
	}
	if _, err := g.Apply(1, "choose:hand:3"); err == nil {
		t.Fatal("choose:hand:3 (the second copy) accepted")
	}
}

// TestHandAnswerSpendsCardAndNegates: answering spends the card to the graveyard (its Xuống mộ
// fires), emits hand_trap, sets the mark and pushes a hand link whose negate cancels the owl.
func TestHandAnswerSpendsCardAndNegates(t *testing.T) {
	var calls []string
	g, f := handGame(t, &calls, true, plainCard("twig"), handTrapCard("moth", true))
	var all []Event
	all = append(all, mustApply(t, g, 0, "activate:field:0")...)
	all = append(all, mustApply(t, g, 1, "choose:hand:1")...)
	if g.decision != nil {
		t.Fatalf("window still open: %+v", g.decision)
	}
	if len(g.hands[1]) != 1 || g.hands[1][0].ID != "twig" {
		t.Fatalf("hand %v", g.hands[1])
	}
	if n := len(g.discard[1]); n != 1 || g.discard[1][0].ID != "moth" {
		t.Fatalf("discard %v", g.discard[1])
	}
	if !g.handTrapUsed[1] || g.handTrapUsed[0] {
		t.Fatalf("marks %v", g.handTrapUsed)
	}
	if slices.Contains(calls, "activate:owl") {
		t.Fatalf("negated owl resolved: %v", calls)
	}
	if want := []string{"activate:owl"}; len(f.seen) != 1 || f.seen[0].Card.ID != "owl" || f.seen[0].Kind != "activate" {
		t.Fatalf("hand trap answered %+v, want %v", f.seen, want)
	}
	// Order: hand_trap, the hand link's chain event, its effect, the owl's negate, then Xuống mộ.
	var got []string
	for _, e := range all {
		switch e.Type {
		case EvHandTrap, EvNegate:
			got = append(got, string(e.Type)+":"+e.Card.ID)
		case EvChain:
			got = append(got, "chain:"+e.Card.ID+":"+e.Detail+":"+e.Trigger)
		case EvEffect:
			got = append(got, "effect:"+e.Detail+":"+e.Card.ID)
		}
	}
	want := []string{"chain:owl:activate:per_turn", "hand_trap:moth", "chain:moth:hand:from_hand", "effect:from_hand:moth", "negate:owl", "effect:graveyard:moth"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events %v\nwant   %v", got, want)
	}
	if i := slices.Index(calls, "graveyard:moth"); i < 0 || i < slices.Index(calls, "hand:moth") {
		t.Fatalf("Xuống mộ not run after the chain: %v", calls)
	}
	// The public answer event hides the hand index: detail "hand", the card named by its label.
	var answers []string
	for _, e := range eventsOf(all, EvDecision) {
		if e.Detail != "open" {
			answers = append(answers, e.Detail+"|"+e.Label)
		}
	}
	if !reflect.DeepEqual(answers, []string{"hand|Moth moth"}) {
		t.Fatalf("answer events %v, want hand|Moth moth", answers)
	}
	ht := eventsOf(all, EvHandTrap)
	if len(ht) != 1 || ht[0].Player != 1 {
		t.Fatalf("hand_trap events %+v", ht)
	}
}

// TestHandLinkAnsweredByOtherSide: the other side may answer the hand link, here with a chain
// trap that negates it: the hand trap's result never runs, the owl resolves, and the card and
// the mark stay spent.
func TestHandLinkAnsweredByOtherSide(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, true, handTrapCard("moth", false))
	g.effects.(*handFake).onTriggerChain = func(_ EffectAPI, _ PlayerID, c Card, _ LinkInfo) ChainTrapResult {
		calls = append(calls, "chain:"+c.ID)
		return ChainTrapResult{Negate: true}
	}
	setChainTrap(g, 0, 1, chainTrap("t0"))
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 1, "choose:hand:0")
	d := g.decision
	if d == nil || d.Window != chainWindow || d.Decider != 0 || d.Card.ID != "moth" {
		t.Fatalf("decision %+v, want seat 0's window on the hand link", d)
	}
	if got := optionIDs(d); !reflect.DeepEqual(got, []string{"trap:1", "skip"}) {
		t.Fatalf("options %v", got)
	}
	evs := mustApply(t, g, 0, "choose:trap:1")
	if g.decision != nil {
		t.Fatalf("window still open: %+v", g.decision)
	}
	if slices.Contains(calls, "hand:moth") || !slices.Contains(calls, "activate:owl") {
		t.Fatalf("calls %v", calls)
	}
	if ng := eventsOf(evs, EvNegate); len(ng) != 1 || ng[0].Card.ID != "moth" {
		t.Fatalf("negate events %+v", ng)
	}
	if len(g.hands[1]) != 0 || len(g.discard[1]) != 1 || !g.handTrapUsed[1] {
		t.Fatalf("hand %v discard %v marks %v", g.hands[1], g.discard[1], g.handTrapUsed)
	}
}

// TestHandAnswerHandAnswer: the other side may answer a hand link from its own hand too.
func TestHandAnswerHandAnswer(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, true, handTrapCard("moth", false))
	g.hands[0] = []Card{handTrapCard("crow", false)}
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 1, "choose:hand:0")
	if d := g.decision; d == nil || d.Decider != 0 || !reflect.DeepEqual(optionIDs(d), []string{"hand:0", "skip"}) {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:hand:0")
	if g.decision != nil {
		t.Fatalf("window still open: %+v", g.decision)
	}
	// crow negates moth, so moth's result never runs and the owl resolves.
	if !reflect.DeepEqual(calls, []string{"gate:moth", "gate:crow", "hand:crow", "activate:owl"}) {
		t.Fatalf("calls %v", calls)
	}
	if g.handTrapUsed != [2]bool{true, true} {
		t.Fatalf("marks %v", g.handTrapUsed)
	}
}

// TestHandMarkBlocksSecondUseAndResets: after one answer the seat's next window that turn opens
// no hand option (and none at all without a trap); the next turn start clears both marks.
func TestHandMarkBlocksSecondUseAndResets(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false, handTrapCard("moth", false), handTrapCard("moth2", false))
	g.setField(0, &Unit{Card: perTurnCard("owl"), Stance: StanceDefense, SummonedTurn: 1}, &Unit{Card: perTurnCard("lark"), Stance: StanceDefense, SummonedTurn: 1})
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 1, "choose:hand:0")
	if g.decision != nil {
		t.Fatalf("window open: %+v", g.decision)
	}
	before := len(calls)
	mustApply(t, g, 0, "activate:field:1")
	if g.decision != nil || slices.Contains(calls[before:], "gate:moth2") || !slices.Contains(calls, "activate:lark") {
		t.Fatalf("second window %+v calls %v", g.decision, calls)
	}
	mustApply(t, g, 0, "end_turn")
	if g.handTrapUsed != [2]bool{} {
		t.Fatalf("marks after turn start %v", g.handTrapUsed)
	}
	if !g.handWindow(1) {
		t.Fatal("seat 1 may not answer from the hand on the new turn")
	}
}

// TestHandWindowNeedsHandTrapEffects: without HandTrapEffects no hand window ever opens.
func TestHandWindowNeedsHandTrapEffects(t *testing.T) {
	var calls []string
	g, _ := handGame(t, &calls, false, handTrapCard("moth", false))
	g.effects = chainFake(&calls, false)
	mustApply(t, g, 0, "activate:field:0")
	if g.decision != nil {
		t.Fatalf("decision %+v", g.decision)
	}
}

// TestHandTrapUnderMonsterNegation: monster negation (EFX-080) covers monsters on the field only.
// With seat 1's side negated by a Royal Edict, seat 1's hand trap is still offered and still
// answers; the negated field monster of seat 1 is not offered.
func TestHandTrapUnderMonsterNegation(t *testing.T) {
	var calls []string
	g, f := handGame(t, &calls, true, handTrapCard("moth", false))
	g.setField(1, &Unit{Card: handTrapCard("onfield", false), Stance: StanceDefense, SummonedTurn: 1})
	castEdict(t, g, 0)
	if !g.sideNegated(1) || !g.negated(1, 0) || g.sideNegated(0) {
		t.Fatalf("negation: side 1 %v, slot 1/0 %v, side 0 %v", g.sideNegated(1), g.negated(1, 0), g.sideNegated(0))
	}
	mustApply(t, g, 0, "activate:field:0")
	if got := optionIDs(g.decision); !reflect.DeepEqual(got, []string{"hand:0", "skip"}) {
		t.Fatalf("options %v, want hand:0 and skip", got)
	}
	mustApply(t, g, 1, "choose:hand:0")
	if len(f.seen) != 1 || slices.Contains(calls, "activate:owl") || slices.Contains(calls, "gate:onfield") {
		t.Fatalf("seen %+v calls %v", f.seen, calls)
	}
}
