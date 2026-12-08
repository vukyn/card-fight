package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-037: the three recycling cards of CRD-034 built on today's engine: Goblin Shaman (BAS 25),
// Knight Chaplain (BAS 53) and Out of the Wolf's Belly (MYT 92).

func TestRecyclingThreeData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	cases := []struct {
		id, name, vi, series, faction, trigger, spell string
		no, atk, def                                  int
	}{
		{"goblin_shaman", "Goblin Shaman", "Goblin Pháp Sư", "BAS", "goblin", "per_turn", "", 25, 1, 3},
		{"knight_chaplain", "Knight Chaplain", "Tuyên Uý Hiệp Sĩ", "BAS", "knight", "per_turn", "", 53, 1, 4},
		{"out_of_the_wolfs_belly", "Out of the Wolf's Belly", "Thoát Khỏi Bụng Sói", "MYT", "fairy_tale", "cast", engine.SpellInstant, 92, 0, 0},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.vi || m.Series.Code != w.series || m.No != w.no || m.Rarity != "rare" || c.Faction != w.faction ||
			c.Spell != w.spell || c.ATK != w.atk || c.DEF != w.def || !r.Handles(w.id) {
			t.Errorf("%s identity: %q %q %s %d %q %q %q %d/%d handled %v", w.id, c.Name, m.NameVI, m.Series.Code, m.No, m.Rarity, c.Faction, c.Spell, c.ATK, c.DEF, r.Handles(w.id))
		}
		if len(c.Effects) != 1 || c.Effects[0].Trigger != w.trigger {
			t.Errorf("%s effects %+v", w.id, c.Effects)
		}
		if len(m.Printings) != 2 || m.Printings[0].Style != "normal" || m.Printings[1].Style != "foil" {
			t.Errorf("%s printings %+v, want normal + foil", w.id, m.Printings)
		}
	}
}

// defenseUnits counts seat 0's units of that id in Defense.
func defenseUnits(g *engine.Game, id string) int {
	n := 0
	for _, u := range g.View(0).Me.Field {
		if u != nil && u.Card.ID == id && u.Stance == engine.StanceDefense {
			n++
		}
	}
	return n
}

// shamanGame: two Goblin Warriors and a Goblin King in the graveyard, the Shaman on slot 0.
func shamanGame(t *testing.T) *engine.Game {
	t.Helper()
	hand := shipped(t, "goblin_shaman", "grave_calling", "grave_calling", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "goblin_warrior", "goblin_warrior", "goblin_king"), nil)
	millFromDeck(t, g, "goblin_warrior")
	millFromDeck(t, g, "goblin_warrior")
	millFromDeck(t, g, "goblin_king")
	playHand(t, g, 0, "goblin_shaman", "summon:%d:0:attack")
	return g
}

func TestGoblinShamanRevivesTwoInDefense(t *testing.T) {
	g := shamanGame(t)
	if !legalHas2(g, 0, "activate:field:0") {
		t.Fatalf("not activatable: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, "activate:field:0")
	if u := g.View(0).Me.Field[0]; u != nil {
		t.Fatalf("slot 0 %+v, want the Shaman sacrificed", u)
	}
	if got := publicStep(t, g, "goblin_shaman"); !slices.Equal(got, []string{"card:goblin_warrior"}) {
		t.Fatalf("step 1 %v, want the Warrior only (King and Shaman excluded), no skip", got)
	}
	mustApply(t, g, 0, "choose:card:goblin_warrior")
	settlePlace(t, g)
	if got := publicStep(t, g, "goblin_shaman"); !slices.Equal(got, []string{"card:goblin_warrior", "skip"}) {
		t.Fatalf("step 2 %v, want the second Warrior and skip", got)
	}
	mustApply(t, g, 0, "choose:card:goblin_warrior")
	settlePlace(t, g)
	v := g.View(0)
	if v.Decision != nil || defenseUnits(g, "goblin_warrior") != 2 || countID(v.Me.Discard, "goblin_shaman") != 1 || countID(v.Me.Discard, "goblin_king") != 1 {
		t.Fatalf("decision %+v field %v graveyard %v", v.Decision, fieldIDs(g, 0), v.Me.Discard)
	}
}

func TestGoblinShamanSecondStepSkips(t *testing.T) {
	g := shamanGame(t)
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:card:goblin_warrior")
	settlePlace(t, g)
	mustApply(t, g, 0, "choose:skip")
	if v := g.View(0); v.Decision != nil || defenseUnits(g, "goblin_warrior") != 1 || countID(v.Me.Discard, "goblin_warrior") != 1 {
		t.Fatalf("decision %+v field %v graveyard %v", v.Decision, fieldIDs(g, 0), v.Me.Discard)
	}
}

// With only excluded Goblins in the graveyard the Shaman cannot be activated.
func TestGoblinShamanGate(t *testing.T) {
	hand := shipped(t, "goblin_shaman", "grave_calling")
	g := recycleDuel(t, hand, shipped(t, "goblin_king"), nil)
	millFromDeck(t, g, "goblin_king")
	playHand(t, g, 0, "goblin_shaman", "summon:%d:0:attack")
	if legalHas2(g, 0, "activate:field:0") {
		t.Fatal("activatable with only the Goblin King in the graveyard")
	}
}

// settlePlace answers open placement steps of seat 0 with the first option.
func settlePlace(t *testing.T, g *engine.Game) {
	t.Helper()
	for range 4 {
		d := g.View(0).Decision
		if d == nil || d.Window != "place" {
			return
		}
		mustApply(t, g, 0, "choose:"+d.Options[0].ID)
	}
}

// chaplainGame mills the given Knights; the Chaplain lands on slot 0 and a Squire waits in the deck.
func chaplainGame(t *testing.T, mill ...string) *engine.Game {
	t.Helper()
	hand := shipped(t, "knight_chaplain")
	for range mill {
		hand = append(hand, shipped(t, "grave_calling")...)
	}
	g := recycleDuel(t, hand, shipped(t, append(slices.Clone(mill), "squire")...), nil)
	for _, id := range mill {
		millFromDeck(t, g, id)
	}
	playHand(t, g, 0, "knight_chaplain", "summon:%d:0:attack")
	return g
}

func TestKnightChaplainShufflesAndSquire(t *testing.T) {
	g := chaplainGame(t, "elite_swordsman")
	deck := g.View(0).Me.DeckCount
	mustApply(t, g, 0, "activate:field:0")
	if got := publicStep(t, g, "knight_chaplain"); !slices.Equal(got, []string{"card:elite_swordsman"}) {
		t.Fatalf("step 1 %v, want the Swordsman, no skip", got)
	}
	evs := mustApply(t, g, 0, "choose:card:elite_swordsman")
	if !hasEventFor(evs, engine.EvGraveToDeck, 0) || countID(g.View(0).Me.Discard, "elite_swordsman") != 0 {
		t.Fatalf("events %+v graveyard %v", evs, g.View(0).Me.Discard)
	}
	d := g.View(0).Decision
	if d == nil || !d.Private || d.Card.ID != "knight_chaplain" || !slices.Equal(stepIDs(d), []string{"card:squire", "skip"}) {
		t.Fatalf("squire step %+v, want private Squire + skip", d)
	}
	if o := g.View(1).Decision; o == nil || len(o.Options) != 0 {
		t.Fatalf("opponent sees %+v, want the step with no options", o)
	}
	mustApply(t, g, 0, "choose:card:squire")
	settlePlace(t, g)
	if v := g.View(0); v.Decision != nil || !slices.Contains(fieldIDs(g, 0), "squire") || v.Me.DeckCount != deck {
		t.Fatalf("decision %+v field %v deck %d -> %d", v.Decision, fieldIDs(g, 0), deck, v.Me.DeckCount)
	}
}

// Another Knight goes back with no Squire step.
func TestKnightChaplainPlainKnight(t *testing.T) {
	g := chaplainGame(t, "squire")
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 0, "choose:card:squire")
	if v := g.View(0); v.Decision != nil || countID(v.Me.Discard, "squire") != 0 {
		t.Fatalf("decision %+v graveyard %v", v.Decision, v.Me.Discard)
	}
}

func TestKnightChaplainGate(t *testing.T) {
	g := chaplainGame(t)
	if legalHas2(g, 0, "activate:field:0") {
		t.Fatal("activatable with no Knight monster in the graveyard")
	}
}

// bellyGame: Clean Slate sends the listed hand cards to the graveyard and redraws the deck, where the
// Wolf's Belly (and the hand list's extras) wait.
func bellyGame(t *testing.T, grave []string, deck ...string) *engine.Game {
	t.Helper()
	hand := shipped(t, append([]string{"clean_slate"}, grave...)...)
	g := recycleDuel(t, hand, shipped(t, append([]string{"out_of_the_wolfs_belly"}, deck...)...), nil)
	playHand(t, g, 0, "clean_slate", "cast:%d")
	settleDecisions(t, g)
	if handOf(g, 0, "out_of_the_wolfs_belly") < 0 {
		t.Fatalf("Wolf's Belly not drawn: hand %v", g.View(0).Me.Hand)
	}
	return g
}

func TestWolfsBellyPicksOne(t *testing.T) {
	g := bellyGame(t, []string{"little_red_riding_hood", "grandmother"})
	playHand(t, g, 0, "out_of_the_wolfs_belly", "cast:%d")
	if got := publicStep(t, g, "out_of_the_wolfs_belly"); !slices.Equal(got, []string{"card:little_red_riding_hood", "card:grandmother"}) {
		t.Fatalf("options %v, want both, no skip", got)
	}
	mustApply(t, g, 0, "choose:card:grandmother")
	settlePlace(t, g)
	if v := g.View(0); v.Decision != nil || !slices.Contains(fieldIDs(g, 0), "grandmother") || countID(v.Me.Discard, "little_red_riding_hood") != 1 {
		t.Fatalf("decision %+v field %v graveyard %v", v.Decision, fieldIDs(g, 0), v.Me.Discard)
	}
}

func TestWolfsBellyOneInGraveyard(t *testing.T) {
	g := bellyGame(t, []string{"grandmother"})
	playHand(t, g, 0, "out_of_the_wolfs_belly", "cast:%d")
	settlePlace(t, g)
	if v := g.View(0); v.Decision != nil || !slices.Contains(fieldIDs(g, 0), "grandmother") {
		t.Fatalf("decision %+v field %v", v.Decision, fieldIDs(g, 0))
	}
}

func TestWolfsBellyBothWithHuntsman(t *testing.T) {
	g := bellyGame(t, []string{"little_red_riding_hood", "grandmother"}, "huntsman")
	playHand(t, g, 0, "huntsman", "summon:%d:0:attack")
	playHand(t, g, 0, "out_of_the_wolfs_belly", "cast:%d")
	settlePlace(t, g)
	f := fieldIDs(g, 0)
	if v := g.View(0); v.Decision != nil || !slices.Contains(f, "little_red_riding_hood") || !slices.Contains(f, "grandmother") || countID(v.Me.Discard, "little_red_riding_hood")+countID(v.Me.Discard, "grandmother") != 0 {
		t.Fatalf("decision %+v field %v graveyard %v", v.Decision, f, v.Me.Discard)
	}
}

func TestWolfsBellyGate(t *testing.T) {
	g := bellyGame(t, nil)
	if castable(g, 0, "out_of_the_wolfs_belly") {
		t.Fatal("castable with neither in the graveyard")
	}
}
