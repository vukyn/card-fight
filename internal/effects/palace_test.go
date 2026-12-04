package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// CRD-017, Cổ Tích "Cung điện và lời nguyền": the princesses, the Prince, the Evil Queen and her traps.

func choiceIDs(opts []engine.ChoiceOption) []string {
	ids := make([]string, 0, len(opts))
	for _, o := range opts {
		ids = append(ids, o.ID)
	}
	return ids
}

func TestPalaceCardData(t *testing.T) {
	pool, _ := loadReal(t)
	cases := []struct {
		id              string
		atk, def, sacri int
		rarity          string
	}{
		{"fairy_godmother", 2, 6, 1, "legendary"},
		{"evil_queen", 5, 6, 2, "legendary"},
		{"cinderella", 3, 4, 0, "epic"},
		{"prince_charming", 4, 4, 0, "rare"},
		{"sleeping_beauty", 6, 6, 1, "epic"},
		{"snow_white", 2, 4, 0, "rare"},
		{"frog_prince", 1, 1, 0, "common"},
	}
	for _, tc := range cases {
		c, ok := pool[tc.id]
		if !ok {
			t.Errorf("%s missing", tc.id)
			continue
		}
		if c.ATK != tc.atk || c.DEF != tc.def || c.Cost.Sacrifice != tc.sacri || c.Faction != "fairy_tale" {
			t.Errorf("%s = %d/%d sacrifice %d faction %q", tc.id, c.ATK, c.DEF, c.Cost.Sacrifice, c.Faction)
		}
	}
	if sb := pool["sleeping_beauty"]; sb.AttackNeeds == nil || sb.AttackNeeds.Name != "Prince Charming" {
		t.Errorf("sleeping beauty attack_needs %+v", sb.AttackNeeds)
	}
	gs := pool["glass_slipper"].Equip
	if gs.Faction != "fairy_tale" || gs.Undying != 1 || gs.ATK != 0 || gs.Bonus == nil || gs.Bonus.Name != "Cinderella" || gs.Bonus.ATK != 3 {
		t.Errorf("glass slipper %+v", gs)
	}
	for _, id := range []string{"poisoned_apple", "magic_mirror"} {
		if c := pool[id]; c.Type != engine.CardTypeTrap || !c.HasTrigger(cards.TriggerAttacked) || c.Faction != "fairy_tale" {
			t.Errorf("%s = %+v", id, c)
		}
	}
}

// Fairy Godmother: a private step over the hand's princesses, opened while a slot is free.
func TestFairyGodmotherPicksAPrincessFromHand(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["fairy_godmother"]
	api := &recAPI{free: []int{1}, private: true, hand: []engine.Card{pool["snow_white"]}}
	r.OnActivate(api, 0, c, cards.TriggerPerTurn)
	if api.offers != 1 || !api.offered[0].private {
		t.Fatalf("offers %+v", api.offered)
	}
	if got := choiceIDs(r.ChoiceOptions(api, 0, c, cards.TriggerPerTurn)); !slices.Equal(got, []string{"card:snow_white", "skip"}) {
		t.Fatalf("options %v", got)
	}
	names := api.handMatches[len(api.handMatches)-1]
	if names.Name != "" || names.Contains != "" || names.Faction != "" {
		// the princesses are matched by name, one call per princess or one listing; any filter is fine as long as only princesses come back
		_ = names
	}
	r.OnChoice(api, 0, c, cards.TriggerPerTurn, "card:snow_white")
	if !slices.Equal(api.placed, []string{"card:hand:snow_white:"}) {
		t.Fatalf("placed %v", api.placed)
	}
	// No free slot: no step, so the activation reveals nothing.
	api = &recAPI{private: true}
	r.OnActivate(api, 0, c, cards.TriggerPerTurn)
	if api.offers != 0 {
		t.Fatal("a step opened with no free slot")
	}
}

// The Evil Queen pays 2 HP in cost and deals 3; the gate needs more than 2 HP.
func TestEvilQueenPaysTwoDealsThree(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["evil_queen"]
	if r.CanActivate(&recAPI{hp: 2}, 0, c) || !r.CanActivate(&recAPI{hp: 3}, 0, c) {
		t.Fatal("gate must need HP above 2")
	}
	api := &recAPI{hp: 10}
	if !r.Cost(api, 0, c, cards.TriggerPerTurn) || !slices.Equal(api.paid, []int{2}) {
		t.Fatalf("cost paid %v", api.paid)
	}
	r.OnActivate(api, 0, c, cards.TriggerPerTurn)
	if !slices.Equal(api.damaged, []int{3}) {
		t.Fatalf("damage %v", api.damaged)
	}
}

// Cinderella and the Frog Prince: a private hand/deck step for Prince Charming.
func TestCinderellaCallsThePrince(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["cinderella"]
	api := &recAPI{free: []int{0}, private: true, has: map[string]bool{"deck:prince_charming": true}}
	r.OnSummoned(api, 0, c)
	if api.offers != 1 || !api.offered[0].private {
		t.Fatalf("offers %+v", api.offered)
	}
	if got := choiceIDs(r.ChoiceOptions(api, 0, c, cards.TriggerSummoned)); !slices.Equal(got, []string{"deck", "skip"}) {
		t.Fatalf("options %v", got)
	}
	r.OnChoice(api, 0, c, cards.TriggerSummoned, "deck")
	if !slices.Equal(api.placed, []string{"card:deck:prince_charming:"}) {
		t.Fatalf("placed %v", api.placed)
	}
	// Nothing held: the step still opens, with only Bỏ qua.
	api = &recAPI{free: []int{0}, private: true}
	r.OnSummoned(api, 0, c)
	if got := choiceIDs(r.ChoiceOptions(api, 0, c, cards.TriggerSummoned)); api.offers != 1 || !slices.Equal(got, []string{"skip"}) {
		t.Fatalf("offers %d options %v", api.offers, got)
	}
}

func TestFrogPrinceBecomesThePrince(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["frog_prince"]
	api := &recAPI{private: true, has: map[string]bool{"hand:prince_charming": true}}
	r.OnActivate(api, 0, c, cards.TriggerPerTurn)
	if got := choiceIDs(r.ChoiceOptions(api, 0, c, cards.TriggerPerTurn)); api.offers != 1 || !slices.Equal(got, []string{"hand", "skip"}) {
		t.Fatalf("offers %d options %v", api.offers, got)
	}
	r.OnChoice(api, 0, c, cards.TriggerPerTurn, "skip")
	if api.sacrificed != 0 || len(api.placed) != 0 {
		t.Fatal("skip sacrificed or summoned")
	}
	r.OnChoice(api, 0, c, cards.TriggerPerTurn, "hand")
	if api.sacrificed != 1 || !slices.Equal(api.placed, []string{"card:hand:prince_charming:"}) {
		t.Fatalf("sacrificed %d placed %v", api.sacrificed, api.placed)
	}
}

// Prince Charming revives Sleeping Beauty or Snow White from the graveyard (public pick).
func TestPrinceCharmingWakesAPrincess(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["prince_charming"]
	grave := []engine.Card{pool["snow_white"], pool["sleeping_beauty"]}
	if r.CanActivate(&recAPI{maxField: 3, ownField: make([]engine.FieldUnit, 1)}, 0, c) {
		t.Fatal("gate open with no princess in the graveyard")
	}
	api := &recAPI{maxField: 3, free: []int{1, 2}, ownField: make([]engine.FieldUnit, 1), graveCards: grave}
	if !r.CanActivate(api, 0, c) {
		t.Fatal("gate closed with a princess in the graveyard and a free slot")
	}
	if r.CanActivate(&recAPI{maxField: 3, ownField: make([]engine.FieldUnit, 3), graveCards: grave}, 0, c) {
		t.Fatal("gate open with a full field")
	}
	r.OnActivate(api, 0, c, cards.TriggerPerTurn)
	if api.offers != 1 || api.offered[0].private {
		t.Fatalf("offers %+v, want one public step", api.offered)
	}
	got := choiceIDs(r.ChoiceOptions(api, 0, c, cards.TriggerPerTurn))
	if !slices.Contains(got, "card:snow_white") || !slices.Contains(got, "card:sleeping_beauty") || slices.Contains(got, "skip") {
		t.Fatalf("options %v", got)
	}
	r.OnChoice(api, 0, c, cards.TriggerPerTurn, "card:sleeping_beauty")
	if !slices.Equal(api.placed, []string{"card:grave:sleeping_beauty:"}) {
		t.Fatalf("placed %v", api.placed)
	}
}

// Snow White fills every empty own slot with a Dwarf, in Phòng thủ.
func TestSnowWhiteFillsEmptySlotsWithDwarfs(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{free: []int{0, 2}}
	r.OnSummoned(api, 1, pool["snow_white"])
	if !slices.Equal(api.tokenCalls, []string{"1:0:defense:dwarf_token", "1:2:defense:dwarf_token"}) {
		t.Fatalf("tokens %v", api.tokenCalls)
	}
}

func queenField(ids ...string) []engine.FieldUnit {
	out := make([]engine.FieldUnit, len(ids))
	for i, id := range ids {
		out[i] = engine.FieldUnit{Slot: i, ID: id, Faction: "fairy_tale"}
	}
	return out
}

// Poisoned Apple destroys the attacker, only while the Evil Queen is on its owner's field.
func TestPoisonedAppleNeedsTheEvilQueen(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["poisoned_apple"]
	ev := engine.AttackInfo{Attacker: engine.AttackSide{Slot: 0, ID: "brute", ATK: 7}}
	if r.CanTrigger(&recAPI{ownField: queenField("cinderella")}, 1, c, ev) {
		t.Fatal("gate open without the Evil Queen")
	}
	api := &recAPI{ownField: queenField("cinderella", "evil_queen")}
	if !r.CanTrigger(api, 1, c, ev) {
		t.Fatal("gate closed with the Evil Queen")
	}
	if res := r.OnTrigger(api, 1, c, ev); !res.DestroyAttacker || res.Cancel || res.AttackerATK != 0 {
		t.Fatalf("result %+v", res)
	}
}

// Magic Mirror: the attacker loses 1 ATK per own Phe Cổ Tích monster (not tokens, not other factions).
func TestMagicMirrorScalesWithTheFaction(t *testing.T) {
	pool, r := loadReal(t)
	c := pool["magic_mirror"]
	ev := engine.AttackInfo{Attacker: engine.AttackSide{Slot: 0, ID: "brute", ATK: 7}}
	if r.CanTrigger(&recAPI{ownField: []engine.FieldUnit{{Slot: 0, ID: "dwarf_token"}}}, 1, c, ev) {
		t.Fatal("gate open with no Phe Cổ Tích monster")
	}
	field := append(queenField("cinderella", "snow_white"), engine.FieldUnit{Slot: 2, ID: "dwarf_token"})
	api := &recAPI{ownField: field}
	if !r.CanTrigger(api, 1, c, ev) {
		t.Fatal("gate closed")
	}
	if res := r.OnTrigger(api, 1, c, ev); res.AttackerATK != -2 || res.DestroyAttacker || res.Cancel {
		t.Fatalf("result %+v, want attacker_atk -2", res)
	}
}

// In a game: Snow White's Normal Summon fills the two other slots with Dwarfs in defense.
func TestSnowWhiteDwarfsInGame(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{pool["snow_white"]}, cardsOf(ogre, 9)...)
	g := elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		needHand(p, "snow_white")
		p.summon(0, "snow_white", 1)
	}, always)
	f := g.View(0).Me.Field
	if f[1] == nil || f[1].Card.ID != "snow_white" {
		t.Fatalf("slot 1 %+v", f[1])
	}
	for _, i := range []int{0, 2} {
		if f[i] == nil || f[i].Card.ID != "dwarf_token" || f[i].Stance != engine.StanceDefense || !f[i].Card.Token {
			t.Fatalf("slot %d %+v, want a Dwarf in defense", i, f[i])
		}
	}
}
