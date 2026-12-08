package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

const bloodResurrectionText = "Use only in Main 1. Pay 5 HP: Special Summon 1 monster from your graveyard; then you may pay 5 more HP to Special Summon 1 more monster. You cannot enter the Battle phase this turn."

// TestBloodResurrectionData pins Blood Resurrection / Huyết Tế Hồi Sinh (EFX-055 card 6).
func TestBloodResurrectionData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["blood_resurrection"], meta["blood_resurrection"]
	if c.Name != "Blood Resurrection" || m.NameVI != "Huyết Tế Hồi Sinh" || m.No != 64 || m.Rarity != "epic" || c.Faction != "" || c.Spell != engine.SpellInstant {
		t.Errorf("identity: %q %q no %d %q %q %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction, c.Spell)
	}
	want := []engine.Effect{{Trigger: cards.TriggerCast, Text: bloodResurrectionText}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "blood_resurrection.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
	limits, err := cards.LoadLimits("../../data/limits.yaml", pool)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := limits["blood_resurrection"]; !ok || n != 1 {
		t.Fatalf("limit %v %v, want 1", n, ok)
	}
}

// TestBloodResurrectionGate: Main 1 only, HP above 5, a free slot and a revivable monster.
func TestBloodResurrectionGate(t *testing.T) {
	pool, r := loadReal(t)
	spell := pool["blood_resurrection"]
	revivable := []engine.Card{{ID: "pad", Name: "Pad"}}
	commander := []engine.Card{{ID: "knight_commander", Name: "Knight Commander", NoSpecialSummon: true}}
	full := []engine.FieldUnit{{Slot: 0}, {Slot: 1}, {Slot: 2}}
	cases := []struct {
		name string
		api  *recAPI
		want bool
	}{
		{"ready", &recAPI{phase: engine.PhaseMain1, hp: 6, maxField: 3, graveCards: revivable}, true},
		{"main 2", &recAPI{phase: engine.PhaseMain2, hp: 30, maxField: 3, graveCards: revivable}, false},
		{"hp 5", &recAPI{phase: engine.PhaseMain1, hp: 5, maxField: 3, graveCards: revivable}, false},
		{"full field", &recAPI{phase: engine.PhaseMain1, hp: 30, maxField: 3, graveCards: revivable, ownField: full}, false},
		{"empty grave", &recAPI{phase: engine.PhaseMain1, hp: 30, maxField: 3}, false},
		{"only knight commander", &recAPI{phase: engine.PhaseMain1, hp: 30, maxField: 3, graveCards: commander}, false},
		{"commander and pad", &recAPI{phase: engine.PhaseMain1, hp: 30, maxField: 3, graveCards: append(slices.Clone(commander), revivable...)}, true},
	}
	for _, c := range cases {
		if got := r.CanCast(c.api, 0, spell); got != c.want {
			t.Errorf("%s: can_cast %v, want %v", c.name, got, c.want)
		}
	}
}

// bloodDuel builds a game with the given HP and field size where seat 0 has Sprout and Pad in its
// graveyard (Cataclysm after a summon, then Grave Calling) and Blood Resurrection still in hand.
func bloodDuel(t *testing.T, hp, maxField int) *engine.Game {
	t.Helper()
	return bloodDuelWith(t, hp, maxField, sprout)
}

// bloodDuelWith is bloodDuel with summoned as the monster that Cataclysm sends to the graveyard.
func bloodDuelWith(t *testing.T, hp, maxField int, summoned engine.Card) *engine.Game {
	t.Helper()
	return bloodDuelMilling(t, hp, maxField, summoned, nil, "pad")
}

// bloodDuelMilling is bloodDuelWith where Grave Calling mills the card with id mill, and the cards
// in deckOnly are shuffled into the deck and must stay out of the opening hand.
func bloodDuelMilling(t *testing.T, hp, maxField int, summoned engine.Card, deckOnly []engine.Card, mill string) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	const deckSize = 14
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	rules.StartHP = hp
	rules.MaxField = maxField
	d0 := append(shipped(t, "blood_resurrection", "cataclysm", "grave_calling"), summoned)
	deckCards := append(slices.Clone(d0), deckOnly...)
	padTo := func(d []engine.Card) []engine.Card {
		return append(slices.Clone(d), slices.Repeat([]engine.Card{pad}, deckSize-len(d))...)
	}
	for seed := int64(1); seed < 5000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{padTo(deckCards), padTo(nil)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		hand := g.View(0).Me.Hand
		ok := true
		for _, c := range d0 {
			if countID(hand, c.ID) < countID(d0, c.ID) {
				ok = false
			}
		}
		for _, c := range deckOnly {
			if countID(hand, c.ID) != countID(d0, c.ID) {
				ok = false
			}
		}
		if !ok {
			continue
		}
		playHand(t, g, 0, summoned.ID, "summon:%d:0:attack")
		playHand(t, g, 0, "cataclysm", "cast:%d")
		playHand(t, g, 0, "grave_calling", "cast:%d")
		mustApply(t, g, 0, "choose:card:"+mill)
		if grave := g.View(0).Me.Discard; len(grave) < 3 {
			t.Fatalf("graveyard %+v, want sprout, pad and the spells", grave)
		}
		return g
	}
	t.Fatal("no seed deals the hand")
	return nil
}

func decisionIDs(g *engine.Game) []string {
	d := g.View(0).Decision
	if d == nil {
		return nil
	}
	ids := make([]string, len(d.Options))
	for i, o := range d.Options {
		ids[i] = o.ID
	}
	return ids
}

func hasEvent(events []engine.Event, kind engine.EventType) bool {
	return slices.ContainsFunc(events, func(e engine.Event) bool { return e.Type == kind })
}

func TestBloodResurrectionRevivesTwo(t *testing.T) {
	g := bloodDuel(t, 30, 3)
	if hp := g.View(0).Me.HP; hp != 30 {
		t.Fatalf("setup HP %d", hp)
	}
	events := playHand(t, g, 0, "blood_resurrection", "cast:%d")
	if !hasEvent(events, engine.EvBattleSkip) {
		t.Error("no battle_skip event")
	}
	if d := g.View(0).Decision; d == nil || d.Private {
		t.Fatalf("decision %+v, want a public one", d)
	}
	if got, want := decisionIDs(g), []string{"sprout", "pad"}; !slices.Equal(got, want) {
		t.Fatalf("card1 options %v, want %v (no skip)", got, want)
	}
	mustApply(t, g, 0, "choose:sprout")
	// WEB-023: the 5 HP are paid at the pick, then the engine asks for the slot and the stance.
	if got, want := decisionIDs(g), []string{"slot:0", "slot:1", "slot:2"}; !slices.Equal(got, want) {
		t.Fatalf("place1 options %v, want %v", got, want)
	}
	events = answerPlace(t, g, 0, 1, engine.StanceAttack)
	if !slices.ContainsFunc(events, func(e engine.Event) bool { return e.Type == engine.EvSummon && e.From == "grave" }) {
		t.Errorf("no summon from the grave in %+v", events)
	}
	if hp := g.View(0).Me.HP; hp != 25 {
		t.Fatalf("HP %d after the first revive, want 25", hp)
	}
	if got, want := decisionIDs(g), []string{"pad", "skip"}; !slices.Equal(got, want) {
		t.Fatalf("card2 options %v, want %v", got, want)
	}
	mustApply(t, g, 0, "choose:pad")
	if got, want := decisionIDs(g), []string{"slot:0", "slot:2"}; !slices.Equal(got, want) {
		t.Fatalf("place2 options %v, want %v", got, want)
	}
	answerPlace(t, g, 0, 2, engine.StanceDefense)
	v := g.View(0)
	if v.Me.HP != 20 {
		t.Fatalf("HP %d, want 20", v.Me.HP)
	}
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "sprout" || u.Stance != engine.StanceAttack {
		t.Errorf("slot 1 %+v, want Sprout in attack", u)
	}
	if u := v.Me.Field[2]; u == nil || u.Card.ID != "pad" || u.Stance != engine.StanceDefense {
		t.Errorf("slot 2 %+v, want Pad in defense", u)
	}
	if v.Decision != nil {
		t.Errorf("decision still open: %+v", v.Decision)
	}
}

func TestBloodResurrectionSkipSecond(t *testing.T) {
	g := bloodDuel(t, 30, 3)
	playHand(t, g, 0, "blood_resurrection", "cast:%d")
	mustApply(t, g, 0, "choose:sprout")
	answerPlace(t, g, 0, 0, engine.StanceAttack)
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if v.Me.HP != 25 {
		t.Fatalf("HP %d, want 25", v.Me.HP)
	}
	if v.Decision != nil || v.Me.Field[0] == nil || v.Me.Field[0].Card.ID != "sprout" {
		t.Fatalf("field %+v decision %+v", v.Me.Field, v.Decision)
	}
	if !slices.ContainsFunc(v.Me.Discard, func(c engine.Card) bool { return c.ID == "pad" }) {
		t.Error("the Pad left the graveyard")
	}
}

func TestBloodResurrectionHP10NoSecondStep(t *testing.T) {
	g := bloodDuel(t, 10, 3)
	playHand(t, g, 0, "blood_resurrection", "cast:%d")
	mustApply(t, g, 0, "choose:sprout")
	answerPlace(t, g, 0, 0, engine.StanceAttack)
	v := g.View(0)
	if v.Me.HP != 5 {
		t.Fatalf("HP %d, want 5", v.Me.HP)
	}
	if v.Decision != nil {
		t.Fatalf("a second step opened at HP 5: %+v", v.Decision)
	}
}

func TestBloodResurrectionOneSlotNoSecondStep(t *testing.T) {
	g := bloodDuel(t, 30, 2)
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	playHand(t, g, 0, "blood_resurrection", "cast:%d")
	mustApply(t, g, 0, "choose:sprout")
	// One free slot: the engine skips the slot step and asks only for the stance.
	if got, want := decisionIDs(g), []string{"attack", "defense"}; !slices.Equal(got, want) {
		t.Fatalf("place1 options %v, want %v", got, want)
	}
	answerPlace(t, g, 0, 1, engine.StanceAttack)
	v := g.View(0)
	if v.Me.HP != 25 || v.Decision != nil {
		t.Fatalf("HP %d decision %+v, want 25 and none", v.Me.HP, v.Decision)
	}
}

func TestBloodResurrectionNeverOffersNoSpecialSummon(t *testing.T) {
	locked := engine.Card{ID: "locked_giant", Name: "Locked Giant", ATK: 1, DEF: 1, NoSpecialSummon: true}
	g := bloodDuelWith(t, 30, 3, locked)
	if !slices.ContainsFunc(g.View(0).Me.Discard, func(c engine.Card) bool { return c.ID == "locked_giant" }) {
		t.Fatal("the locked monster is not in the graveyard")
	}
	playHand(t, g, 0, "blood_resurrection", "cast:%d")
	if got, want := decisionIDs(g), []string{"pad"}; !slices.Equal(got, want) {
		t.Fatalf("card1 options %v, want %v", got, want)
	}
	mustApply(t, g, 0, "choose:pad")
	answerPlace(t, g, 0, 0, engine.StanceAttack)
	// Only the locked monster remains, so there is no second step.
	if g.View(0).Decision != nil {
		t.Fatalf("a second step opened: %+v", g.View(0).Decision)
	}
}

// TestBloodResurrectionBattleBackNextTurn: the lost Battle phase lasts this turn only. It runs in
// turn 3, the first turn where to_battle is legal for the caster at all (never in turn 1).
func TestBloodResurrectionBattleBackNextTurn(t *testing.T) {
	g := bloodDuel(t, 30, 3)
	mustApply(t, g, 0, "end_turn")
	if !slices.Contains(actionIDs(g.LegalActions(1)), "to_battle") {
		t.Fatalf("to_battle missing on the opponent's turn: %v", actionIDs(g.LegalActions(1)))
	}
	mustApply(t, g, 1, "end_turn")
	if !legalHas(g, "to_battle") {
		t.Fatalf("to_battle missing before the cast: %v", actionIDs(g.LegalActions(0)))
	}
	playHand(t, g, 0, "blood_resurrection", "cast:%d")
	mustApply(t, g, 0, "choose:sprout")
	answerPlace(t, g, 0, 0, engine.StanceAttack)
	mustApply(t, g, 0, "choose:skip")
	if legalHas(g, "to_battle") {
		t.Fatal("to_battle legal in the cast turn")
	}
	mustApply(t, g, 0, "end_turn")
	if !slices.Contains(actionIDs(g.LegalActions(1)), "to_battle") {
		t.Fatalf("to_battle missing on the opponent's turn after the cast: %v", actionIDs(g.LegalActions(1)))
	}
	mustApply(t, g, 1, "end_turn")
	if !legalHas(g, "to_battle") {
		t.Fatalf("to_battle missing next turn: %v", actionIDs(g.LegalActions(0)))
	}
}

// TestBloodResurrectionTwoCopiesOfOneMonster: the graveyard holds two Sprouts; each step offers the
// id once, and both end on the field.
func TestBloodResurrectionTwoCopiesOfOneMonster(t *testing.T) {
	g := bloodDuelMilling(t, 30, 3, sprout, []engine.Card{sprout}, "sprout")
	if n := countID(g.View(0).Me.Discard, "sprout"); n != 2 {
		t.Fatalf("setup: %d sprouts in the graveyard, want 2", n)
	}
	playHand(t, g, 0, "blood_resurrection", "cast:%d")
	if got, want := decisionIDs(g), []string{"sprout"}; !slices.Equal(got, want) {
		t.Fatalf("card1 options %v, want %v", got, want)
	}
	mustApply(t, g, 0, "choose:sprout")
	answerPlace(t, g, 0, 0, engine.StanceAttack)
	if got, want := decisionIDs(g), []string{"sprout", "skip"}; !slices.Equal(got, want) {
		t.Fatalf("card2 options %v, want %v", got, want)
	}
	mustApply(t, g, 0, "choose:sprout")
	answerPlace(t, g, 0, 1, engine.StanceAttack)
	v := g.View(0)
	if v.Me.HP != 20 {
		t.Fatalf("HP %d, want 20", v.Me.HP)
	}
	for slot := 0; slot < 2; slot++ {
		if u := v.Me.Field[slot]; u == nil || u.Card.ID != "sprout" {
			t.Errorf("slot %d %+v, want Sprout", slot, u)
		}
	}
	if n := countID(v.Me.Discard, "sprout"); n != 0 {
		t.Errorf("%d sprouts left in the graveyard", n)
	}
}
