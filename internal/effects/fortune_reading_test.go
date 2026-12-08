package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const fortuneReadingText = "Reveal the top 3 cards of your deck to both players. You may add 1 of them to your hand; shuffle the rest into your deck."

// TestFortuneReadingData pins Fortune Reading / Bói Vận Mệnh (EFX-055 card 11).
func TestFortuneReadingData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["fortune_reading"], meta["fortune_reading"]
	if c.Name != "Fortune Reading" || m.NameVI != "Bói Vận Mệnh" || m.No != 66 || m.Rarity != "common" || c.Faction != "" || c.Spell != engine.SpellInstant {
		t.Errorf("identity: %q %q no %d %q %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.Spell)
	}
	want := []engine.Effect{{Trigger: cards.TriggerCast, Text: fortuneReadingText, Draws: true}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "fortune_reading.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
	if len(m.Printings) != 3 {
		t.Fatalf("printings %+v", m.Printings)
	}
	for _, p := range m.Printings {
		if p.Image != "fortune_reading.webp" {
			t.Errorf("printing %+v, want image fortune_reading.webp", p)
		}
	}
	limits, err := cards.LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := limits["fortune_reading"]; ok {
		t.Errorf("limit %d, want none", n)
	}
}

// TestFortuneReadingGate: castable from a deck of 3, not of 2.
func TestFortuneReadingGate(t *testing.T) {
	pool, r := loadReal(t)
	spell := pool["fortune_reading"]
	for count, want := range map[int]bool{0: false, 2: false, 3: true, 20: true} {
		if got := r.CanCast(&recAPI{deckCount: count}, 0, spell); got != want {
			t.Errorf("deck %d: can_cast %v, want %v", count, got, want)
		}
	}
}

// TestFortuneReadingCastRevealsAndOffersPublic: on_cast reveals 3 and opens one public step "pick".
func TestFortuneReadingCastRevealsAndOffersPublic(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnCast(api, 0, pool["fortune_reading"])
	if !slices.Equal(api.revealN, []int{3}) {
		t.Errorf("reveal_top calls %v", api.revealN)
	}
	if len(api.offered) != 1 || api.offered[0].private || api.offered[0].step != "pick" {
		t.Errorf("offers %+v, want one public pick", api.offered)
	}
}

// Options: one top:<pos> per revealed card in pos order (duplicates twice), then Bỏ qua.
func TestFortuneReadingOptions(t *testing.T) {
	pool, r := loadReal(t)
	spell := pool["fortune_reading"]
	api := &recAPI{revealed: []engine.RevealedCard{
		{Pos: 0, Card: engine.Card{ID: "a", Name: "Alpha"}},
		{Pos: 1, Card: engine.Card{ID: "b", Name: "Beta"}},
		{Pos: 2, Card: engine.Card{ID: "a", Name: "Alpha"}},
	}}
	got := r.ChoiceOptions(api, 0, spell, cards.TriggerCast)
	want := []engine.ChoiceOption{
		{ID: "top:0", Label: "Alpha", LabelEN: "Alpha", Card: "a"}, {ID: "top:1", Label: "Beta", LabelEN: "Beta", Card: "b"}, {ID: "top:2", Label: "Alpha", LabelEN: "Alpha", Card: "a"},
		{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("options %+v, want %+v", got, want)
	}
	// Nothing revealed any more: the offer drops.
	if got := r.ChoiceOptions(&recAPI{}, 0, spell, cards.TriggerCast); len(got) != 0 {
		t.Errorf("stale options %+v, want none", got)
	}
}

func TestFortuneReadingOnChoice(t *testing.T) {
	pool, r := loadReal(t)
	spell := pool["fortune_reading"]
	api := &recAPI{}
	r.OnChoice(api, 0, spell, cards.TriggerCast, "top:2")
	r.OnChoice(api, 0, spell, cards.TriggerCast, "skip")
	if !slices.Equal(api.taken, []int{2}) {
		t.Errorf("take_revealed calls %v, want [2]", api.taken)
	}
}

// fortuneDuel is a real game where seat 0 holds Fortune Reading in hand and its deck is exactly
// deckLeft cards after the opening hand (and seat 0's turn-1 draw, if any). The deck is a run of
// distinct named monsters so a revealed card is recognisable; dup puts two copies on top.
func fortuneDuel(t *testing.T, deckLeft int) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = 9+deckLeft, 9+deckLeft
	fillers := make([]engine.Card, 0, rules.DeckMax)
	fillers = append(fillers, shipped(t, "fortune_reading")...)
	for len(fillers) < rules.DeckMax {
		fillers = append(fillers, pad)
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(fillers), slices.Clone(fillers)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && handOf(g, 0, "fortune_reading") >= 0 && g.View(0).Me.DeckCount == deckLeft {
			return g
		}
	}
	t.Fatal("no seed deals the hand")
	return nil
}

// Take path: hand +1 (the picked card), deck -1, shuffled, reveal gone in both views.
func TestFortuneReadingTake(t *testing.T) {
	g := fortuneDuel(t, 5)
	handBefore, deckBefore := len(g.View(0).Me.Hand), g.View(0).Me.DeckCount
	if !castable(g, 0, "fortune_reading") {
		t.Fatal("not castable with a deck of 5")
	}
	playHand(t, g, 0, "fortune_reading", "cast:%d")
	v, opp := g.View(0), g.View(1)
	if v.Decision == nil || v.Decision.Private || v.Decision.Step != "pick" {
		t.Fatalf("decision %+v, want a public pick", v.Decision)
	}
	if len(v.Me.Revealed) != 3 || len(opp.Opponent.Revealed) != 3 {
		t.Fatalf("revealed me %+v opp %+v", v.Me.Revealed, opp.Opponent.Revealed)
	}
	if len(v.Decision.Options) != 4 || v.Decision.Options[3].ID != "skip" {
		t.Fatalf("options %+v", v.Decision.Options)
	}
	picked := v.Me.Revealed[1].Card
	if v.Decision.Options[1].ID != "top:1" || v.Decision.Options[1].Label != picked.Name {
		t.Fatalf("option 1 %+v, revealed %+v", v.Decision.Options[1], picked)
	}
	evs := mustApply(t, g, 0, "choose:top:1")
	after := g.View(0)
	// The spell left the hand (-1), the picked card joined it (+1) at a random position (EFX-021).
	if len(after.Me.Hand) != handBefore || !slices.ContainsFunc(after.Me.Hand, func(c engine.Card) bool { return c.ID == picked.ID }) {
		t.Errorf("hand %d (was %d), want %q in it", len(after.Me.Hand), handBefore, picked.ID)
	}
	if after.Me.DeckCount != deckBefore-1 {
		t.Errorf("deck %d, was %d", after.Me.DeckCount, deckBefore)
	}
	if !hasEvent(evs, engine.EvShuffle) {
		t.Error("no shuffle event")
	}
	if after.Me.Revealed != nil || g.View(1).Opponent.Revealed != nil || after.Decision != nil {
		t.Errorf("reveal or decision left: %+v %+v %+v", after.Me.Revealed, g.View(1).Opponent.Revealed, after.Decision)
	}
}

// Skip path: the hand only loses the spell, the deck keeps its size, shuffled.
func TestFortuneReadingSkip(t *testing.T) {
	g := fortuneDuel(t, 5)
	handBefore, deckBefore := len(g.View(0).Me.Hand), g.View(0).Me.DeckCount
	playHand(t, g, 0, "fortune_reading", "cast:%d")
	evs := mustApply(t, g, 0, "choose:skip")
	after := g.View(0)
	if len(after.Me.Hand) != handBefore-1 || after.Me.DeckCount != deckBefore {
		t.Errorf("hand %d (was %d), deck %d (was %d)", len(after.Me.Hand), handBefore, after.Me.DeckCount, deckBefore)
	}
	if !hasEvent(evs, engine.EvShuffle) || after.Me.Revealed != nil {
		t.Errorf("shuffle %v, revealed %+v", hasEvent(evs, engine.EvShuffle), after.Me.Revealed)
	}
}

// A deck of exactly 3: all three are revealed, taking one leaves 2.
func TestFortuneReadingDeckOfThree(t *testing.T) {
	g := fortuneDuel(t, 3)
	if !castable(g, 0, "fortune_reading") {
		t.Fatal("not castable with a deck of 3")
	}
	playHand(t, g, 0, "fortune_reading", "cast:%d")
	if n := len(g.View(0).Me.Revealed); n != 3 {
		t.Fatalf("revealed %d", n)
	}
	mustApply(t, g, 0, "choose:top:2")
	if n := g.View(0).Me.DeckCount; n != 2 {
		t.Errorf("deck %d, want 2", n)
	}
}

// Not castable from a deck of 2.
func TestFortuneReadingNotCastableAtTwo(t *testing.T) {
	g := fortuneDuel(t, 2)
	if castable(g, 0, "fortune_reading") {
		t.Fatal("castable with a deck of 2")
	}
}

// Duplicates keep their own option: a deck whose top three are two copies of one card and another
// card offers the copy twice, and taking top:0 moves one copy only.
func TestFortuneReadingDuplicatesOfferedTwice(t *testing.T) {
	_, r := loadReal(t)
	twin := engine.Card{ID: "twin", Name: "Twin", ATK: 1, DEF: 1}
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	deck := append(shipped(t, "fortune_reading"), twin, twin)
	for i := 1; len(deck) < 15; i++ {
		deck = append(deck, engine.Card{ID: fmt.Sprintf("solo%d", i), Name: fmt.Sprintf("Solo %d", i), ATK: 1, DEF: 1})
	}
	rules.DeckMin, rules.DeckMax = len(deck), len(deck)
	// inDeck counts id in seat 0's deck: the deck list minus the hand, the graveyard and the field.
	inDeck := func(g *engine.Game, id string) int {
		v := g.View(0).Me
		n := countIDs(deck, id) - countIDs(v.Hand, id) - countIDs(v.Discard, id)
		for _, u := range v.Field {
			if u != nil && u.Card.ID == id {
				n--
			}
		}
		return n
	}
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{slices.Clone(deck), slices.Clone(deck)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 || handOf(g, 0, "fortune_reading") < 0 {
			continue
		}
		playHand(t, g, 0, "fortune_reading", "cast:%d")
		rev := g.View(0).Me.Revealed
		if len(rev) != 3 || rev[0].Card.ID != "twin" || (rev[1].Card.ID == "twin") == (rev[2].Card.ID == "twin") {
			continue // want the top three to be twin, then one twin and one other card
		}
		opts := g.View(0).Decision.Options
		if len(opts) != 4 || countLabel(opts, "Twin") != 2 {
			t.Fatalf("options %+v, want Twin twice, another card, then skip", opts)
		}
		handBefore, deckBefore := countIDs(g.View(0).Me.Hand, "twin"), inDeck(g, "twin")
		if deckBefore != 2 {
			t.Fatalf("setup: %d twins in the deck, want 2", deckBefore)
		}
		mustApply(t, g, 0, "choose:top:0")
		if got := countIDs(g.View(0).Me.Hand, "twin"); got != handBefore+1 {
			t.Errorf("twins in hand %d, want %d", got, handBefore+1)
		}
		if got := inDeck(g, "twin"); got != 1 {
			t.Errorf("twins in the deck %d, want the other copy still there", got)
		}
		return
	}
	t.Fatal("no seed puts two copies and another card on top with the spell in hand")
}

func countIDs(cs []engine.Card, id string) int {
	n := 0
	for _, c := range cs {
		if c.ID == id {
			n++
		}
	}
	return n
}

func countLabel(opts []engine.ChoiceOption, label string) int {
	n := 0
	for _, o := range opts {
		if o.Label == label {
			n++
		}
	}
	return n
}
