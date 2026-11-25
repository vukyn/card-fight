package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
)

const eggText = "Triệu hồi ĐB Dragon Whelp từ tay hoặc deck."

// TestDragonEggTextMatchesBehaviour is the anti-drift guard for the card data: Bị phá,
// with the shipped text.
func TestDragonEggTextMatchesBehaviour(t *testing.T) {
	pool, r := loadReal(t)
	egg := pool["dragon_egg"]
	if !slices.Equal(egg.Effects, []engine.Effect{{Trigger: "destroyed", Text: eggText}}) || !r.Handles("dragon_egg") {
		t.Fatalf("dragon_egg effects %+v handled %v", egg.Effects, r.Handles("dragon_egg"))
	}
}

func TestDragonEggOptions(t *testing.T) {
	pool, r := loadReal(t)
	egg := pool["dragon_egg"]
	l := &logs{}
	r.logf = l.logf
	both := &recAPI{free: []int{0, 1, 2}, has: map[string]bool{"hand:dragon_whelp": true, "deck:dragon_whelp": true}}
	opts := r.ChoiceOptions(both, 0, egg, "destroyed")
	if len(opts) != 13 || opts[0] != (engine.ChoiceOption{ID: "hand:attack:0", Label: "Từ tay, Tấn công, ô 1"}) ||
		opts[7] != (engine.ChoiceOption{ID: "deck:defense:0", Label: "Từ deck, Phòng thủ, ô 1"}) ||
		opts[12] != (engine.ChoiceOption{ID: "skip", Label: "Bỏ qua"}) {
		t.Fatalf("options %+v", opts)
	}
	deckOnly := &recAPI{free: []int{2}, has: map[string]bool{"deck:dragon_whelp": true}}
	want := []engine.ChoiceOption{
		{ID: "deck:attack:2", Label: "Từ deck, Tấn công, ô 3"},
		{ID: "deck:defense:2", Label: "Từ deck, Phòng thủ, ô 3"},
		{ID: "skip", Label: "Bỏ qua"},
	}
	if got := r.ChoiceOptions(deckOnly, 0, egg, "destroyed"); !reflect.DeepEqual(got, want) {
		t.Fatalf("deck only: %+v", got)
	}
	if got := r.ChoiceOptions(&recAPI{free: []int{0, 1, 2}}, 0, egg, "destroyed"); len(got) != 0 {
		t.Fatalf("no whelp: %+v", got)
	}
	if got := r.ChoiceOptions(&recAPI{has: both.has}, 0, egg, "destroyed"); len(got) != 0 {
		t.Fatalf("no free slot: %+v", got)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// TestDragonEggOptionsFitTheLimit is a tripwire: with a Whelp in hand and deck and every slot
// of a MaxField field free, the Egg's options (2 zones x slots x 2 stances + skip) must still
// pass engine.ValidateOptions. A larger MaxField would push them past 16 and silently drop the
// decision; the script then needs fewer options (say, the source and slot as two decisions).
func TestDragonEggOptionsFitTheLimit(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	free := make([]int, engine.DefaultRuleset().MaxField)
	for i := range free {
		free[i] = i
	}
	api := &recAPI{free: free, has: map[string]bool{"hand:dragon_whelp": true, "deck:dragon_whelp": true}}
	opts := r.ChoiceOptions(api, 0, pool["dragon_egg"], "destroyed")
	if want := 2*len(free)*2 + 1; len(opts) != want || l.text() != "" {
		t.Fatalf("%d options (want %d) with MaxField %d, log %q", len(opts), want, len(free), l.text())
	}
}

// eggDeck is 28 Dragon Eggs and 2 Dragon Whelps.
func eggDeck(pool map[string]engine.Card) []engine.Card {
	d := deckOf(pool["dragon_egg"])
	d[10], d[20] = pool["dragon_whelp"], pool["dragon_whelp"]
	return d
}

// eggKilled: seat 0 summons an Egg in attack and ends its turn; seat 1 summons an Ogre and
// destroys the Egg with it.
func eggKilled(t *testing.T, r *Runner, pool map[string]engine.Card) *engine.Game {
	t.Helper()
	g := newGame(t, r, eggDeck(pool), deckOf(ogre))
	i := slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "dragon_egg" })
	if i < 0 {
		t.Fatal("no egg in the opening hand")
	}
	mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:attack", i))
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	return g
}

func TestDragonEggHatchesFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := eggKilled(t, r, pool)
	v := g.View(0)
	if v.Me.Field[0] != nil {
		t.Fatalf("egg still on the field: %+v", v.Me.Field[0])
	}
	legal := actionIDs(g.LegalActions(0))
	inHand := slices.ContainsFunc(v.Me.Hand, func(c engine.Card) bool { return c.ID == "dragon_whelp" })
	if !slices.Contains(legal, "choose:deck:attack:0") || slices.Contains(legal, "choose:hand:attack:0") != inHand {
		t.Fatalf("legal %v, whelp in hand %v", legal, inHand)
	}
	hand := ids(v.Me.Hand)
	mustApply(t, g, 0, "choose:deck:attack:1")
	after := g.View(0)
	u := after.Me.Field[1]
	if u == nil || u.Card.ID != "dragon_whelp" || u.Stance != engine.StanceAttack {
		t.Fatalf("slot 1 = %+v", u)
	}
	if after.Me.DeckCount != v.Me.DeckCount-1 || !reflect.DeepEqual(ids(after.Me.Hand), hand) {
		t.Fatalf("deck %d -> %d, hand %v -> %v", v.Me.DeckCount, after.Me.DeckCount, hand, ids(after.Me.Hand))
	}
	if after.Decision != nil || l.text() != "" {
		t.Fatalf("decision %+v, log %q", after.Decision, l.text())
	}
}

func TestDragonEggSkip(t *testing.T) {
	pool, r := loadReal(t)
	g := eggKilled(t, r, pool)
	mustApply(t, g, 0, "choose:skip")
	for i, u := range g.View(0).Me.Field {
		if u != nil {
			t.Fatalf("slot %d = %+v after skip", i, u)
		}
	}
	if g.View(0).Decision != nil || len(g.LegalActions(1)) == 0 {
		t.Fatal("play did not resume after skip")
	}
}

// TestDragonEggDiscardDoesNotHatch: the trigger is Bị phá, so an Egg discarded from the
// hand in the End phase runs nothing.
func TestDragonEggDiscardDoesNotHatch(t *testing.T) {
	pool, r := loadReal(t)
	g := newGame(t, r, deckOf(pool["dragon_egg"]), deckOf(ogre))
	// endTurn ends p's turn, discarding the first card while the hand is over the limit.
	endTurn := func(p engine.PlayerID) []engine.Event {
		evts := mustApply(t, g, p, "end_turn")
		for slices.Contains(actionIDs(g.LegalActions(p)), "discard:0") {
			evts = append(evts, mustApply(t, g, p, "discard:0")...)
		}
		return evts
	}
	for len(g.View(0).Me.Hand) <= engine.DefaultRuleset().MaxHand {
		endTurn(0)
		endTurn(1)
	}
	evts := endTurn(0)
	discarded := false
	for _, e := range evts {
		if e.Type == engine.EvEffect || e.Type == engine.EvDecision {
			t.Fatalf("event %+v after an egg discard", e)
		}
		discarded = discarded || e.Type == engine.EvDiscard
	}
	if !discarded {
		t.Fatalf("no discard: %+v", evts)
	}
}

// TestDragonEggReplayDeterministic: a deck take reshuffles with the match RNG, so the same
// seed and actions give the same log.
func TestDragonEggReplayDeterministic(t *testing.T) {
	pool, r := loadReal(t)
	play := func() []engine.Event {
		g := eggKilled(t, r, pool)
		mustApply(t, g, 0, "choose:deck:defense:1")
		mustApply(t, g, 1, "end_turn")
		return g.Log()
	}
	if a, b := play(), play(); !reflect.DeepEqual(a, b) {
		t.Fatalf("logs differ:\n%+v\n%+v", a, b)
	}
}

func ids(cs []engine.Card) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}
