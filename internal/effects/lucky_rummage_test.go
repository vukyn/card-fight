package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const luckyRummageText = "Discard 1 card from your hand, then draw 2 cards."

// fillers returns n distinct vanilla cards f1..fn.
func fillers(n int) []engine.Card {
	out := make([]engine.Card, n)
	for i := range out {
		out[i] = engine.Card{ID: fmt.Sprintf("f%d", i+1), Name: fmt.Sprintf("Filler %d", i+1), ATK: 1, DEF: 1}
	}
	return out
}

// rummageGame searches seeds for a game, seat 0 first and in Main 1, where ok holds. Seat 0's deck
// is d0 (all drawn from the top after the shuffle); seat 1 holds Ogres.
func rummageGame(t *testing.T, r *Runner, d0 []engine.Card, startHand, maxHand int, ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand = startHand
	rules.MaxHand = maxHand
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, cardsOf(ogre, len(d0))}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		if ok(g) {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

func handIdx(g *engine.Game, id string) int {
	return slices.IndexFunc(g.View(0).Me.Hand, func(c engine.Card) bool { return c.ID == id })
}

func countID(cs []engine.Card, id string) int {
	n := 0
	for _, c := range cs {
		if c.ID == id {
			n++
		}
	}
	return n
}

func TestLuckyRummageTextMatchesData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	c, found := pool["lucky_rummage"]
	if !found {
		t.Fatal("lucky_rummage is not in the pool")
	}
	want := []engine.Effect{{Trigger: "cast", Text: luckyRummageText, Draws: true}}
	if !slices.Equal(c.Effects, want) || !r.Handles("lucky_rummage") || !c.IsSpell() || c.Spell != engine.SpellInstant {
		t.Fatalf("lucky_rummage %+v handled %v", c, r.Handles("lucky_rummage"))
	}
	if c.Name != "Lucky Rummage" || meta["lucky_rummage"].No != 53 || meta["lucky_rummage"].Rarity != "common" {
		t.Fatalf("name %q meta %+v", c.Name, meta["lucky_rummage"])
	}
}

func TestLuckyRummageNeedsAnotherCard(t *testing.T) {
	pool, r := loadReal(t)
	d := append([]engine.Card{pool["lucky_rummage"]}, fillers(9)...)
	alone := rummageGame(t, r, d, 1, 10, func(g *engine.Game) bool {
		// Turn 1 draws a card for seat 0 too: keep seeds where the hand is only the spell.
		h := g.View(0).Me.Hand
		return len(h) == 1 && h[0].ID == "lucky_rummage"
	})
	if legalHasPrefix(alone, "cast:") {
		t.Fatalf("cast listed with only the spell in hand: %v", actionIDs(alone.LegalActions(0)))
	}
	two := rummageGame(t, r, d, 2, 10, func(g *engine.Game) bool {
		return len(g.View(0).Me.Hand) == 2 && handIdx(g, "lucky_rummage") >= 0
	})
	if !legalHas(two, fmt.Sprintf("cast:%d", handIdx(two, "lucky_rummage"))) {
		t.Fatalf("cast missing with another card: %v", actionIDs(two.LegalActions(0)))
	}
}

func legalHasPrefix(g *engine.Game, prefix string) bool {
	return slices.ContainsFunc(actionIDs(g.LegalActions(0)), func(id string) bool { return len(id) >= len(prefix) && id[:len(prefix)] == prefix })
}

func TestLuckyRummageDiscardThenDraw(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d := append([]engine.Card{pool["lucky_rummage"]}, fillers(14)...)
	g := rummageGame(t, r, d, 4, 10, func(g *engine.Game) bool { return handIdx(g, "lucky_rummage") >= 0 })
	before := g.View(0).Me.Hand
	deckBefore := g.View(0).Me.DeckCount
	evs := mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIdx(g, "lucky_rummage")))
	v := g.View(0)
	if v.Decision == nil || !v.Decision.Private || v.Decision.Decider != 0 {
		t.Fatalf("decision %+v, want the caster's private decision", v.Decision)
	}
	var wantIDs []string
	for _, c := range before {
		if c.ID != "lucky_rummage" {
			wantIDs = append(wantIDs, c.ID)
		}
	}
	for _, o := range v.Decision.Options {
		if o.ID == "skip" {
			t.Fatalf("a skip option: %+v", v.Decision.Options)
		}
		i := slices.IndexFunc(before, func(c engine.Card) bool { return c.ID == o.ID })
		if i < 0 || o.Label != before[i].Name {
			t.Fatalf("option %+v not a hand card", o)
		}
	}
	got := make([]string, len(v.Decision.Options))
	for i, o := range v.Decision.Options {
		got[i] = o.ID
	}
	if !slices.Equal(got, wantIDs) {
		t.Fatalf("options %v, want %v", got, wantIDs)
	}
	_ = evs
	pick := wantIDs[0]
	evs = mustApply(t, g, 0, "choose:"+pick)
	discarded := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvDiscard && e.Card != nil && e.Card.ID == pick })
	draws := 0
	for _, e := range evs {
		if e.Type == engine.EvDraw {
			draws++
		}
	}
	after := g.View(0)
	if discarded < 0 || draws != 2 {
		t.Fatalf("discard index %d, draws %d, events %+v", discarded, draws, evs)
	}
	if len(after.Me.Hand) != len(before)-2+2 || after.Me.DeckCount != deckBefore-2 {
		t.Fatalf("hand %d -> %d, deck %d -> %d", len(before), len(after.Me.Hand), deckBefore, after.Me.DeckCount)
	}
	if !slices.ContainsFunc(after.Me.Discard, func(c engine.Card) bool { return c.ID == pick }) || after.Decision != nil {
		t.Fatalf("graveyard %+v decision %+v", after.Me.Discard, after.Decision)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestLuckyRummageDiscardsSecondCopy(t *testing.T) {
	pool, r := loadReal(t)
	d := append(slices.Repeat([]engine.Card{pool["lucky_rummage"]}, 2), fillers(12)...)
	g := rummageGame(t, r, d, 3, 10, func(g *engine.Game) bool { return countID(g.View(0).Me.Hand, "lucky_rummage") == 2 })
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIdx(g, "lucky_rummage")))
	v := g.View(0)
	if v.Decision == nil || !slices.ContainsFunc(v.Decision.Options, func(o engine.ChoiceOption) bool { return o.ID == "lucky_rummage" }) {
		t.Fatalf("the second copy is not offered: %+v", v.Decision)
	}
	mustApply(t, g, 0, "choose:lucky_rummage")
	a := g.View(0)
	if countID(a.Me.Discard, "lucky_rummage") != 2 || countID(a.Me.Hand, "lucky_rummage") != 0 {
		t.Fatalf("grave %+v hand %+v, want both copies in the graveyard", a.Me.Discard, a.Me.Hand)
	}
}

func TestLuckyRummageShortDeck(t *testing.T) {
	pool, r := loadReal(t)
	for _, left := range []int{1, 0} {
		t.Run(fmt.Sprintf("deck %d", left), func(t *testing.T) {
			d := append([]engine.Card{pool["lucky_rummage"]}, fillers(4+left)...)
			g := rummageGame(t, r, d, 5, 10, func(g *engine.Game) bool {
				return handIdx(g, "lucky_rummage") >= 0 && g.View(0).Me.DeckCount == left
			})
			hand := len(g.View(0).Me.Hand)
			mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIdx(g, "lucky_rummage")))
			pick := g.View(0).Decision.Options[0].ID
			mustApply(t, g, 0, "choose:"+pick)
			v := g.View(0)
			// -1 spell, -1 discarded, + draws (left, at most 2); the second draw finds no card and
			// loses the game (RUL-032).
			if want := hand - 2 + left; len(v.Me.Hand) != want || v.Me.DeckCount != 0 || !v.Over {
				t.Fatalf("hand %d want %d, deck %d, over %v", len(v.Me.Hand), want, v.Me.DeckCount, v.Over)
			}
		})
	}
}

func TestLuckyRummageOverHandLimit(t *testing.T) {
	pool, r := loadReal(t)
	d := append([]engine.Card{pool["lucky_rummage"]}, fillers(14)...)
	// Hand 8 with the spell: the cast, a discard and 2 draws leave 8, over the limit of 6.
	g := rummageGame(t, r, d, 8, 6, func(g *engine.Game) bool { return handIdx(g, "lucky_rummage") >= 0 && g.Phase() == engine.PhaseMain1 })
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIdx(g, "lucky_rummage")))
	mustApply(t, g, 0, "choose:"+g.View(0).Decision.Options[0].ID)
	if n := len(g.View(0).Me.Hand); n <= 6 {
		t.Fatalf("hand %d, want over the limit of 6", n)
	}
	mustApply(t, g, 0, "end_turn")
	if !legalHasPrefix(g, "discard:") || g.Current() != 0 {
		t.Fatalf("legal %v, want the End-phase discard", actionIDs(g.LegalActions(0)))
	}
}
