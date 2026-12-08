package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-092: the six recycling cards of CRD-034 that need ctx.grave_to_hand (or grave_to_deck in a cast):
// Hatchery Keeper (BAS 12), Scavenge (BAS 24), Acorn Keeper (BAS 40), Gleaning (BAS 75), Turtle Claw
// (MYT 37) and Book of Life and Death (MYT 70). Each runs its shipped script in a real engine game.

func TestRecyclingCardsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	cases := []struct {
		id, name, vi, series, rarity, faction, trigger string
		no                                             int
		spell                                          string
		draws                                          bool
	}{
		{"hatchery_keeper", "Hatchery Keeper", "Người Giữ Tổ Rồng", "BAS", "common", "dragon", "summoned", 12, "", false},
		{"scavenge", "Scavenge", "Hôi Của", "BAS", "common", "goblin", "cast", 24, engine.SpellInstant, false},
		{"acorn_keeper", "Acorn Keeper", "Sóc Giữ Hạt", "BAS", "common", "forest", "destroyed", 40, "", false},
		{"gleaning", "Gleaning", "Mót Lúa", "BAS", "rare", "", "cast", 75, engine.SpellInstant, true},
		{"turtle_claw", "Turtle Claw", "Móng Thần Kim Quy", "MYT", "rare", "lac_hong", "cast", 37, engine.SpellInstant, false},
		{"book_of_life_and_death", "Book of Life and Death", "Sổ Sinh Tử", "MYT", "epic", "tay_du", "ally_destroyed", 70, engine.SpellContinuous, false},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.vi || m.Series.Code != w.series || m.No != w.no || m.Rarity != w.rarity || c.Faction != w.faction || c.Spell != w.spell || !r.Handles(w.id) {
			t.Errorf("%s identity: %q %q %s %d %q %q %q handled %v", w.id, c.Name, m.NameVI, m.Series.Code, m.No, m.Rarity, c.Faction, c.Spell, r.Handles(w.id))
		}
		if len(c.Effects) != 1 || c.Effects[0].Trigger != w.trigger || c.Effects[0].Draws != w.draws {
			t.Errorf("%s effects %+v", w.id, c.Effects)
		}
		if len(m.Printings) != 2 || m.Printings[0].Style != "normal" || m.Printings[1].Style != "foil" {
			t.Errorf("%s printings %+v, want normal + foil", w.id, m.Printings)
		}
	}
	if b := pool["hatchery_keeper"]; b.ATK != 1 || b.DEF != 4 {
		t.Errorf("hatchery_keeper %d/%d", b.ATK, b.DEF)
	}
	if b := pool["acorn_keeper"]; b.ATK != 1 || b.DEF != 3 {
		t.Errorf("acorn_keeper %d/%d", b.ATK, b.DEF)
	}
	if b := pool["book_of_life_and_death"]; b.Continuous.Turns != 3 {
		t.Errorf("book_of_life_and_death turns %d, want 3", b.Continuous.Turns)
	}
}

// recycleDuel is spellDuel with a split deck: seat 0 holds exactly the hand list and the deckOnly
// cards wait in its deck (Grave Calling mills them, Clean Slate draws them).
func recycleDuel(t *testing.T, hand, deckOnly, opp []engine.Card) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	const deckSize = 14
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	padTo := func(d []engine.Card) []engine.Card {
		return append(slices.Clone(d), slices.Repeat([]engine.Card{pad}, deckSize-len(d))...)
	}
	d0 := append(slices.Clone(hand), deckOnly...)
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{padTo(d0), padTo(opp)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		ok := true
		for _, c := range d0 {
			if countID(g.View(0).Me.Hand, c.ID) != countID(hand, c.ID) {
				ok = false
			}
		}
		for _, c := range opp {
			if countID(g.View(1).Me.Hand, c.ID) < countID(opp, c.ID) {
				ok = false
			}
		}
		if ok {
			return g
		}
	}
	t.Fatal("no seed deals the hands")
	return nil
}

// skipOppChains answers every open chain window of seat 1 with skip (a Hush Crow in hand keeps them open).
func skipOppChains(t *testing.T, g *engine.Game) {
	t.Helper()
	for chainWindow(g, 1) != nil {
		mustApply(t, g, 1, "choose:skip")
	}
}

// millFromDeck casts Grave Calling and sends that deck monster to seat 0's graveyard.
func millFromDeck(t *testing.T, g *engine.Game, id string) {
	t.Helper()
	playHand(t, g, 0, "grave_calling", "cast:%d")
	skipOppChains(t, g)
	mustApply(t, g, 0, "choose:card:"+id)
}

func stepIDs(d *engine.Decision) []string {
	if d == nil {
		return nil
	}
	ids := []string{}
	for _, o := range d.Options {
		ids = append(ids, o.ID)
	}
	return ids
}

// publicStep is the open effect decision of seat 0, checked public (the opponent sees the same options).
func publicStep(t *testing.T, g *engine.Game, card string) []string {
	t.Helper()
	d := g.View(0).Decision
	if d == nil || d.Decider != 0 || d.Card.ID != card || d.Window != "" {
		t.Fatalf("decision %+v, want a step of %s", d, card)
	}
	if d.Private {
		t.Fatalf("%s step is private", card)
	}
	if o := g.View(1).Decision; o == nil || !slices.Equal(stepIDs(o), stepIDs(d)) {
		t.Fatalf("opponent sees %+v, want the same public options %v", o, stepIDs(d))
	}
	return stepIDs(d)
}

func TestHatcheryKeeperTakesEggOrWhelp(t *testing.T) {
	hand := shipped(t, "hatchery_keeper", "grave_calling", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "dragon_egg", "dragon_whelp"), nil)
	millFromDeck(t, g, "dragon_egg")
	millFromDeck(t, g, "dragon_whelp")
	playHand(t, g, 0, "hatchery_keeper", "summon:%d:0:defense")
	if got := publicStep(t, g, "hatchery_keeper"); !slices.Equal(got, []string{"card:dragon_egg", "card:dragon_whelp"}) {
		t.Fatalf("options %v, want the Egg and the Whelp, no skip", got)
	}
	evs := mustApply(t, g, 0, "choose:card:dragon_whelp")
	v := g.View(0)
	if countID(v.Me.Hand, "dragon_whelp") != 1 || countID(v.Me.Discard, "dragon_whelp") != 0 || countID(v.Me.Discard, "dragon_egg") != 1 {
		t.Fatalf("hand %v graveyard %v, want the Whelp in hand", v.Me.Hand, v.Me.Discard)
	}
	if !hasEventFor(evs, engine.EvGraveToHand, 0) || v.Decision != nil {
		t.Fatalf("events %+v decision %+v", evs, v.Decision)
	}
}

func TestHatcheryKeeperNothingToTake(t *testing.T) {
	g := recycleDuel(t, shipped(t, "hatchery_keeper"), nil, nil)
	playHand(t, g, 0, "hatchery_keeper", "summon:%d:0:defense")
	if d := g.View(0).Decision; d != nil {
		t.Fatalf("decision %+v with no Egg or Whelp in the graveyard", d)
	}
}

// Acorn Keeper never offers an Acorn Keeper, its own copy included.
func TestAcornKeeperOffersOtherForest(t *testing.T) {
	hand := shipped(t, "acorn_keeper", "cataclysm", "grave_calling", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "forest_cleric", "acorn_keeper"), nil)
	millFromDeck(t, g, "forest_cleric")
	millFromDeck(t, g, "acorn_keeper")
	playHand(t, g, 0, "acorn_keeper", "summon:%d:0:defense")
	playHand(t, g, 0, "cataclysm", "cast:%d")
	if got := publicStep(t, g, "acorn_keeper"); !slices.Equal(got, []string{"card:forest_cleric"}) {
		t.Fatalf("options %v, want only the Forest Cleric", got)
	}
	mustApply(t, g, 0, "choose:card:forest_cleric")
	v := g.View(0)
	if countID(v.Me.Hand, "forest_cleric") != 1 || countID(v.Me.Discard, "acorn_keeper") != 2 {
		t.Fatalf("hand %v graveyard %v", v.Me.Hand, v.Me.Discard)
	}
}

func TestScavengeGate(t *testing.T) {
	g := recycleDuel(t, shipped(t, "scavenge", "grave_calling"), shipped(t, "forest_cleric"), nil)
	if castable(g, 0, "scavenge") {
		t.Fatal("castable with an empty graveyard")
	}
	millFromDeck(t, g, "forest_cleric")
	if castable(g, 0, "scavenge") {
		t.Fatal("castable with no Goblin monster in the graveyard")
	}
}

// With one Goblin the second step never opens: the taken card is not offered again.
func TestScavengeOneGoblin(t *testing.T) {
	g := recycleDuel(t, shipped(t, "scavenge", "grave_calling"), shipped(t, "goblin_warrior"), nil)
	millFromDeck(t, g, "goblin_warrior")
	playHand(t, g, 0, "scavenge", "cast:%d")
	if got := publicStep(t, g, "scavenge"); !slices.Equal(got, []string{"card:goblin_warrior"}) {
		t.Fatalf("step 1 %v", got)
	}
	mustApply(t, g, 0, "choose:card:goblin_warrior")
	v := g.View(0)
	if v.Decision != nil || countID(v.Me.Hand, "goblin_warrior") != 1 {
		t.Fatalf("decision %+v hand %v, want the Goblin in hand and no second step", v.Decision, v.Me.Hand)
	}
}

func TestScavengeTwoGoblins(t *testing.T) {
	hand := shipped(t, "scavenge", "grave_calling", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "goblin_warrior", "goblin_elder"), nil)
	millFromDeck(t, g, "goblin_warrior")
	millFromDeck(t, g, "goblin_elder")
	playHand(t, g, 0, "scavenge", "cast:%d")
	if got := publicStep(t, g, "scavenge"); !slices.Equal(got, []string{"card:goblin_warrior", "card:goblin_elder"}) {
		t.Fatalf("step 1 %v, want both Goblins and no skip", got)
	}
	mustApply(t, g, 0, "choose:card:goblin_warrior")
	if got := publicStep(t, g, "scavenge"); !slices.Equal(got, []string{"card:goblin_elder", "skip"}) {
		t.Fatalf("step 2 %v, want the other Goblin and skip", got)
	}
	mustApply(t, g, 0, "choose:card:goblin_elder")
	v := g.View(0)
	if v.Decision != nil || countID(v.Me.Hand, "goblin_warrior") != 1 || countID(v.Me.Hand, "goblin_elder") != 1 || len(v.Me.Discard) != 3 {
		t.Fatalf("decision %+v hand %v graveyard %v", v.Decision, v.Me.Hand, v.Me.Discard)
	}
}

// gleaningGame mills two Goblin Warriors and a Forest Cleric (3 monsters, 2 ids) after checking the
// gate on 2.
func gleaningGame(t *testing.T, opp []engine.Card) *engine.Game {
	t.Helper()
	hand := shipped(t, "gleaning", "grave_calling", "grave_calling", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "goblin_warrior", "goblin_warrior", "forest_cleric"), opp)
	millFromDeck(t, g, "goblin_warrior")
	millFromDeck(t, g, "goblin_warrior")
	if castable(g, 0, "gleaning") {
		t.Fatal("castable with 2 monsters in the graveyard")
	}
	millFromDeck(t, g, "forest_cleric")
	if !castable(g, 0, "gleaning") {
		t.Fatal("not castable with 3 monsters (two copies of one id) in the graveyard")
	}
	return g
}

// gleanThree answers the three steps; each lists only what is still in the graveyard.
func gleanThree(t *testing.T, g *engine.Game) []engine.Event {
	t.Helper()
	var evs []engine.Event
	steps := []struct {
		want   []string
		choose string
	}{
		{[]string{"card:goblin_warrior", "card:forest_cleric"}, "goblin_warrior"},
		{[]string{"card:goblin_warrior", "card:forest_cleric"}, "goblin_warrior"},
		{[]string{"card:forest_cleric"}, "forest_cleric"},
	}
	for i, s := range steps {
		if got := publicStep(t, g, "gleaning"); !slices.Equal(got, s.want) {
			t.Fatalf("step %d %v, want %v", i+1, got, s.want)
		}
		evs = append(evs, mustApply(t, g, 0, "choose:card:"+s.choose)...)
	}
	return evs
}

func TestGleaningShufflesThreeDrawsTwo(t *testing.T) {
	g := gleaningGame(t, nil)
	before := g.View(0).Me
	evs := playHand(t, g, 0, "gleaning", "cast:%d")
	evs = append(evs, gleanThree(t, g)...)
	v := g.View(0)
	if v.Decision != nil || v.Me.DeckCount != before.DeckCount+3-2 || len(v.Me.Hand) != len(before.Hand)-1+2 {
		t.Fatalf("decision %+v deck %d -> %d hand %d -> %d, want +3 -2 and +2 -1", v.Decision, before.DeckCount, v.Me.DeckCount, len(before.Hand), len(v.Me.Hand))
	}
	if countID(v.Me.Discard, "goblin_warrior") != 0 || countID(v.Me.Discard, "forest_cleric") != 0 {
		t.Fatalf("graveyard %v still holds a gleaned monster", v.Me.Discard)
	}
	n := 0
	for _, e := range evs {
		if e.Type == engine.EvGraveToDeck && e.Player == 0 {
			n++
		}
	}
	if n != 3 || !hasEventFor(evs, engine.EvShuffle, 0) || !hasEventFor(evs, engine.EvDraw, 0) {
		t.Fatalf("grave_to_deck %d, events %+v", n, evs)
	}
}

// Under the owner's deck_lock (Hush Crow) the three still go to the deck and nothing is drawn.
func TestGleaningUnderDeckLock(t *testing.T) {
	g := gleaningGame(t, shipped(t, "hush_crow"))
	before := g.View(0).Me
	idx := handOf(g, 1, "hush_crow")
	evs := playHand(t, g, 0, "gleaning", "cast:%d")
	if chainWindow(g, 1) == nil {
		t.Fatal("no chain window for the Hush Crow")
	}
	evs = append(evs, mustApply(t, g, 1, fmt.Sprintf("choose:hand:%d", idx))...)
	evs = append(evs, gleanThree(t, g)...)
	v := g.View(0)
	if v.Me.DeckCount != before.DeckCount+3 || len(v.Me.Hand) != len(before.Hand)-1 {
		t.Fatalf("deck %d -> %d hand %d -> %d, want +3 to the deck and no draw", before.DeckCount, v.Me.DeckCount, len(before.Hand), len(v.Me.Hand))
	}
	if !hasEventFor(evs, engine.EvDeckLock, 0) || hasEventFor(evs, engine.EvDraw, 0) {
		t.Fatalf("events %+v", evs)
	}
}

// turtleGame: Clean Slate discards seat 0's hand (the graveyard cards listed in hand) and redraws its
// whole deck of 5, Turtle Claw included.
func turtleGame(t *testing.T, grave ...string) *engine.Game {
	t.Helper()
	hand := shipped(t, append([]string{"clean_slate"}, grave...)...)
	g := recycleDuel(t, hand, shipped(t, "turtle_claw"), nil)
	playHand(t, g, 0, "clean_slate", "cast:%d")
	settleDecisions(t, g)
	if handOf(g, 0, "turtle_claw") < 0 {
		t.Fatalf("Turtle Claw not drawn: hand %v", g.View(0).Me.Hand)
	}
	return g
}

func TestTurtleClawCrossbowFirst(t *testing.T) {
	g := turtleGame(t, "divine_crossbow", "cuoi")
	evs := playHand(t, g, 0, "turtle_claw", "cast:%d")
	v := g.View(0)
	if v.Decision != nil {
		t.Fatalf("decision %+v, want the Crossbow taken with no step", v.Decision)
	}
	if countID(v.Me.Hand, "divine_crossbow") != 1 || countID(v.Me.Discard, "cuoi") != 1 || !hasEventFor(evs, engine.EvGraveToHand, 0) {
		t.Fatalf("hand %v graveyard %v", v.Me.Hand, v.Me.Discard)
	}
}

func TestTurtleClawLacHongMonster(t *testing.T) {
	g := turtleGame(t, "cuoi")
	playHand(t, g, 0, "turtle_claw", "cast:%d")
	if got := publicStep(t, g, "turtle_claw"); !slices.Equal(got, []string{"card:cuoi"}) {
		t.Fatalf("options %v, want Cuoi and no skip", got)
	}
	mustApply(t, g, 0, "choose:card:cuoi")
	if v := g.View(0); v.Decision != nil || countID(v.Me.Hand, "cuoi") != 1 {
		t.Fatalf("decision %+v hand %v", v.Decision, v.Me.Hand)
	}
}

func TestTurtleClawNeedsCrossbowOrLacHong(t *testing.T) {
	g := turtleGame(t)
	if castable(g, 0, "turtle_claw") {
		t.Fatalf("castable with neither in the graveyard %v", g.View(0).Me.Discard)
	}
}

// spy is a Tây Du monster that lands on the opponent's field (RUL-021): a foreign unit there.
var spy = engine.Card{ID: "spy", Name: "Spy", ATK: 1, DEF: 1, Faction: "tay_du", SummonTo: engine.SummonToOpponent}

// Red Boy (an older copy waits in the graveyard) and the opponent's Spy, both on seat 0's field, are
// destroyed by Cataclysm: the Red Boy comes back (the newest copy), the Spy goes home and nothing moves.
func TestBookOfLifeAndDeathOwnTayDu(t *testing.T) {
	hand := shipped(t, "book_of_life_and_death", "red_boy", "cataclysm", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "red_boy"), []engine.Card{spy})
	millFromDeck(t, g, "red_boy")
	playHand(t, g, 0, "red_boy", "summon:%d:0:attack")
	playHand(t, g, 0, "book_of_life_and_death", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	if i := handOf(g, 1, "spy"); i < 0 || !legalHas2(g, 1, fmt.Sprintf("summon:%d:1:attack", i)) {
		t.Fatalf("spy not playable onto seat 0's field: %v", actionIDs(g.LegalActions(1)))
	}
	playHand(t, g, 1, "spy", "summon:%d:1:attack")
	mustApply(t, g, 1, "end_turn")
	if u := g.View(0).Me.Field[1]; u == nil || u.Card.ID != "spy" {
		t.Fatalf("seat 0 slot 1 %+v, want the foreign Spy", u)
	}
	hand0, grave1 := len(g.View(0).Me.Hand), len(g.View(1).Me.Discard)
	evs := playHand(t, g, 0, "cataclysm", "cast:%d")
	v := g.View(0)
	if countID(v.Me.Hand, "red_boy") != 1 || countID(v.Me.Discard, "red_boy") != 1 {
		t.Fatalf("hand %v graveyard %v, want one Red Boy back and the older copy left", v.Me.Hand, v.Me.Discard)
	}
	if len(v.Me.Hand) != hand0-1+1 || countID(g.View(1).Me.Discard, "spy") != 1 || len(g.View(1).Me.Discard) != grave1+1 {
		t.Fatalf("hand %d -> %d, seat 1 graveyard %v: the Spy must go home and stay", hand0, len(v.Me.Hand), g.View(1).Me.Discard)
	}
	n := 0
	for _, e := range evs {
		if e.Type == engine.EvGraveToHand {
			n++
		}
	}
	if n != 1 || v.Decision != nil {
		t.Fatalf("%d grave_to_hand events, decision %+v", n, v.Decision)
	}
}

// A token and a non-Tây-Du unit destroyed: nothing comes back.
func TestBookOfLifeAndDeathIgnoresTokenAndOtherFactions(t *testing.T) {
	hand := shipped(t, "book_of_life_and_death", "nezha", "snow_white", "cataclysm")
	g := recycleDuel(t, hand, nil, nil)
	playHand(t, g, 0, "nezha", "summon:%d:0:attack")
	playHand(t, g, 0, "book_of_life_and_death", "cast:%d")
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "snow_white", "summon:%d:1:attack")
	settleDecisions(t, g)
	tokens := 0
	for _, u := range g.View(0).Me.Field {
		if u != nil && u.Card.Token {
			tokens++
		}
	}
	if tokens != 1 {
		t.Fatalf("field %+v, want one token", g.View(0).Me.Field)
	}
	evs := playHand(t, g, 0, "cataclysm", "cast:%d")
	v := g.View(0)
	if countID(v.Me.Hand, "nezha") != 1 || countID(v.Me.Hand, "snow_white") != 0 || countID(v.Me.Discard, "snow_white") != 1 {
		t.Fatalf("hand %v graveyard %v, want only Nezha back", v.Me.Hand, v.Me.Discard)
	}
	n := 0
	for _, e := range evs {
		if e.Type == engine.EvGraveToHand {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d grave_to_hand events, want 1 (Nezha)", n)
	}
}
