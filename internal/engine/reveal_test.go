package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Lua API v33: DeckCount, RevealTop, Revealed and TakeRevealed (EFX-055 card 11, Fortune Reading).

var (
	revA = Card{ID: "rev_a", Name: "Rev A", ATK: 1, DEF: 1}
	revB = Card{ID: "rev_b", Name: "Rev B", ATK: 1, DEF: 1}
	revC = Card{ID: "rev_c", Name: "Rev C", ATK: 1, DEF: 1}
	revD = Card{ID: "rev_d", Name: "Rev D", ATK: 1, DEF: 1}
	revE = Card{ID: "rev_e", Name: "Rev E", ATK: 1, DEF: 1}
)

func fortune() Card { return instant("fortune", "Fortune") }

func revealGame(t *testing.T, deck ...Card) *Game {
	t.Helper()
	g := setup(t)
	if len(deck) == 0 {
		deck = []Card{revA, revB, revC, revD, revE}
	}
	g.decks[0] = slices.Clone(deck)
	return g
}

func revealAPI(g *Game, hook hookKind, trigger string) effectAPI {
	return effectAPI{g: g, hook: hook, owner: 0, card: fortune(), slot: -1, trigger: trigger}
}

func revealedIDs(rs []RevealedCard) string {
	parts := make([]string, 0, len(rs))
	for _, r := range rs {
		parts = append(parts, fmt.Sprintf("%d:%s", r.Pos, r.Card.ID))
	}
	return strings.Join(parts, ",")
}

func countEvents(evs []Event, typ EventType) int {
	n := 0
	for _, e := range evs {
		if e.Type == typ {
			n++
		}
	}
	return n
}

func TestRevealTopMarksTopAndEmitsTopFirst(t *testing.T) {
	g := revealGame(t)
	g.decks[0][0].Printing = "foil"
	start := len(g.log)
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	evs := g.log[start:]
	if len(evs) != 3 {
		t.Fatalf("events %+v, want 3 reveal", evs)
	}
	for i, e := range evs {
		want := []Card{revA, revB, revC}[i]
		if e.Type != EvReveal || e.Player != 0 || e.Card == nil || e.Card.ID != want.ID || e.Detail != strconv.Itoa(i) {
			t.Fatalf("event %d %+v, want reveal of %s detail %d", i, e, want.ID, i)
		}
	}
	// The cards stay in the deck, in place.
	if len(g.decks[0]) != 5 || g.decks[0][0].ID != "rev_a" {
		t.Fatalf("deck %v", ids(g.decks[0]))
	}
	// Public: both seats see it on the revealing side.
	if got := revealedIDs(g.View(0).Me.Revealed); got != "0:rev_a,1:rev_b,2:rev_c" {
		t.Fatalf("owner view %q", got)
	}
	if got := revealedIDs(g.View(1).Opponent.Revealed); got != "0:rev_a,1:rev_b,2:rev_c" {
		t.Fatalf("opponent view %q", got)
	}
	if g.View(1).Me.Revealed != nil || g.View(0).Opponent.Revealed != nil {
		t.Fatal("the other side carries a reveal")
	}
	// ViewEvents does not redact a reveal for the other seat.
	for _, e := range ViewEvents(evs, 1) {
		if e.Card == nil || e.Card.ID == "" {
			t.Fatalf("reveal redacted for the other seat: %+v", e)
		}
	}
	// The agent's view loses the printing only.
	if r := StripPrinting(g.View(1)).Opponent.Revealed; len(r) != 3 || r[0].Card.Printing != "" || r[0].Card.ID != "rev_a" {
		t.Fatalf("stripped %+v", r)
	}
	if g.decks[0][0].Printing != "foil" || g.View(1).Opponent.Revealed[0].Card.Printing != "foil" {
		t.Fatal("StripPrinting changed the deck or the human's view")
	}
}

func TestRevealTopRefused(t *testing.T) {
	g := revealGame(t, revA, revB)
	for _, h := range allHooks {
		if h == hookCast {
			continue
		}
		if err := revealAPI(g, h, TriggerCast).RevealTop(1); !errors.Is(err, ErrBadReveal) {
			t.Fatalf("hook %d: err %v", h, err)
		}
	}
	for _, n := range []int{0, -1, 3, MaxReveal + 1} {
		if err := revealAPI(g, hookCast, TriggerCast).RevealTop(n); !errors.Is(err, ErrBadReveal) {
			t.Fatalf("n %d: err %v", n, err)
		}
	}
	if g.reveal != nil || countEvents(g.log, EvReveal) != 0 {
		t.Fatal("a refused reveal revealed")
	}
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(2); err != nil {
		t.Fatal(err)
	}
	before := len(g.log)
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(1); !errors.Is(err, ErrBadReveal) || len(g.log) != before {
		t.Fatalf("second reveal: err %v", err)
	}
}

func TestRevealTopAfterGameOverDoesNothing(t *testing.T) {
	g := revealGame(t)
	g.ForceGameOverForTest(1)
	before := len(g.log)
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil || g.reveal != nil || len(g.log) != before {
		t.Fatalf("err %v reveal %v events %d", err, g.reveal, len(g.log)-before)
	}
}

func TestRevealedOnlyInChoiceHooksOfTheSource(t *testing.T) {
	g := revealGame(t)
	if got := revealAPI(g, hookChoice, TriggerCast).Revealed(); got != nil {
		t.Fatalf("nothing revealed yet: %v", got)
	}
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	for _, h := range []hookKind{hookOptions, hookChoice} {
		if got := revealedIDs(revealAPI(g, h, TriggerCast).Revealed()); got != "0:rev_a,1:rev_b,2:rev_c" {
			t.Fatalf("hook %d: %q", h, got)
		}
	}
	for _, h := range allHooks {
		if h == hookOptions || h == hookChoice {
			continue
		}
		if got := revealAPI(g, h, TriggerCast).Revealed(); got != nil {
			t.Fatalf("hook %d: %v", h, got)
		}
	}
	other := effectAPI{g: g, hook: hookChoice, owner: 0, card: instant("other", "Other"), slot: -1, trigger: TriggerCast}
	if got := other.Revealed(); got != nil {
		t.Fatalf("another source card: %v", got)
	}
	opp := effectAPI{g: g, hook: hookChoice, owner: 1, card: fortune(), slot: -1, trigger: TriggerCast}
	if got := opp.Revealed(); got != nil {
		t.Fatalf("the other owner: %v", got)
	}
	// A fresh copy each call.
	r := revealAPI(g, hookChoice, TriggerCast).Revealed()
	r[0].Card.ID = "changed"
	if got := revealedIDs(revealAPI(g, hookChoice, TriggerCast).Revealed()); got != "0:rev_a,1:rev_b,2:rev_c" {
		t.Fatalf("not a copy: %q", got)
	}
}

func TestRevealedDropsEntriesNoLongerInPlace(t *testing.T) {
	g := revealGame(t)
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	g.decks[0] = g.decks[0][1:] // something moved the deck behind the reveal's back
	if got := revealAPI(g, hookChoice, TriggerCast).Revealed(); len(got) != 0 {
		t.Fatalf("stale entries %v", got)
	}
	if g.View(1).Opponent.Revealed != nil {
		t.Fatal("stale entries in the view")
	}
	if err := revealAPI(g, hookChoice, TriggerCast).TakeRevealed(1); !errors.Is(err, ErrBadReveal) {
		t.Fatalf("took a stale entry: %v", err)
	}
}

func TestTakeRevealedMovesToHand(t *testing.T) {
	g := revealGame(t)
	g.hands[0] = []Card{revE}
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	api := revealAPI(g, hookChoice, TriggerCast)
	start := len(g.log)
	if err := api.TakeRevealed(1); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[0]) != 2 || countID(g.hands[0], "rev_b") != 1 || countID(g.hands[0], "rev_e") != 1 {
		t.Fatalf("hand %v", ids(g.hands[0]))
	}
	if got := ids(g.decks[0]); !slices.Equal(got, []string{"rev_a", "rev_c", "rev_d", "rev_e"}) {
		t.Fatalf("deck %v (no shuffle before the reveal ends)", got)
	}
	evs := g.log[start:]
	if len(evs) != 1 || evs[0].Type != EvSearch || evs[0].Player != 0 || evs[0].Card == nil || evs[0].Card.ID != "rev_b" || evs[0].HandIdx == nil {
		t.Fatalf("events %+v, want one search of rev_b with a hand_idx", evs)
	}
	if got := revealedIDs(api.Revealed()); got != "0:rev_a,2:rev_c" {
		t.Fatalf("revealed after take %q", got)
	}
	before := len(g.log)
	for _, pos := range []int{0, 1, 2} {
		if err := api.TakeRevealed(pos); !errors.Is(err, ErrBadReveal) {
			t.Fatalf("second take pos %d: err %v", pos, err)
		}
	}
	if len(g.log) != before || len(g.hands[0]) != 2 {
		t.Fatal("a refused take moved a card")
	}
}

// takeIdx reveals the top 3 of a game seeded with seed whose owner holds n cards, takes pos 1 and
// returns the search event's hand_idx, the hand after and the hand before.
func takeIdx(t *testing.T, seed uint64, n int) (idx int, hand, before []Card, evs []Event) {
	t.Helper()
	g := revealGame(t)
	g.rng = rand.New(rand.NewPCG(seed, seed))
	g.hands[0] = deckOf(n, 1, 1)
	before = slices.Clone(g.hands[0])
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	start := len(g.log)
	if err := revealAPI(g, hookChoice, TriggerCast).TakeRevealed(1); err != nil {
		t.Fatal(err)
	}
	evs = slices.Clone(g.log[start:])
	if len(evs) != 1 || evs[0].Type != EvSearch || evs[0].HandIdx == nil {
		t.Fatalf("events %+v, want one search with a hand_idx", evs)
	}
	return *evs[0].HandIdx, g.hands[0], before, evs
}

// EFX-021 precedent: a card that becomes publicly known in hand lands at a random position.
func TestTakeRevealedInsertsAtHandIdxKeepingOrder(t *testing.T) {
	landedBeforeEnd := false
	for seed := uint64(1); seed <= 40; seed++ {
		idx, hand, before, _ := takeIdx(t, seed, 4)
		if hand[idx].ID != "rev_b" {
			t.Fatalf("seed %d: hand %v idx %d", seed, ids(hand), idx)
		}
		rest := slices.Delete(slices.Clone(hand), idx, idx+1)
		if !reflect.DeepEqual(rest, before) {
			t.Fatalf("seed %d: order changed %v vs %v", seed, ids(rest), ids(before))
		}
		if idx < len(before) {
			landedBeforeEnd = true
		}
	}
	if !landedBeforeEnd {
		t.Fatal("every take landed at the end")
	}
}

func TestTakeRevealedIdxDeterministicPerSeed(t *testing.T) {
	for seed := uint64(1); seed <= 10; seed++ {
		a, _, _, _ := takeIdx(t, seed, 4)
		b, _, _, _ := takeIdx(t, seed, 4)
		if a != b {
			t.Fatalf("seed %d: %d != %d", seed, a, b)
		}
	}
}

func TestTakeRevealedHandIdxOwnerOnly(t *testing.T) {
	_, _, _, evs := takeIdx(t, 5, 3)
	if ViewEvents(evs, 0)[0].HandIdx == nil {
		t.Fatal("owner lost the hand_idx")
	}
	other := ViewEvents(evs, 1)[0]
	if other.HandIdx != nil || other.Card == nil || other.Card.ID != "rev_b" {
		t.Fatalf("other seat's search %+v: want the card, no hand_idx", other)
	}
	if evs[0].HandIdx == nil {
		t.Fatal("ViewEvents changed the log's event")
	}
}

// The take's insert index is drawn before the end-of-effect shuffle: same seed, same hand and deck.
func TestRevealTakeThenShuffleDeterministic(t *testing.T) {
	run := func() ([]string, []string) {
		g := revealGame(t, revA, revB, revC, revD, revE, revA, revB, revC)
		g.rng = rand.New(rand.NewPCG(9, 9))
		g.hands[0] = deckOf(4, 1, 1)
		castFortune(t, g, newRevealFake())
		mustChoose(t, g, "top:2")
		return ids(g.hands[0]), ids(g.decks[0])
	}
	h1, d1 := run()
	h2, d2 := run()
	if !slices.Equal(h1, h2) || !slices.Equal(d1, d2) {
		t.Fatalf("same seed, different result: %v %v vs %v %v", h1, d1, h2, d2)
	}
}

func TestTakeRevealedAfterGameOverDoesNothing(t *testing.T) {
	g := revealGame(t)
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	g.ForceGameOverForTest(1)
	before := len(g.log)
	if err := revealAPI(g, hookChoice, TriggerCast).TakeRevealed(0); err != nil {
		t.Fatalf("err %v, want a silent no-op", err)
	}
	if len(g.log) != before || len(g.hands[0]) != 0 || len(g.decks[0]) != 5 {
		t.Fatalf("events %d hand %v deck %v", len(g.log)-before, ids(g.hands[0]), ids(g.decks[0]))
	}
}

func TestTakeRevealedRefused(t *testing.T) {
	g := revealGame(t)
	if err := revealAPI(g, hookChoice, TriggerCast).TakeRevealed(0); !errors.Is(err, ErrBadReveal) {
		t.Fatalf("no reveal: err %v", err)
	}
	if err := revealAPI(g, hookCast, TriggerCast).RevealTop(3); err != nil {
		t.Fatal(err)
	}
	for _, h := range allHooks {
		for _, trig := range []string{TriggerCast, TriggerPerTurn} {
			if h == hookChoice && trig == TriggerCast {
				continue
			}
			if err := revealAPI(g, h, trig).TakeRevealed(0); !errors.Is(err, ErrBadReveal) {
				t.Fatalf("hook %d trigger %s: err %v", h, trig, err)
			}
		}
	}
	for _, pos := range []int{-1, 3, 4} {
		if err := revealAPI(g, hookChoice, TriggerCast).TakeRevealed(pos); !errors.Is(err, ErrBadReveal) {
			t.Fatalf("pos %d: err %v", pos, err)
		}
	}
	other := effectAPI{g: g, hook: hookChoice, owner: 0, card: instant("other", "Other"), slot: -1, trigger: TriggerCast}
	if err := other.TakeRevealed(0); !errors.Is(err, ErrBadReveal) {
		t.Fatalf("another source: err %v", err)
	}
	if len(g.decks[0]) != 5 || len(g.hands[0]) != 0 {
		t.Fatal("a refused take moved a card")
	}
}

func TestDeckCountEveryHook(t *testing.T) {
	g := revealGame(t, revA, revB, revC)
	g.decks[1] = []Card{revD}
	for _, h := range allHooks {
		if n := revealAPI(g, h, TriggerCast).DeckCount(); n != 3 {
			t.Fatalf("hook %d: %d, want 3", h, n)
		}
		if n := (effectAPI{g: g, hook: h, owner: 1, slot: -1}).DeckCount(); n != 1 {
			t.Fatalf("hook %d owner 1: %d, want 1", h, n)
		}
	}
}

// revealFake casts fortune: RevealTop(n), then optionally a public offer "pick"; its options are
// top:<pos> per revealed card plus skip; top:<pos> takes. A "confirm" step follows when followUp.
type revealFake struct {
	*castFake
	n        int
	offer    bool
	empty    bool // ChoiceOptions answers nothing
	followUp bool // the pick offers a confirm step
	damage   int  // on_choice deals this much to the opponent first
	// optionsErr is the step whose ChoiceOptions fails like a script error (the runner then answers
	// nil); choiceErr makes OnChoice stop like a script error: "before" the take, "after" it.
	optionsErr string
	choiceErr  string
	err        error
	seen       []string // Revealed() as seen by each ChoiceOptions call
}

func newRevealFake() *revealFake {
	return &revealFake{castFake: newCastFake("fortune"), n: 3, offer: true}
}

func (f *revealFake) OnCast(api EffectAPI, _ PlayerID, _ Card) {
	if err := api.RevealTop(f.n); err != nil {
		f.err = err
		return
	}
	if f.offer {
		api.Offer("pick", false)
	}
}

func (f *revealFake) ChoiceOptions(api EffectAPI, _ PlayerID, _ Card, _ string) []ChoiceOption {
	rs := api.Revealed()
	f.seen = append(f.seen, revealedIDs(rs))
	if f.empty || (f.optionsErr != "" && api.Step() == f.optionsErr) {
		return nil
	}
	if api.Step() == "confirm" {
		return []ChoiceOption{{ID: "ok", Label: "OK", LabelEN: "OK"}}
	}
	var opts []ChoiceOption
	for _, r := range rs {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("top:%d", r.Pos), Label: r.Card.Name, LabelEN: r.Card.Name})
	}
	return append(opts, ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"})
}

func (f *revealFake) OnChoice(api EffectAPI, _ PlayerID, _ Card, _ string, id string) {
	if f.damage > 0 {
		api.Damage(f.damage)
	}
	if f.choiceErr == "before" {
		return
	}
	if pos, ok := strings.CutPrefix(id, "top:"); ok {
		n, _ := strconv.Atoi(pos)
		if err := api.TakeRevealed(n); err != nil {
			f.err = err
		}
	}
	if f.choiceErr == "after" {
		return
	}
	if f.followUp && api.Step() == "pick" {
		api.Offer("confirm", false)
	}
}

func castFortune(t *testing.T, g *Game, f *revealFake) []Event {
	t.Helper()
	g.effects = f
	g.hands[0] = append(g.hands[0], fortune())
	evs, err := g.Apply(0, fmt.Sprintf("cast:%d", len(g.hands[0])-1))
	if err != nil {
		t.Fatal(err)
	}
	if f.err != nil {
		t.Fatal(f.err)
	}
	return evs
}

func mustChoose(t *testing.T, g *Game, id string) []Event {
	t.Helper()
	evs, err := g.Apply(0, "choose:"+id)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func assertRevealEnded(t *testing.T, g *Game, evs []Event) {
	t.Helper()
	if n := countEvents(evs, EvShuffle); n != 1 {
		t.Fatalf("%d shuffle events, want 1: %+v", n, evs)
	}
	last := evs[len(evs)-1]
	if last.Type != EvShuffle || last.Player != 0 || last.Card != nil {
		t.Fatalf("last event %+v, want shuffle of player 0", last)
	}
	if g.reveal != nil || g.View(0).Me.Revealed != nil || g.View(1).Opponent.Revealed != nil {
		t.Fatal("reveal not cleared")
	}
}

func TestRevealCastOpensPickWithTheThree(t *testing.T) {
	g := revealGame(t)
	f := newRevealFake()
	evs := castFortune(t, g, f)
	if countEvents(evs, EvReveal) != 3 || countEvents(evs, EvShuffle) != 0 {
		t.Fatalf("cast events %+v", evs)
	}
	if g.decision == nil || !hasActionID(g, 0, "choose:top:0") || !hasActionID(g, 0, "choose:top:2") || !hasActionID(g, 0, "choose:skip") {
		t.Fatalf("decision %+v legal %v", g.decision, g.LegalActions(0))
	}
	if got := revealedIDs(g.View(1).Opponent.Revealed); got != "0:rev_a,1:rev_b,2:rev_c" {
		t.Fatalf("opponent sees %q while the pick is open", got)
	}
}

func TestRevealAnswerTakeShufflesOnceAndClears(t *testing.T) {
	g := revealGame(t)
	f := newRevealFake()
	castFortune(t, g, f)
	evs := mustChoose(t, g, "top:1")
	if countEvents(evs, EvSearch) != 1 {
		t.Fatalf("events %+v", evs)
	}
	assertRevealEnded(t, g, evs)
	if got := ids(g.hands[0]); !slices.Equal(got, []string{"rev_b"}) {
		t.Fatalf("hand %v", got)
	}
	if len(g.decks[0]) != 4 || countID(g.decks[0], "rev_b") != 0 {
		t.Fatalf("deck %v", ids(g.decks[0]))
	}
}

func TestRevealSkipShufflesOnceAndClears(t *testing.T) {
	g := revealGame(t)
	castFortune(t, g, newRevealFake())
	evs := mustChoose(t, g, "skip")
	assertRevealEnded(t, g, evs)
	if len(g.decks[0]) != 5 || len(g.hands[0]) != 0 {
		t.Fatalf("deck %v hand %v", ids(g.decks[0]), ids(g.hands[0]))
	}
}

func TestRevealDroppedOfferEndsAfterCast(t *testing.T) {
	g := revealGame(t)
	f := newRevealFake()
	f.empty = true
	evs := castFortune(t, g, f)
	if g.decision != nil || len(f.seen) != 1 {
		t.Fatalf("decision %+v seen %v", g.decision, f.seen)
	}
	assertRevealEnded(t, g, evs)
}

func TestRevealWithoutOfferEndsAfterCast(t *testing.T) {
	g := revealGame(t)
	f := newRevealFake()
	f.offer = false
	evs := castFortune(t, g, f)
	if countEvents(evs, EvReveal) != 3 {
		t.Fatalf("events %+v", evs)
	}
	assertRevealEnded(t, g, evs)
}

func TestRevealFollowUpStepKeepsRevealUntilItCloses(t *testing.T) {
	g := revealGame(t)
	f := newRevealFake()
	f.followUp = true
	castFortune(t, g, f)
	evs := mustChoose(t, g, "top:0")
	if countEvents(evs, EvShuffle) != 0 || g.decision == nil || g.decision.Step != "confirm" {
		t.Fatalf("after pick: events %+v decision %+v", evs, g.decision)
	}
	if got := revealedIDs(g.View(1).Opponent.Revealed); got != "1:rev_b,2:rev_c" {
		t.Fatalf("revealed during the follow-up %q", got)
	}
	if f.seen[len(f.seen)-1] != "1:rev_b,2:rev_c" {
		t.Fatalf("follow-up step saw %q", f.seen[len(f.seen)-1])
	}
	evs = mustChoose(t, g, "ok")
	assertRevealEnded(t, g, evs)
}

func TestRevealGameOverClearsWithoutShuffle(t *testing.T) {
	g := revealGame(t)
	g.hp[1] = 2
	f := newRevealFake()
	f.damage = 9
	castFortune(t, g, f)
	evs := mustChoose(t, g, "skip")
	if !g.over || countEvents(evs, EvShuffle) != 0 {
		t.Fatalf("over %v events %+v", g.over, evs)
	}
	if g.reveal != nil || g.View(0).Me.Revealed != nil {
		t.Fatal("reveal kept after game over")
	}
	if got := ids(g.decks[0]); !slices.Equal(got, []string{"rev_a", "rev_b", "rev_c", "rev_d", "rev_e"}) {
		t.Fatalf("deck shuffled after game over: %v", got)
	}
}

func TestRevealDeckOfExactlyThree(t *testing.T) {
	g := revealGame(t, revA, revB, revC)
	castFortune(t, g, newRevealFake())
	evs := mustChoose(t, g, "top:2")
	assertRevealEnded(t, g, evs)
	if len(g.decks[0]) != 2 || countID(g.decks[0], "rev_c") != 0 || g.over {
		t.Fatalf("deck %v over %v", ids(g.decks[0]), g.over)
	}
}

func TestRevealTwoCopiesBothOffered(t *testing.T) {
	g := revealGame(t, revA, revA, revC, revD)
	castFortune(t, g, newRevealFake())
	if !hasActionID(g, 0, "choose:top:0") || !hasActionID(g, 0, "choose:top:1") {
		t.Fatalf("legal %v", g.LegalActions(0))
	}
	mustChoose(t, g, "top:1")
	if countID(g.hands[0], "rev_a") != 1 || countID(g.decks[0], "rev_a") != 1 || len(g.decks[0]) != 3 {
		t.Fatalf("hand %v deck %v", ids(g.hands[0]), ids(g.decks[0]))
	}
}

func TestRevealShuffleDeterministic(t *testing.T) {
	run := func() []string {
		g := revealGame(t, revA, revB, revC, revD, revE, revA, revB, revC)
		castFortune(t, g, newRevealFake())
		mustChoose(t, g, "skip")
		return ids(g.decks[0])
	}
	if a, b := run(), run(); !slices.Equal(a, b) {
		t.Fatalf("same seed, different decks: %v vs %v", a, b)
	}
}

// A script error inside the reveal's decision still ends the reveal, with exactly one shuffle.
func TestRevealChoiceOptionsErrorEndsWithOneShuffle(t *testing.T) {
	t.Run("first step", func(t *testing.T) {
		g := revealGame(t)
		f := newRevealFake()
		f.optionsErr = "pick"
		evs := castFortune(t, g, f)
		if g.decision != nil {
			t.Fatalf("decision %+v opened", g.decision)
		}
		assertRevealEnded(t, g, evs)
	})
	t.Run("follow-up step", func(t *testing.T) {
		g := revealGame(t)
		f := newRevealFake()
		f.followUp = true
		f.optionsErr = "confirm"
		start := len(g.log)
		castFortune(t, g, f)
		evs := mustChoose(t, g, "top:0")
		if g.decision != nil || countEvents(evs, EvSearch) != 1 {
			t.Fatalf("decision %+v events %+v", g.decision, evs)
		}
		assertRevealEnded(t, g, evs)
		if n := countEvents(g.log[start:], EvShuffle); n != 1 {
			t.Fatalf("%d shuffles since the cast, want 1", n)
		}
	})
}

func TestRevealOnChoiceErrorEndsWithOneShuffle(t *testing.T) {
	for _, when := range []string{"before", "after"} {
		t.Run(when, func(t *testing.T) {
			g := revealGame(t)
			f := newRevealFake()
			f.followUp = true // an error stops the script before its follow-up offer
			f.choiceErr = when
			castFortune(t, g, f)
			evs := mustChoose(t, g, "top:0")
			if g.decision != nil {
				t.Fatalf("decision %+v left open", g.decision)
			}
			wantTaken := 0
			if when == "after" {
				wantTaken = 1
			}
			if countEvents(evs, EvSearch) != wantTaken || len(g.hands[0]) != wantTaken {
				t.Fatalf("events %+v hand %v", evs, ids(g.hands[0]))
			}
			assertRevealEnded(t, g, evs)
			if len(g.decks[0])+len(g.hands[0]) != 5 {
				t.Fatalf("deck %v hand %v", ids(g.decks[0]), ids(g.hands[0]))
			}
		})
	}
}

// A second reveal in the same turn, after the first ended, reveals the new top 3 and ends on its own.
func TestRevealTwiceInOneTurn(t *testing.T) {
	g := revealGame(t, revA, revB, revC, revD, revE, revA, revB, revC)
	start := len(g.log)
	castFortune(t, g, newRevealFake())
	mustChoose(t, g, "top:0")
	if g.reveal != nil {
		t.Fatal("first reveal still active")
	}
	top := slices.Clone(g.decks[0][:3])
	evs := castFortune(t, g, newRevealFake())
	var revealed []string
	for _, e := range evs {
		if e.Type == EvReveal {
			revealed = append(revealed, e.Card.ID)
		}
	}
	if !slices.Equal(revealed, ids(top)) {
		t.Fatalf("second reveal showed %v, want the new top %v", revealed, ids(top))
	}
	mustChoose(t, g, "skip")
	if n := countEvents(g.log[start:], EvShuffle); n != 2 {
		t.Fatalf("%d shuffle events, want 2", n)
	}
	if g.reveal != nil {
		t.Fatal("reveal not cleared after the second")
	}
}
