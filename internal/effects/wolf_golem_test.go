package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const (
	wolfPupText    = "Special Summon another Wolf Pup from your deck."
	stoneGolemText = `Special Summon 2 "Rubble" tokens (0/2) in defense stance (if slots are free).`
)

// TestWolfGolemTextMatchesData is the anti-drift guard for the card data: one Bị phá effect
// with the shipped text on each card, and the Rubble token.
func TestWolfGolemTextMatchesData(t *testing.T) {
	pool, r := loadReal(t)
	for id, text := range map[string]string{"wolf_pup": wolfPupText, "stone_golem": stoneGolemText} {
		if got := pool[id].Effects; !slices.Equal(got, []engine.Effect{{Trigger: "destroyed", Text: text}}) || !r.Handles(id) {
			t.Fatalf("%s effects %+v handled %v", id, got, r.Handles(id))
		}
	}
	_, _, tokens, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	tok, ok := tokens["rubble_token"]
	if !ok || tok.Name != "Rubble" || tok.ATK != 0 || tok.DEF != 2 {
		t.Fatalf("rubble_token = %+v (found %v)", tok, ok)
	}
	want := []cards.Printing{
		{Style: "normal", Image: "rubble_token.webp"},
		{Style: "fullart", Image: "rubble_token.webp"},
		{Style: "colorless", Image: "rubble_token.webp"},
		{Style: "manga", Image: "rubble_token_manga.webp"},
	}
	if !reflect.DeepEqual(tok.Printings, want) {
		t.Fatalf("rubble_token printings %+v, want %+v", tok.Printings, want)
	}
}

// settle ends p's turn, discarding while the hand is over the limit.
func settle(t *testing.T, g *engine.Game, p engine.PlayerID) {
	t.Helper()
	mustApply(t, g, p, "end_turn")
	for slices.Contains(actionIDs(g.LegalActions(p)), "discard:0") {
		mustApply(t, g, p, "discard:0")
	}
}

// killLast plays seat 0 summoning hand card 0 into slots 1.. then 0, one per turn, while
// seat 1 summons an Ogre and passes; then the Ogre destroys the slot 0 unit (attack stance).
// fill is how many other slots seat 0 fills first (0-2, the field has 3 slots). Every card in seat 0's deck must be
// summonable without a cost.
func killLast(t *testing.T, g *engine.Game, fill int) {
	t.Helper()
	slots := append([]int{}, []int{1, 2}[:fill]...)
	slots = append(slots, 0)
	for turn, slot := range slots {
		mustApply(t, g, 0, fmt.Sprintf("summon:0:%d:attack", slot))
		settle(t, g, 0)
		if turn == 0 {
			mustApply(t, g, 1, "summon:0:0:attack")
		}
		if turn < len(slots)-1 {
			settle(t, g, 1)
		}
	}
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
}

// pupGame starts a game with d0 for seat 0 and Ogres for seat 1.
func pupGame(t *testing.T, r *Runner, d0 []engine.Card) *engine.Game {
	t.Helper()
	return newGame(t, r, d0, deckOf(ogre))
}

func TestWolfPupSummonsFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := pupGame(t, r, deckOf(pool["wolf_pup"]))
	mustApply(t, g, 0, "summon:0:0:attack")
	settle(t, g, 0)
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")

	v := g.View(0)
	want := []engine.ChoiceOption{{ID: "summon", Label: "Triệu hồi Wolf Pup từ deck", LabelEN: "Summon Wolf Pup from deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d := v.Decision; d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "wolf_pup" || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	deckNow := v.Me.DeckCount
	mustApply(t, g, 0, "choose:summon")
	// WEB-023: the engine asks for the slot (every slot is free), then the stance.
	if d := g.View(0).Decision; d == nil || d.Window != "place" || len(d.Options) != 3 {
		t.Fatalf("slot step %+v", d)
	}
	evts := answerPlace(t, g, 0, 2, engine.StanceDefense)
	after := g.View(0)
	u := after.Me.Field[2]
	if u == nil || u.Card.ID != "wolf_pup" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 2 = %+v", u)
	}
	if after.Me.DeckCount != deckNow-1 {
		t.Fatalf("deck %d -> %d", deckNow, after.Me.DeckCount)
	}
	si := slices.IndexFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvSummon })
	if si < 0 || evts[si].From != "deck" || si+1 >= len(evts) || evts[si+1].Type != engine.EvShuffle {
		t.Fatalf("events %+v, want a summon from the deck then a shuffle", evts)
	}
	if after.Decision != nil || l.text() != "" {
		t.Fatalf("decision %+v, log %q", after.Decision, l.text())
	}
}

// onePupGame is a game whose seat 0 holds the deck's only Wolf Pup in the opening hand, so
// the deck holds none.
func onePupGame(t *testing.T, r *Runner, pool map[string]engine.Card) *engine.Game {
	t.Helper()
	d := deckOf(ogre)
	d[7] = pool["wolf_pup"]
	for seed := int64(1); seed < 2000; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{d, deckOf(ogre)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && handIndex(g, "wolf_pup") >= 0 {
			return g
		}
	}
	t.Fatal("no seed with seat 0 first holding the pup")
	return nil
}

func TestWolfPupNoPupInDeckOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	g := onePupGame(t, r, pool)
	mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:attack", handIndex(g, "wolf_pup")))
	settle(t, g, 0)
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	want := []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d := g.View(0).Decision; d == nil || !d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Decision != nil {
		t.Fatal("decision still open after skip")
	}
}

func TestWolfPupOwnSlotCountsFree(t *testing.T) {
	pool, r := loadReal(t)
	g := pupGame(t, r, deckOf(pool["wolf_pup"]))
	killLast(t, g, 2)
	want := []engine.ChoiceOption{{ID: "summon", Label: "Triệu hồi Wolf Pup từ deck", LabelEN: "Summon Wolf Pup from deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d := g.View(0).Decision; d == nil || !d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	// The dead pup's own slot is the only free one: the engine skips the slot step.
	mustApply(t, g, 0, "choose:summon")
	if d := g.View(0).Decision; d == nil || d.Window != "place" || !hasOption(d, "attack") {
		t.Fatalf("stance step %+v", d)
	}
}

func TestWolfPupSkip(t *testing.T) {
	pool, r := loadReal(t)
	g := pupGame(t, r, deckOf(pool["wolf_pup"]))
	killLast(t, g, 0)
	deck := g.View(0).Me.DeckCount
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	for i, u := range v.Me.Field {
		if u != nil {
			t.Fatalf("slot %d = %+v after skip", i, u)
		}
	}
	if v.Me.DeckCount != deck || v.Decision != nil {
		t.Fatalf("deck %d -> %d, decision %+v", deck, v.Me.DeckCount, v.Decision)
	}
}

// pairGame is a game whose seat 0 holds a card a and a Dragon Whelp (Hiến tế 1) in the
// opening hand, the rest of the deck being those two.
func pairGame(t *testing.T, r *Runner, pool map[string]engine.Card, a string) *engine.Game {
	t.Helper()
	d := deckOf(pool[a])
	for i := 15; i < len(d); i++ {
		d[i] = pool["dragon_whelp"]
	}
	for seed := int64(1); seed < 2000; seed++ {
		g, err := engine.New(engine.DefaultRuleset(), [2][]engine.Card{d, deckOf(ogre)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && handIndex(g, a) >= 0 && handIndex(g, "dragon_whelp") >= 0 {
			return g
		}
	}
	t.Fatalf("no seed with seat 0 first holding %s and a whelp", a)
	return nil
}

// sacrificeIt summons card a, then a Whelp that sacrifices it; it returns the events of the
// second summon.
func sacrificeIt(t *testing.T, g *engine.Game, a string) []engine.Event {
	t.Helper()
	mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:attack", handIndex(g, a)))
	settle(t, g, 0)
	settle(t, g, 1)
	return mustApply(t, g, 0, fmt.Sprintf("summon:%d:1:attack:0", handIndex(g, "dragon_whelp")))
}

func TestWolfPupSacrificedNoEffect(t *testing.T) {
	pool, r := loadReal(t)
	g := pairGame(t, r, pool, "wolf_pup")
	for _, e := range sacrificeIt(t, g, "wolf_pup") {
		if e.Type == engine.EvEffect || e.Type == engine.EvDecision {
			t.Fatalf("event %+v after a sacrifice", e)
		}
	}
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[0] != nil || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "wolf_pup" {
		t.Fatalf("decision %+v field0 %v discard %+v", v.Decision, v.Me.Field[0], v.Me.Discard)
	}
}

func TestWolfPupDecisionHiddenFromOpponent(t *testing.T) {
	pool, r := loadReal(t)
	g := pupGame(t, r, deckOf(pool["wolf_pup"]))
	killLast(t, g, 0)
	d := g.View(1).Decision
	if d == nil || !d.Private || d.Decider != 0 || len(d.Options) != 0 {
		t.Fatalf("opponent decision %+v, want private with no options", d)
	}
}

func TestStoneGolemTwoRubbleTokens(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := pupGame(t, r, deckOf(pool["stone_golem"]))
	killLast(t, g, 0)
	// WEB-023 (owner decision 2026-11-30): each token asks for its slot; the stance is fixed.
	if d := g.View(0).Decision; d == nil || d.Window != "place" || d.Card.ID != "rubble_token" || len(d.Options) != 3 || hasOption(d, "attack") {
		t.Fatalf("first token %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if d := g.View(0).Decision; d == nil || d.Window != "place" || len(d.Options) != 2 {
		t.Fatalf("second token %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:1")
	v := g.View(0)
	if v.Decision != nil || l.text() != "" {
		t.Fatalf("decision %+v log %q", v.Decision, l.text())
	}
	for slot, u := range v.Me.Field {
		isToken := u != nil
		if slot > 1 {
			if isToken {
				t.Fatalf("slot %d = %+v, want empty", slot, u)
			}
			continue
		}
		if !isToken || u.Card.ID != "rubble_token" || !u.Card.Token || u.Stance != engine.StanceDefense || u.Card.ATK != 0 || u.Card.DEF != 2 {
			t.Fatalf("slot %d = %+v, want a Rubble in defense", slot, u)
		}
	}
}

func TestStoneGolemOneSlotOneToken(t *testing.T) {
	pool, r := loadReal(t)
	g := pupGame(t, r, deckOf(pool["stone_golem"]))
	killLast(t, g, 2)
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "rubble_token" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 0 = %+v, want one Rubble", u)
	}
	for slot := 1; slot < 3; slot++ {
		if u := v.Me.Field[slot]; u == nil || u.Card.ID != "stone_golem" {
			t.Fatalf("slot %d = %+v, want the golem", slot, u)
		}
	}
	if v.Decision != nil {
		t.Fatalf("decision %+v", v.Decision)
	}
}

func TestStoneGolemSacrificedNoTokens(t *testing.T) {
	pool, r := loadReal(t)
	g := pairGame(t, r, pool, "stone_golem")
	sacrificeIt(t, g, "stone_golem")
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[0] != nil || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "stone_golem" {
		t.Fatalf("decision %+v field0 %v discard %+v", v.Decision, v.Me.Field[0], v.Me.Discard)
	}
	for slot, u := range v.Me.Field {
		if u != nil && u.Card.Token {
			t.Fatalf("slot %d holds a token %+v", slot, u)
		}
	}
}

// TestStoneGolemTokensAskForTheSlot: a unit in slot 1 splits the free slots; the first token asks
// between 0 and 2, and the second takes the one left without asking (WEB-023).
func TestStoneGolemTokensAskForTheSlot(t *testing.T) {
	pool, r := loadReal(t)
	g := pupGame(t, r, deckOf(pool["stone_golem"]))
	killLast(t, g, 1)
	if d := g.View(0).Decision; d == nil || d.Window != "place" || len(d.Options) != 2 || !hasOption(d, "slot:2") {
		t.Fatalf("first token %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:2")
	v := g.View(0)
	for _, slot := range []int{0, 2} {
		if u := v.Me.Field[slot]; u == nil || u.Card.ID != "rubble_token" || u.Stance != engine.StanceDefense {
			t.Fatalf("slot %d = %+v, want a Rubble in defense", slot, u)
		}
	}
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "stone_golem" || v.Decision != nil {
		t.Fatalf("slot 1 = %+v decision %+v, want the untouched golem and no decision", u, v.Decision)
	}
}

// TestWolfPupDecisionShapeSameWithoutPupInDeck: the opponent sees the same private decision
// whether or not the deck holds a pup.
func TestWolfPupDecisionShapeSameWithoutPupInDeck(t *testing.T) {
	pool, r := loadReal(t)
	g := onePupGame(t, r, pool)
	mustApply(t, g, 0, fmt.Sprintf("summon:%d:0:attack", handIndex(g, "wolf_pup")))
	settle(t, g, 0)
	mustApply(t, g, 1, "summon:0:0:attack")
	mustApply(t, g, 1, "to_battle")
	mustApply(t, g, 1, "attack:0:0")
	d := g.View(1).Decision
	if d == nil || !d.Private || d.Decider != 0 || len(d.Options) != 0 {
		t.Fatalf("opponent decision %+v, want private with no options", d)
	}
}

// discardGame runs seat 0 with an all-`id` deck through empty turns until its hand is over the
// limit, then ends the turn so the End phase discards. It returns the discard events.
func discardGame(t *testing.T, id string) (*engine.Game, []engine.Event) {
	t.Helper()
	pool, r := loadReal(t)
	g := newGame(t, r, deckOf(pool[id]), deckOf(ogre))
	for len(g.View(0).Me.Hand) <= engine.DefaultRuleset().MaxHand {
		settle(t, g, 0)
		settle(t, g, 1)
	}
	evts := mustApply(t, g, 0, "end_turn")
	for slices.Contains(actionIDs(g.LegalActions(0)), "discard:0") {
		evts = append(evts, mustApply(t, g, 0, "discard:0")...)
	}
	return g, evts
}

// TestWolfPupDiscardDoesNothing and TestStoneGolemDiscardDoesNothing: the trigger is Bị phá,
// so a card discarded from the hand in the End phase opens no decision and summons nothing.
func TestWolfPupDiscardDoesNothing(t *testing.T) {
	g, evts := discardGame(t, "wolf_pup")
	assertDiscardInert(t, g, evts, "wolf_pup")
}

func TestStoneGolemDiscardDoesNothing(t *testing.T) {
	g, evts := discardGame(t, "stone_golem")
	assertDiscardInert(t, g, evts, "stone_golem")
}

func assertDiscardInert(t *testing.T, g *engine.Game, evts []engine.Event, id string) {
	t.Helper()
	discarded := false
	for _, e := range evts {
		switch e.Type {
		case engine.EvEffect, engine.EvDecision, engine.EvSummon:
			t.Fatalf("event %+v after a %s discard", e, id)
		case engine.EvDiscard:
			discarded = true
		}
	}
	if !discarded {
		t.Fatalf("no discard: %+v", evts)
	}
	v := g.View(0)
	if v.Decision != nil {
		t.Fatalf("decision %+v after a %s discard", v.Decision, id)
	}
	for slot, u := range v.Me.Field {
		if u != nil {
			t.Fatalf("slot %d = %+v after a %s discard", slot, u, id)
		}
	}
	if len(v.Me.Discard) == 0 || v.Me.Discard[len(v.Me.Discard)-1].ID != id {
		t.Fatalf("discard pile %+v", v.Me.Discard)
	}
}

// lethalGame: both seats start at 3 HP, so the Ogre's 5-2 battle damage to seat 0 ends the
// game. Seat 0 summons its card (an all-`id` deck), seat 1 summons an Ogre and attacks it.
func lethalGame(t *testing.T, id string) (*engine.Game, []engine.Event, int) {
	t.Helper()
	pool, r := loadReal(t)
	rules := engine.DefaultRuleset()
	rules.StartHP = 3
	for seed := int64(1); seed < 200; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{deckOf(pool[id]), deckOf(ogre)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		mustApply(t, g, 0, "summon:0:0:attack")
		settle(t, g, 0)
		mustApply(t, g, 1, "summon:0:0:attack")
		mustApply(t, g, 1, "to_battle")
		deck := g.View(0).Me.DeckCount
		return g, mustApply(t, g, 1, "attack:0:0"), deck
	}
	t.Fatal("no seed with seat 0 first")
	return nil, nil, 0
}

func assertLethalInert(t *testing.T, g *engine.Game, evts []engine.Event, deck int, id string) {
	t.Helper()
	if w, over := g.Winner(); !over || w != 1 {
		t.Fatalf("winner %d over %v, want seat 1", w, over)
	}
	destroyed := false
	for _, e := range evts {
		switch e.Type {
		case engine.EvEffect, engine.EvDecision, engine.EvSummon, engine.EvShuffle:
			t.Fatalf("event %+v after a lethal hit on %s", e, id)
		case engine.EvDestroy:
			destroyed = true
		}
	}
	if !destroyed {
		t.Fatalf("no destroy event: %+v", evts)
	}
	v := g.View(0)
	if v.Decision != nil || v.Me.DeckCount != deck {
		t.Fatalf("decision %+v, deck %d -> %d", v.Decision, deck, v.Me.DeckCount)
	}
	for slot, u := range v.Me.Field {
		if u != nil {
			t.Fatalf("slot %d = %+v after a lethal hit", slot, u)
		}
	}
}

// TestWolfPupLethalBattleOpensNoDecision and TestStoneGolemLethalBattleNoTokens: battle HP
// damage runs before Bị phá, and when it ends the game Bị phá does not run.
func TestWolfPupLethalBattleOpensNoDecision(t *testing.T) {
	g, evts, deck := lethalGame(t, "wolf_pup")
	assertLethalInert(t, g, evts, deck, "wolf_pup")
}

func TestStoneGolemLethalBattleNoTokens(t *testing.T) {
	g, evts, deck := lethalGame(t, "stone_golem")
	assertLethalInert(t, g, evts, deck, "stone_golem")
}
