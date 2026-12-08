package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const babyGoblinText = "Special Summon another Baby Goblin from your hand or deck."

// TestBabyGoblinTextMatchesData is the anti-drift guard for the card's data (EFX-039).
func TestBabyGoblinTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	c, m := pool["baby_goblin"], meta["baby_goblin"]
	if c.Name != "Baby Goblin" || m.NameVI != "Goblin Con" || m.No != 19 || m.Rarity != "common" || c.Faction != "goblin" || c.ATK != 1 || c.DEF != 1 {
		t.Errorf("card %+v meta %+v", c, m)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: "summoned", Text: babyGoblinText}}) || !r.Handles("baby_goblin") {
		t.Errorf("effects %+v handled %v", c.Effects, r.Handles("baby_goblin"))
	}
	if len(m.Printings) != 2 || m.Printings[0] != (cards.Printing{Style: "normal", Image: "baby_goblin.webp"}) || m.Printings[1] != (cards.Printing{Style: "foil", Image: "baby_goblin.webp"}) {
		t.Errorf("printings %+v, want normal then foil, both with the art", m.Printings)
	}
}

func TestBabyGoblinStepsAndHook(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["baby_goblin"]
	api := &recAPI{private: true, step: "source", free: []int{1, 2}, has: map[string]bool{"hand:baby_goblin": true, "deck:baby_goblin": true}}
	want := []engine.ChoiceOption{{ID: "hand", Label: "Từ tay", LabelEN: "From hand"}, {ID: "deck", Label: "Từ deck", LabelEN: "From deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if got := r.ChoiceOptions(api, 0, card, "summoned"); !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	api.has = nil
	if got := r.ChoiceOptions(api, 0, card, "summoned"); !reflect.DeepEqual(got, []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}) {
		t.Fatalf("none-left options %+v, want only skip", got)
	}
	api.free = nil
	if got := r.ChoiceOptions(api, 0, card, "summoned"); len(got) != 0 {
		t.Fatalf("options %+v with no free slot, want none", got)
	}
}

func TestBabyGoblinNoSlotNoOffer(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["baby_goblin"]
	api := &recAPI{}
	r.OnSummoned(api, 0, card)
	if api.offers != 0 {
		t.Fatalf("offers %d on a full field, want none", api.offers)
	}
	api = &recAPI{free: []int{1}}
	r.OnSummoned(api, 0, card)
	if len(api.offered) != 1 || !api.offered[0].private || api.offered[0].step != "source" {
		t.Fatalf("offers %+v, want one private source step", api.offered)
	}
}

// babyGame: seat 0 normal-summons a Baby Goblin into slot 0 of turn 1 from a deck of the given
// size of pups; ok then holds on the opening game.
func babyGame(t *testing.T, r *Runner, pool map[string]engine.Card, pups int, ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	d0 := cardsOf(pool["baby_goblin"], pups)
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	return elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) { p.summon(0, "baby_goblin", 0) }, ok)
}

func TestBabyGoblinSummonsFromHand(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := babyGame(t, r, pool, 3, func(g *engine.Game) bool { return handIndex(g, "baby_goblin") >= 0 })
	d := g.View(0).Decision
	if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "baby_goblin" || len(d.Options) < 2 || d.Options[0].ID != "hand" {
		t.Fatalf("decision %+v", d)
	}
	handBefore := len(g.View(0).Me.Hand)
	mustApply(t, g, 0, "choose:hand")
	mustApply(t, g, 0, "choose:slot:1")
	mustApply(t, g, 0, "choose:defense")
	v := g.View(0)
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "baby_goblin" || u.Stance != engine.StanceDefense {
		t.Fatalf("slot 1 %+v", v.Me.Field[1])
	}
	if len(v.Me.Hand) != handBefore-1 || l.text() != "" {
		t.Fatalf("hand %d -> %d, log %q", handBefore, len(v.Me.Hand), l.text())
	}
}

func TestBabyGoblinSummonsFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := babyGame(t, r, pool, 2, func(g *engine.Game) bool { return handIndex(g, "baby_goblin") < 0 }) // the other pup is in the deck
	d := g.View(0).Decision
	if d == nil || len(d.Options) != 2 || d.Options[0].ID != "deck" || d.Options[1].ID != "skip" {
		t.Fatalf("decision %+v, want deck and skip", d)
	}
	mustApply(t, g, 0, "choose:deck")
	mustApply(t, g, 0, "choose:slot:2")
	evs := mustApply(t, g, 0, "choose:attack")
	if u := g.View(0).Me.Field[2]; u == nil || u.Card.ID != "baby_goblin" || u.Stance != engine.StanceAttack {
		t.Fatalf("slot 2 %+v", g.View(0).Me.Field[2])
	}
	si := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSummon })
	if si < 0 || evs[si].From != "deck" || !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvShuffle }) {
		t.Fatalf("events %v, want a summon from the deck and a shuffle", eventTypes(evs))
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

func TestBabyGoblinSkip(t *testing.T) {
	pool, r := loadReal(t)
	g := babyGame(t, r, pool, 3, func(g *engine.Game) bool { return handIndex(g, "baby_goblin") >= 0 })
	handBefore := len(g.View(0).Me.Hand)
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[1] != nil || len(v.Me.Hand) != handBefore {
		t.Fatalf("after skip: decision %+v slot 1 %+v hand %d", v.Decision, v.Me.Field[1], len(v.Me.Hand))
	}
}

// TestBabyGoblinNoChain: the pup brought in by the effect is a Triệu hồi ĐB, so its own
// trigger stays quiet and no second decision opens although more pups wait in the hand.
func TestBabyGoblinNoChain(t *testing.T) {
	pool, r := loadReal(t)
	g := babyGame(t, r, pool, 5, func(g *engine.Game) bool { return handIndex(g, "baby_goblin") >= 0 })
	mustApply(t, g, 0, "choose:hand")
	mustApply(t, g, 0, "choose:slot:1")
	evs := mustApply(t, g, 0, "choose:attack")
	if g.View(0).Decision != nil || g.View(1).Decision != nil {
		t.Fatalf("a decision is open after the second pup arrived: %+v", g.View(0).Decision)
	}
	if slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvEffect && e.Detail == "summoned" }) {
		t.Fatalf("events %v hold a summoned effect for the placed pup", eventTypes(evs))
	}
}

func TestBabyGoblinOpensWithNoneLeft(t *testing.T) {
	pool, r := loadReal(t)
	g := babyGame(t, r, pool, 1, always)
	d := g.View(0).Decision
	if d == nil || !d.Private || len(d.Options) != 1 || d.Options[0].ID != "skip" {
		t.Fatalf("decision %+v, want a private step with only Bỏ qua", d)
	}
	if opp := g.View(1).Decision; opp == nil || len(opp.Options) != 0 {
		t.Fatalf("the opponent sees %+v, want no options", opp)
	}
}
