package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const (
	eliteDestroyedText = "Special Summon 1 Squire from your hand, graveyard or deck."
	eliteOnFieldText   = "+1 ATK to all your other monsters."
)

// brute is seat 1's card in the Elite games: a 9/9 that beats the 6 ATK Elite.
var brute = engine.Card{ID: "brute", Name: "Brute", ATK: 9, DEF: 9}

var (
	eliteSkip    = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
	eliteFromHnd = engine.ChoiceOption{ID: "hand", Label: "Từ tay", LabelEN: "From hand"}
	eliteFromGrv = engine.ChoiceOption{ID: "grave", Label: "Từ mộ", LabelEN: "From graveyard"}
	eliteFromDck = engine.ChoiceOption{ID: "deck", Label: "Từ deck", LabelEN: "From deck"}
)

// duelGame searches seeds for a game, seat 0 first, opening with startHand cards from d0 and
// d1, in which every move of moves applies and ok then holds.
func duelGame(t *testing.T, r *Runner, d0, d1 []engine.Card, startHand int, moves func(p *play), ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand = startHand
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	rules.MaxHand = 10
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, d1}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		moves(p)
		if p.err == nil && ok(g) {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

// eliteSquireDeck is seat 0's deck: one Elite, squires Squires, Ogres to fill 10 cards.
func eliteSquireDeck(pool map[string]engine.Card, squires int) []engine.Card {
	d := []engine.Card{pool["elite_swordsman"]}
	for range squires {
		d = append(d, pool["squire"])
	}
	for len(d) < 10 {
		d = append(d, ogre)
	}
	return d
}

func cardsOf(c engine.Card, n int) []engine.Card {
	d := make([]engine.Card, n)
	for i := range d {
		d[i] = c
	}
	return d
}

// eliteDies: seat 0 summons filler in slot 0 (turn 1); seat 1 summons a Brute (turn 2); on
// turn 3 seat 0 summons the Elite in slot 0, sacrificing the filler, and attacks the Brute
// with it: the Elite is destroyed and its Bị phá opens the source step.
func eliteDies(filler string) func(p *play) {
	return func(p *play) {
		p.summon(0, filler, 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "end_turn")
		i := slices.IndexFunc(p.g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "elite_swordsman" })
		if i < 0 && p.err == nil {
			p.err = fmt.Errorf("no elite in hand")
		}
		p.do(0, fmt.Sprintf("summon:%d:0:attack:0", i))
		p.do(0, "to_battle")
		p.do(0, "attack:0:0")
	}
}

// squireIn reports where seat 0's Squires are: hand, graveyard and deck counts.
func squireIn(g *engine.Game) (hand, grave int) {
	v := g.View(0)
	for _, c := range v.Me.Hand {
		if c.ID == "squire" {
			hand++
		}
	}
	for _, c := range v.Me.Discard {
		if c.ID == "squire" {
			grave++
		}
	}
	return hand, grave
}

// eliteDecisionWith is ok for a game whose open decision is the Elite's source step with
// exactly these options.
func eliteDecisionWith(want ...engine.ChoiceOption) func(g *engine.Game) bool {
	return func(g *engine.Game) bool {
		d := g.View(0).Decision
		return d != nil && d.Card.ID == "elite_swordsman" && reflect.DeepEqual(d.Options, want)
	}
}

func TestEliteTexts(t *testing.T) {
	pool, r := loadReal(t)
	e := pool["elite_swordsman"]
	want := []engine.Effect{
		{Trigger: "destroyed", Text: eliteDestroyedText},
		{Trigger: "on_field", Text: eliteOnFieldText},
	}
	if !slices.Equal(e.Effects, want) || !r.Handles("elite_swordsman") {
		t.Fatalf("elite effects %+v handled %v", e.Effects, r.Handles("elite_swordsman"))
	}
	if e.Cost != (engine.Cost{Sacrifice: 1}) {
		t.Fatalf("elite cost %+v, want Hiến tế 1", e.Cost)
	}
}

// eliteFlow answers the slot and stance steps (slot 1, defense) and checks the Squire landed
// there from zone, the summon event carrying from.
func eliteFlow(t *testing.T, g *engine.Game, zone, from string) []engine.Event {
	t.Helper()
	mustApply(t, g, 0, "choose:"+zone)
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Ô 1", LabelEN: "Slot 1"}, {ID: "slot:1", Label: "Ô 2", LabelEN: "Slot 2"}, {ID: "slot:2", Label: "Ô 3", LabelEN: "Slot 3"}}
	if d := g.View(0).Decision; d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("slot decision %+v", d)
	}
	mustApply(t, g, 0, "choose:slot:1")
	want = []engine.ChoiceOption{{ID: "attack", Label: "Tấn công", LabelEN: "Attack"}, {ID: "defense", Label: "Phòng thủ", LabelEN: "Defense"}}
	if d := g.View(0).Decision; d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("stance decision %+v", d)
	}
	evts := mustApply(t, g, 0, "choose:defense")
	u := g.View(0).Me.Field[1]
	if u == nil || u.Card.ID != "squire" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 1 = %+v", u)
	}
	si := slices.IndexFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvSummon })
	if si < 0 || evts[si].From != from {
		t.Fatalf("events %+v, want a summon from %q", evts, from)
	}
	if g.View(0).Decision != nil {
		t.Fatalf("decision %+v after the summon", g.View(0).Decision)
	}
	return evts[si:]
}

// TestEliteRevivesFromGrave: the only Squire was the Elite's sacrifice, so it lies in the
// graveyard: the private source step offers the graveyard and a skip, and the Squire comes
// back from there.
func TestEliteRevivesFromGrave(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := duelGame(t, r, eliteSquireDeck(pool, 1), cardsOf(brute, 10), 5, eliteDies("squire"), eliteDecisionWith(eliteFromGrv, eliteSkip))
	if d := g.View(0).Decision; !d.Private || d.Decider != 0 {
		t.Fatalf("source decision %+v", d)
	}
	if len(options(g, 1)) != 0 || len(g.View(1).Decision.Options) != 0 {
		t.Fatalf("opponent sees %+v", g.View(1).Decision)
	}
	deck := g.View(0).Me.DeckCount
	evts := eliteFlow(t, g, "grave", "grave")
	if _, grave := squireIn(g); grave != 0 || g.View(0).Me.DeckCount != deck {
		t.Fatalf("graveyard still holds %d squires, deck %d -> %d", grave, deck, g.View(0).Me.DeckCount)
	}
	if slices.ContainsFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvShuffle }) {
		t.Fatalf("a graveyard take shuffled: %+v", evts)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestEliteRevivesFromHand(t *testing.T) {
	pool, r := loadReal(t)
	g := duelGame(t, r, eliteSquireDeck(pool, 1), cardsOf(brute, 10), 5, eliteDies("ogre"), func(g *engine.Game) bool {
		hand, _ := squireIn(g)
		return hand == 1 && eliteDecisionWith(eliteFromHnd, eliteSkip)(g)
	})
	eliteFlow(t, g, "hand", "")
	if hand, _ := squireIn(g); hand != 0 {
		t.Fatalf("hand still holds %d squires", hand)
	}
}

func TestEliteRevivesFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	g := duelGame(t, r, eliteSquireDeck(pool, 1), cardsOf(brute, 10), 5, eliteDies("ogre"), eliteDecisionWith(eliteFromDck, eliteSkip))
	evts := eliteFlow(t, g, "deck", "deck")
	if len(evts) < 2 || evts[1].Type != engine.EvShuffle {
		t.Fatalf("events %+v, want the summon then a shuffle", evts)
	}
}

// TestEliteSourceOrder: with a Squire in each zone the source step lists hand, graveyard,
// deck, then the skip.
func TestEliteSourceOrder(t *testing.T) {
	pool, r := loadReal(t)
	duelGame(t, r, eliteSquireDeck(pool, 3), cardsOf(brute, 10), 5, eliteDies("squire"), eliteDecisionWith(eliteFromHnd, eliteFromGrv, eliteFromDck, eliteSkip))
}

func TestEliteSkip(t *testing.T) {
	pool, r := loadReal(t)
	g := duelGame(t, r, eliteSquireDeck(pool, 1), cardsOf(brute, 10), 5, eliteDies("squire"), eliteDecisionWith(eliteFromGrv, eliteSkip))
	mustApply(t, g, 0, "choose:skip")
	for i, u := range g.View(0).Me.Field {
		if u != nil {
			t.Fatalf("slot %d = %+v after skip", i, u)
		}
	}
	if _, grave := squireIn(g); grave != 1 || g.View(0).Decision != nil || len(g.LegalActions(0)) == 0 {
		t.Fatalf("after skip: %d squires in the graveyard, decision %+v", grave, g.View(0).Decision)
	}
}

// TestEliteNoFreeSlotNoOffer: with no free slot the Elite offers nothing, and a queued source
// step whose field filled meanwhile drops (no options).
func TestEliteNoFreeSlotNoOffer(t *testing.T) {
	pool, r := loadReal(t)
	elite := pool["elite_swordsman"]
	api := &recAPI{}
	r.OnDestroyed(api, 0, elite)
	if api.offers != 0 {
		t.Fatalf("%d offers with a full field", api.offers)
	}
	api = &recAPI{free: []int{2}}
	r.OnDestroyed(api, 0, elite)
	if api.offers != 1 || api.offered[0].step != "source" || !api.offered[0].private {
		t.Fatalf("offers %+v with a free slot", api.offered)
	}
	api = &recAPI{step: "source", private: true, has: map[string]bool{"hand:squire": true}}
	if opts := r.ChoiceOptions(api, 0, elite, "destroyed"); len(opts) != 0 {
		t.Fatalf("options %+v with a full field", opts)
	}
}

// TestEliteAuraOthers: the Elite gives +1 ATK to its owner's other monsters, in the views and
// in battle; itself and the opponent's monsters get nothing.
func TestEliteAuraOthers(t *testing.T) {
	pool, r := loadReal(t)
	moves := func(p *play) {
		p.summon(0, "ogre", 0)
		p.do(0, "end_turn")
		p.summon(1, "victim", 0)
		p.do(1, "end_turn")
		p.summon(0, "ogre", 1)
		p.do(0, "end_turn")
		p.summon(1, "victim", 1)
		p.do(1, "end_turn")
		i := slices.IndexFunc(p.g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == "elite_swordsman" })
		if i < 0 && p.err == nil {
			p.err = fmt.Errorf("no elite in hand")
		}
		p.do(0, fmt.Sprintf("summon:%d:1:attack:1", i))
	}
	g := duelGame(t, r, eliteSquireDeck(pool, 0), cardsOf(victim, 10), 5, moves, always)
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "ogre" || u.ATKAura != 1 {
		t.Fatalf("ogre %+v, want aura 1", u)
	}
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "elite_swordsman" || u.ATKAura != 0 {
		t.Fatalf("elite %+v, want aura 0", u)
	}
	for i, u := range v.Opponent.Field {
		if u != nil && u.ATKAura != 0 {
			t.Fatalf("opponent slot %d aura %d", i, u.ATKAura)
		}
	}
	if u := g.View(1).Opponent.Field[0]; u.ATKAura != 1 {
		t.Fatalf("opponent's view of the ogre %+v", u)
	}
	hp := g.View(0).Opponent.HP
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	// Ogre 5 + 1 against a 1/1 in attack: 5 damage.
	if got := g.View(0).Opponent.HP; got != hp-5 {
		t.Fatalf("hp %d -> %d, want 5 damage", hp, got)
	}
}
