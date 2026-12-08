package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// CRD-029: the first faction-less MYT cards (mercenaries).

func TestMercenaryCardsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	cases := []struct {
		id, name, vi, rarity, trigger, text string
		no                                  int
		spell                               bool
	}{
		{"shared_fortune", "Shared Fortune", "Lộc Chia Đôi", "common", "cast", "Draw 1 card; your opponent also draws 1 card.", 92, true},
		{"blood_price", "Blood Price", "Giá Máu", "common", "cast", "Choose 1: pay 3 HP, draw 1 card; or pay 5 HP, draw 2 cards.", 93, true},
		{"heavens_bounty", "Heaven's Bounty", "Lộc Trời", "rare", "cast", "Your opponent draws 3 cards.", 94, true},
		{"typhoon", "Typhoon", "Cuồng Phong", "epic", "cast", "Pay 4 HP: destroy every Spell/Trap on your opponent's field.", 95, true},
		{"ember_imp", "Ember Imp", "Tiểu Hoả Quỷ", "common", "per_turn", "Deal 1 damage to your opponent for each monster on their field (max 3).", 96, false},
	}
	for _, w := range cases {
		c, m := pool[w.id], meta[w.id]
		if c.Name != w.name || m.NameVI != w.vi || m.Series.Code != "MYT" || m.No != w.no || m.Rarity != w.rarity || c.Faction != "" || !r.Handles(w.id) {
			t.Errorf("%s identity: %q %q %s %d %q faction %q handled %v", w.id, c.Name, m.NameVI, m.Series.Code, m.No, m.Rarity, c.Faction, r.Handles(w.id))
		}
		if !slices.Equal(c.Effects, []engine.Effect{{Trigger: w.trigger, Text: w.text, Draws: w.id == "shared_fortune" || w.id == "blood_price"}}) {
			t.Errorf("%s effects %+v", w.id, c.Effects)
		}
		if w.spell != (c.IsSpell() && c.Spell == engine.SpellInstant) {
			t.Errorf("%s kind %q %q", w.id, c.Type, c.Spell)
		}
	}
	if c := pool["ember_imp"]; c.ATK != 2 || c.DEF != 2 {
		t.Errorf("ember_imp %d/%d, want 2/2", c.ATK, c.DEF)
	}
}

// mercDuel is spellDuelDeck with a chosen starting HP for both seats.
func mercDuel(t *testing.T, d0, d1 []engine.Card, deckSize, hp int) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	rules.StartHP = hp
	padTo := func(d []engine.Card) []engine.Card {
		return append(slices.Clone(d), slices.Repeat([]engine.Card{pad}, deckSize-len(d))...)
	}
	holds := func(g *engine.Game, p engine.PlayerID, d []engine.Card) bool {
		for _, c := range d {
			if countID(g.View(p).Me.Hand, c.ID) < countID(d, c.ID) {
				return false
			}
		}
		return true
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{padTo(d0), padTo(d1)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() == 0 && holds(g, 0, d0) && holds(g, 1, d1) {
			return g
		}
	}
	t.Fatal("no seed deals both hands")
	return nil
}

func TestSharedFortuneBothDraw(t *testing.T) {
	g := spellDuel(t, shipped(t, "shared_fortune"), nil)
	me, opp := g.View(0).Me, g.View(0).Opponent
	playHand(t, g, 0, "shared_fortune", "cast:%d")
	v := g.View(0)
	if len(v.Me.Hand) != len(me.Hand) || v.Me.DeckCount != me.DeckCount-1 {
		t.Fatalf("caster hand %d -> %d, deck %d -> %d; want the spell replaced by 1 draw", len(me.Hand), len(v.Me.Hand), me.DeckCount, v.Me.DeckCount)
	}
	if v.Opponent.HandCount != opp.HandCount+1 || v.Opponent.DeckCount != opp.DeckCount-1 {
		t.Fatalf("opponent hand %d -> %d, deck %d -> %d; want 1 draw", opp.HandCount, v.Opponent.HandCount, opp.DeckCount, v.Opponent.DeckCount)
	}
}

func TestBloodPriceChoices(t *testing.T) {
	g := mercDuel(t, shipped(t, "blood_price"), nil, 16, 30)
	hand := len(g.View(0).Me.Hand)
	playHand(t, g, 0, "blood_price", "cast:%d")
	d := g.View(0).Decision
	if d == nil || d.Private || d.Decider != 0 {
		t.Fatalf("decision %+v, want the caster's public step", d)
	}
	ids := []string{}
	for _, o := range d.Options {
		ids = append(ids, o.ID)
	}
	if !slices.Equal(ids, []string{"pay3", "pay5"}) {
		t.Fatalf("options %v, want pay3 and pay5", ids)
	}
	mustApply(t, g, 0, "choose:pay5")
	v := g.View(0)
	if v.Me.HP != 25 || len(v.Me.Hand) != hand+1 {
		t.Fatalf("hp %d hand %d -> %d; want 25 HP and 2 drawn for the spell", v.Me.HP, hand, len(v.Me.Hand))
	}

	// HP 5: only the 3 HP option; HP 3: not castable.
	g = mercDuel(t, shipped(t, "blood_price"), nil, 16, 5)
	playHand(t, g, 0, "blood_price", "cast:%d")
	if d := g.View(0).Decision; d == nil || len(d.Options) != 1 || d.Options[0].ID != "pay3" {
		t.Fatalf("decision at 5 HP %+v, want pay3 alone", d)
	}
	mustApply(t, g, 0, "choose:pay3")
	if hp := g.View(0).Me.HP; hp != 2 {
		t.Fatalf("hp %d after pay3 at 5, want 2", hp)
	}
	g = mercDuel(t, shipped(t, "blood_price"), nil, 16, 3)
	if legalHasPrefix(g, "cast:") {
		t.Fatalf("cast listed at 3 HP: %v", actionIDs(g.LegalActions(0)))
	}
}

func TestHeavensBountyOpponentDrawsAndDecksOut(t *testing.T) {
	g := spellDuel(t, shipped(t, "heavens_bounty"), nil)
	opp := g.View(0).Opponent
	playHand(t, g, 0, "heavens_bounty", "cast:%d")
	if v := g.View(0).Opponent; v.HandCount != opp.HandCount+3 || v.DeckCount != opp.DeckCount-3 {
		t.Fatalf("opponent hand %d -> %d, deck %d -> %d; want 3 drawn", opp.HandCount, v.HandCount, opp.DeckCount, v.DeckCount)
	}

	// A deck shorter than 3 loses (RUL-032).
	g = spellDuelDeck(t, shipped(t, "heavens_bounty"), nil, 11)
	if n := g.View(0).Opponent.DeckCount; n >= 3 {
		t.Fatalf("opponent deck %d, want under 3 for the deck-out case", n)
	}
	playHand(t, g, 0, "heavens_bounty", "cast:%d")
	v := g.View(0)
	if !v.Over || v.Winner == nil || *v.Winner != 0 {
		t.Fatalf("over %v winner %v, want seat 0 to win by deck-out", v.Over, v.Winner)
	}
}

func TestTyphoonDestroysOpponentSpellsOnly(t *testing.T) {
	g := mercDuel(t, shipped(t, "typhoon", "vine_trap"), shipped(t, "vine_trap", "goblin_trap", "ancient_forest"), 16, 30)
	if legalHas(g, "cast:"+itoa(handOf(g, 0, "typhoon"))) {
		t.Fatal("Typhoon listed while the opponent has no Phép/Bẫy")
	}
	playHand(t, g, 0, "vine_trap", "set:%d")
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "vine_trap", "set:%d")
	playHand(t, g, 1, "goblin_trap", "set:%d")
	playHand(t, g, 1, "ancient_forest", "cast:%d")
	mustApply(t, g, 1, "end_turn")
	hp := g.View(0).Me.HP
	playHand(t, g, 0, "typhoon", "cast:%d")
	if got := g.View(0).Me.HP; got != hp-4 {
		t.Fatalf("hp %d -> %d, want 4 paid", hp, got)
	}
	v := g.View(0)
	if v.Decision != nil {
		t.Fatalf("decision %+v, want none (Lua API v58: destroyed on cast)", v.Decision)
	}
	if v.Opponent.Env != nil || slices.ContainsFunc(v.Opponent.Spells, func(s *engine.SpellSlot) bool { return s != nil }) {
		t.Fatalf("opponent spells %+v env %v, want all gone", v.Opponent.Spells, v.Opponent.Env)
	}
	if !slices.ContainsFunc(v.Me.Spells, func(s *engine.SpellSlot) bool { return s != nil && s.Card.ID == "vine_trap" }) {
		t.Fatalf("own spells %+v, want the caster's set trap kept", v.Me.Spells)
	}
}

func TestEmberImpBurnsPerOpponentMonster(t *testing.T) {
	g := mercDuel(t, shipped(t, "ember_imp"), []engine.Card{ogre}, 16, 30)
	playHand(t, g, 0, "ember_imp", "summon:%d:0:attack")
	if legalHas(g, "activate:field:0") {
		t.Fatal("activate listed while the opponent has no monster")
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	hp := g.View(0).Opponent.HP
	mustApply(t, g, 0, "activate:field:0")
	if got := g.View(0).Opponent.HP; got != hp-1 {
		t.Fatalf("opponent hp %d -> %d, want 1 damage for 1 monster", hp, got)
	}
	if !legalHasPrefix(g, "attack:0") && !legalHas(g, "to_battle") {
		t.Fatalf("Ember Imp gave up its attack: %v", actionIDs(g.LegalActions(0)))
	}
}
