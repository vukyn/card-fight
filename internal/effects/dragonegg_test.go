package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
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

// TestDragonEggStepOptions walks the three steps against a fake API: the private source step
// (a zone only when it holds a Whelp, skip always), the public slot and stance steps, and
// the summon at the end.
func TestDragonEggStepOptions(t *testing.T) {
	pool, r := loadReal(t)
	egg := pool["dragon_egg"]
	l := &logs{}
	r.logf = l.logf

	api := &recAPI{free: []int{0, 2}}
	r.OnDestroyed(api, 0, egg)
	if want := []offerRec{{"source", true}}; !reflect.DeepEqual(api.offered, want) {
		t.Fatalf("offered %+v, want %+v", api.offered, want)
	}
	full := &recAPI{}
	if r.OnDestroyed(full, 0, egg); full.offers != 0 {
		t.Fatalf("offered %+v with no free slot", full.offered)
	}

	skip := engine.ChoiceOption{ID: "skip", Label: "Bỏ qua"}
	for _, c := range []struct {
		has  map[string]bool
		want []engine.ChoiceOption
	}{
		{map[string]bool{"hand:dragon_whelp": true, "deck:dragon_whelp": true},
			[]engine.ChoiceOption{{ID: "hand", Label: "Từ tay"}, {ID: "deck", Label: "Từ deck"}, skip}},
		{map[string]bool{"deck:dragon_whelp": true}, []engine.ChoiceOption{{ID: "deck", Label: "Từ deck"}, skip}},
		{nil, []engine.ChoiceOption{skip}},
	} {
		api := &recAPI{step: "source", private: true, free: []int{0, 2}, has: c.has}
		if got := r.ChoiceOptions(api, 0, egg, "destroyed"); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("source options %+v, want %+v (has %v)", got, c.want, c.has)
		}
	}

	api = &recAPI{step: "source", private: true}
	r.OnChoice(api, 0, egg, "destroyed", "deck")
	if want := []offerRec{{"slot:deck", false}}; !reflect.DeepEqual(api.offered, want) {
		t.Fatalf("offered %+v, want %+v", api.offered, want)
	}
	api = &recAPI{step: "source", private: true}
	if r.OnChoice(api, 0, egg, "destroyed", "skip"); api.offers != 0 || len(api.summons) != 0 {
		t.Fatalf("skip offered %+v summoned %v", api.offered, api.summons)
	}

	api = &recAPI{step: "slot:deck", free: []int{0, 2}}
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1"}, {ID: "slot:2", Label: "Ô 3"}}
	if got := r.ChoiceOptions(api, 0, egg, "destroyed"); !reflect.DeepEqual(got, want) {
		t.Fatalf("slot options %+v", got)
	}
	r.OnChoice(api, 0, egg, "destroyed", "slot:2")
	if want := []offerRec{{"stance:deck:2", false}}; !reflect.DeepEqual(api.offered, want) {
		t.Fatalf("offered %+v, want %+v", api.offered, want)
	}

	api = &recAPI{step: "stance:deck:2"}
	want = []engine.ChoiceOption{{ID: "attack", Label: "Tấn công"}, {ID: "defense", Label: "Phòng thủ"}}
	if got := r.ChoiceOptions(api, 0, egg, "destroyed"); !reflect.DeepEqual(got, want) {
		t.Fatalf("stance options %+v", got)
	}
	r.OnChoice(api, 0, egg, "destroyed", "defense")
	if want := []string{"deck:dragon_whelp:2:defense"}; !reflect.DeepEqual(api.summons, want) || api.offers != 0 {
		t.Fatalf("summons %v offers %d", api.summons, api.offers)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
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
	return eggKilledFrom(t, r, newGame(t, r, eggDeck(pool), deckOf(ogre)))
}

// eggKilledFrom plays eggKilled's moves on g, a fresh game with seat 0 first.
func eggKilledFrom(t *testing.T, r *Runner, g *engine.Game) *engine.Game {
	t.Helper()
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

// whelpInHandGame is a fresh game, seat 0 first, whose opening hand holds an Egg and one of
// the two Whelps (so the other is in the deck).
func whelpInHandGame(t *testing.T, r *Runner, pool map[string]engine.Card) *engine.Game {
	t.Helper()
	for seed := int64(1); seed < 2000; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{eggDeck(pool), deckOf(ogre)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		hand := ids(g.View(0).Me.Hand)
		if g.Current() == 0 && slices.Contains(hand, "dragon_egg") && slices.Contains(hand, "dragon_whelp") {
			return g
		}
	}
	t.Fatal("no seed with seat 0 first holding an egg and a whelp")
	return nil
}

// TestDragonEggSteps: an Egg destroyed with a Whelp in the hand and the deck opens the private
// source step, then the public slot and stance steps; the Whelp lands from the deck.
func TestDragonEggSteps(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := eggKilledFrom(t, r, whelpInHandGame(t, r, pool))
	v := g.View(0)
	if v.Me.Field[0] != nil {
		t.Fatalf("egg still on the field: %+v", v.Me.Field[0])
	}
	skip := engine.ChoiceOption{ID: "skip", Label: "Bỏ qua"}
	want := []engine.ChoiceOption{{ID: "hand", Label: "Từ tay"}, {ID: "deck", Label: "Từ deck"}, skip}
	if d := v.Decision; d == nil || !d.Private || d.Decider != 0 || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("source decision %+v", d)
	}
	if len(options(g, 1)) != 0 {
		t.Fatalf("opponent sees %+v", options(g, 1))
	}
	hand := ids(v.Me.Hand)

	mustApply(t, g, 0, "choose:deck")
	want = []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1"}, {ID: "slot:1", Label: "Ô 2"}, {ID: "slot:2", Label: "Ô 3"}}
	if d := g.View(0).Decision; d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("slot decision %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:1")
	want = []engine.ChoiceOption{{ID: "attack", Label: "Tấn công"}, {ID: "defense", Label: "Phòng thủ"}}
	if d := g.View(0).Decision; d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("stance decision %+v", d)
	}
	evts := mustApply(t, g, 0, "choose:attack")

	after := g.View(0)
	u := after.Me.Field[1]
	if u == nil || u.Card.ID != "dragon_whelp" || u.Stance != engine.StanceAttack {
		t.Fatalf("slot 1 = %+v", u)
	}
	if after.Me.DeckCount != v.Me.DeckCount-1 || !reflect.DeepEqual(ids(after.Me.Hand), hand) {
		t.Fatalf("deck %d -> %d, hand %v -> %v", v.Me.DeckCount, after.Me.DeckCount, hand, ids(after.Me.Hand))
	}
	si := slices.IndexFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvSummon })
	if si < 0 || evts[si].From != "deck" || si+1 >= len(evts) || evts[si+1].Type != engine.EvShuffle {
		t.Fatalf("events %+v, want a summon from the deck then a shuffle", evts)
	}
	if after.Decision != nil || l.text() != "" {
		t.Fatalf("decision %+v, log %q", after.Decision, l.text())
	}
}

// TestDragonEggNoWhelpStillAsks: with no Whelp anywhere and a slot free the source step still
// opens (only Bỏ qua), so whether a decision opens says nothing about the hand or the deck.
func TestDragonEggNoWhelpStillAsks(t *testing.T) {
	pool, r := loadReal(t)
	g := eggKilledFrom(t, r, newGame(t, r, deckOf(pool["dragon_egg"]), deckOf(ogre)))
	want := []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua"}}
	if d := g.View(0).Decision; d == nil || !d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:skip")
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision %+v after skip", d)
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
		mustApply(t, g, 0, "choose:deck")
		mustApply(t, g, 0, "choose:slot:1")
		mustApply(t, g, 0, "choose:defense")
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
