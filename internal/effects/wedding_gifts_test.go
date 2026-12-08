package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-061: the three wedding gifts, Iron Horse and Mi Nuong.

var giftIDs = []string{"nine_tusk_elephant", "nine_spur_rooster", "nine_mane_horse"}

func TestWeddingCardsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	gifts := map[string][2]string{
		"nine_tusk_elephant": {"Nine-Tusk Elephant", "Voi Chín Ngà"},
		"nine_spur_rooster":  {"Nine-Spur Rooster", "Gà Chín Cựa"},
		"nine_mane_horse":    {"Nine-Mane Horse", "Ngựa Chín Hồng Mao"},
	}
	const bride = "If it is Son Tinh or Thuy Tinh: Special Summon Mi Nuong from your hand or deck."
	// CRD-022: each gift keeps the +2/+2 and the Mi Nuong clause and gains one effect of its own.
	equips := map[string]engine.EquipStats{
		"nine_tusk_elephant": {ATK: 2, DEF: 2, Faction: "lac_hong", WaterImmune: true},
		"nine_spur_rooster":  {ATK: 2, DEF: 2, Faction: "lac_hong", ImmuneEffectDestroy: true},
		"nine_mane_horse":    {ATK: 2, DEF: 2, Faction: "lac_hong"},
	}
	effects := map[string][]engine.Effect{
		"nine_tusk_elephant": {{Trigger: cards.TriggerEquipAttached, Text: bride}},
		"nine_spur_rooster": {{Trigger: cards.TriggerEquipAttached, Text: bride},
			{Trigger: cards.TriggerKill, Text: "When the equipped monster destroys a monster in battle: draw 1 card.", Draws: true}},
		"nine_mane_horse": {{Trigger: cards.TriggerEquipAttached, Text: "The equipped monster may attack 1 more time this turn. " + bride}},
	}
	for i, id := range giftIDs {
		c, m := pool[id], meta[id]
		if c.Name != gifts[id][0] || m.NameVI != gifts[id][1] || m.No != 29+i || m.Rarity != "epic" || c.Faction != "lac_hong" ||
			c.Equip != equips[id] || !slices.Equal(c.Tags, []string{"offering"}) || !r.Handles(id) ||
			!slices.Equal(c.Effects, effects[id]) {
			t.Errorf("%s: card %+v meta %+v", id, c, m)
		}
	}
	h := pool["iron_horse"]
	if h.Name != "Iron Horse" || meta["iron_horse"].NameVI != "Ngựa Sắt" || meta["iron_horse"].No != 32 || meta["iron_horse"].Rarity != "rare" ||
		h.Equip != (engine.EquipStats{ATK: 2, Flying: true}) || r.Handles("iron_horse") {
		t.Errorf("iron_horse: %+v", h)
	}
	n := pool["mi_nuong"]
	if n.Name != "Mi Nuong" || meta["mi_nuong"].NameVI != "Mị Nương" || meta["mi_nuong"].No != 33 || meta["mi_nuong"].Rarity != "epic" ||
		n.ATK != 2 || n.DEF != 2 || n.SummonByTag != "offering" || !n.OnePerField || !r.Handles("mi_nuong") {
		t.Errorf("mi_nuong: %+v", n)
	}
}

// weddingDuel starts a game (seat 0 first, field of maxField slots) whose d0 holds hand, plus three
// Mi Nuong in the deck, and keeps the seed where Mi Nuong sits in hand and/or deck as asked.
func weddingDuel(t *testing.T, hand []string, bride string, maxField int) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	const deckSize = 20
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	rules.MaxField = maxField
	var d0 []engine.Card
	for _, id := range hand {
		if id == "pad" {
			d0 = append(d0, pad)
		} else {
			d0 = append(d0, shipped(t, id)...)
		}
	}
	if bride != "none" {
		d0 = append(d0, shipped(t, "mi_nuong", "mi_nuong", "mi_nuong")...)
	}
	d0 = append(d0, slices.Repeat([]engine.Card{pad}, deckSize-len(d0))...)
	d1 := slices.Repeat([]engine.Card{pad}, deckSize)
	for seed := int64(1); seed < 30000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, d1}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		ok := true
		for _, id := range hand {
			ok = ok && handOf(g, 0, id) >= 0
		}
		inHand := countID(g.View(0).Me.Hand, "mi_nuong")
		switch bride {
		case "hand": // some in hand, some left in the deck
			ok = ok && inHand >= 1 && inHand <= 2
		case "deck":
			ok = ok && inHand == 0
		}
		if ok {
			return g
		}
	}
	t.Fatalf("no seed for hand %v bride %s", hand, bride)
	return nil
}

func wedHand(groom, gift string) []string {
	if groom == "thuy_tinh" {
		return []string{groom, gift, "pad"}
	}
	return []string{groom, gift}
}

func giftOn(t *testing.T, g *engine.Game, gift, groom string) {
	t.Helper()
	if groom == "thuy_tinh" { // Hiến tế 1: a Pad first, sacrificed two turns later
		playHand(t, g, 0, "pad", "summon:%d:0:attack")
		mustApply(t, g, 0, "end_turn")
		mustApply(t, g, 1, "end_turn")
		playHand(t, g, 0, groom, "summon:%d:0:attack:0")
	} else {
		playHand(t, g, 0, groom, "summon:%d:0:attack")
	}
	playHand(t, g, 0, gift, "cast:%d:0")
}

var (
	optHand = engine.ChoiceOption{ID: "hand", Label: "Từ tay", LabelEN: "From hand", Card: "mi_nuong"}
	optDeck = engine.ChoiceOption{ID: "deck", Label: "Từ deck", LabelEN: "From deck", Card: "mi_nuong"}
	optSkip = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
)

func TestGiftOffersHandDeckSkip(t *testing.T) {
	for _, groom := range []string{"son_tinh", "thuy_tinh"} {
		for _, gift := range giftIDs {
			t.Run(groom+"/"+gift, func(t *testing.T) {
				g := weddingDuel(t, wedHand(groom, gift), "hand", 3)
				giftOn(t, g, gift, groom)
				d := g.View(0).Decision
				if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != gift || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{optHand, optDeck, optSkip}) {
					t.Fatalf("decision %+v", d)
				}
				if o := g.View(1).Decision; o == nil || !o.Private || o.Options == nil || len(o.Options) != 0 {
					t.Fatalf("the opponent's view of the step: %+v", o)
				}
			})
		}
	}
}

func TestGiftHandPickSummonsMiNuong(t *testing.T) {
	g := weddingDuel(t, []string{"son_tinh", "nine_tusk_elephant"}, "hand", 3)
	hand, deck := countID(g.View(0).Me.Hand, "mi_nuong"), g.View(0).Me.DeckCount
	giftOn(t, g, "nine_tusk_elephant", "son_tinh")
	mustApply(t, g, 0, "choose:hand")
	if d := g.View(0).Decision; d == nil || d.Window != "place" || d.Card.ID != "mi_nuong" || d.Private {
		t.Fatalf("want the public placement step, got %+v", d)
	}
	answerPlace(t, g, 0, 1, engine.StanceDefense)
	v := g.View(0)
	u := v.Me.Field[1]
	if u == nil || u.Card.ID != "mi_nuong" || u.Stance != engine.StanceDefense || v.Decision != nil {
		t.Fatalf("field %+v decision %+v", v.Me.Field, v.Decision)
	}
	if countID(v.Me.Hand, "mi_nuong") != hand-1 || v.Me.DeckCount != deck {
		t.Fatalf("hand %d (was %d) deck %d (was %d)", countID(v.Me.Hand, "mi_nuong"), hand, v.Me.DeckCount, deck)
	}
}

func TestGiftDeckPickSummonsAndShuffles(t *testing.T) {
	g := weddingDuel(t, wedHand("thuy_tinh", "nine_mane_horse"), "deck", 3)
	giftOn(t, g, "nine_mane_horse", "thuy_tinh")
	deck := g.View(0).Me.DeckCount
	if d := g.View(0).Decision; d == nil || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{optDeck, optSkip}) {
		t.Fatalf("decision %+v, want deck and skip", d)
	}
	evs := mustApply(t, g, 0, "choose:deck")
	evs = append(evs, answerPlace(t, g, 0, 1, engine.StanceAttack)...)
	if !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvShuffle && e.Player == 0 }) {
		t.Fatalf("no shuffle in %+v", evs)
	}
	v := g.View(0)
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "mi_nuong" || v.Me.DeckCount != deck-1 {
		t.Fatalf("field %+v deck %d (was %d)", v.Me.Field, v.Me.DeckCount, deck)
	}
}

func TestGiftSkipPlacesNothing(t *testing.T) {
	g := weddingDuel(t, []string{"son_tinh", "nine_spur_rooster"}, "hand", 3)
	hand, deck := len(g.View(0).Me.Hand), g.View(0).Me.DeckCount
	giftOn(t, g, "nine_spur_rooster", "son_tinh")
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[1] != nil || v.Me.DeckCount != deck || len(v.Me.Hand) != hand-2 {
		t.Fatalf("decision %+v field %+v hand %d deck %d", v.Decision, v.Me.Field, len(v.Me.Hand), v.Me.DeckCount)
	}
}

func TestGiftOnlySkipWhenNoMiNuong(t *testing.T) {
	g := weddingDuel(t, []string{"son_tinh", "nine_tusk_elephant"}, "none", 3)
	giftOn(t, g, "nine_tusk_elephant", "son_tinh")
	d := g.View(0).Decision
	if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{optSkip}) {
		t.Fatalf("decision %+v, want a private step holding only skip", d)
	}
	if o := g.View(1).Decision; o == nil || !o.Private || len(o.Options) != 0 {
		t.Fatalf("the opponent's view: %+v", o)
	}
}

func TestGiftOpensNothing(t *testing.T) {
	t.Run("another Lac Hong monster", func(t *testing.T) {
		g := weddingDuel(t, []string{"coconut_boy", "nine_tusk_elephant"}, "hand", 3)
		giftOn(t, g, "nine_tusk_elephant", "coconut_boy")
		if g.View(0).Decision != nil || g.View(1).Decision != nil {
			t.Fatalf("decision %+v", g.View(0).Decision)
		}
	})
	t.Run("full field", func(t *testing.T) {
		g := weddingDuel(t, []string{"son_tinh", "nine_tusk_elephant"}, "hand", 1)
		giftOn(t, g, "nine_tusk_elephant", "son_tinh")
		if g.View(0).Decision != nil || g.View(1).Decision != nil {
			t.Fatalf("decision %+v", g.View(0).Decision)
		}
	})
	t.Run("Mi Nuong already on the field", func(t *testing.T) {
		g := weddingDuel(t, []string{"son_tinh", "nine_tusk_elephant", "nine_spur_rooster"}, "hand", 3)
		giftOn(t, g, "nine_tusk_elephant", "son_tinh")
		mustApply(t, g, 0, "choose:hand")
		answerPlace(t, g, 0, 1, engine.StanceAttack)
		playHand(t, g, 0, "nine_spur_rooster", "cast:%d:0")
		if g.View(0).Decision != nil || g.View(1).Decision != nil {
			t.Fatalf("decision %+v", g.View(0).Decision)
		}
	})
}

func TestGiftStatsAndFactionLimit(t *testing.T) {
	g := weddingDuel(t, []string{"son_tinh", "pad", "nine_tusk_elephant"}, "none", 3)
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	for _, a := range g.LegalActions(0) {
		if len(a.ID) > 5 && a.ID[:5] == "cast:" && a.FieldIdx == 0 && handOf(g, 0, "nine_tusk_elephant") == a.HandIdx {
			t.Fatalf("a gift is castable on a Pad: %s", a.ID)
		}
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "son_tinh", "summon:%d:1:attack")
	playHand(t, g, 0, "nine_tusk_elephant", "cast:%d:1")
	u := g.View(0).Me.Field[1]
	if u == nil || u.ATKAura != 2 || u.DEFAura < 2 {
		t.Fatalf("unit %+v, want +2 ATK and +2 DEF from the gift", u)
	}
}

func TestMiNuongGrantsOnlyTheGrooms(t *testing.T) {
	g := weddingDuel(t, []string{"son_tinh", "nine_tusk_elephant", "coconut_boy"}, "hand", 3)
	giftOn(t, g, "nine_tusk_elephant", "son_tinh")
	mustApply(t, g, 0, "choose:hand")
	answerPlace(t, g, 0, 1, engine.StanceAttack)
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")
	playHand(t, g, 0, "coconut_boy", "summon:%d:2:attack")
	v := g.View(0)
	son, bride, other := v.Me.Field[0], v.Me.Field[1], v.Me.Field[2]
	if son.ATKAura != 5 || son.UndyingBonus != 1 {
		t.Errorf("Son Tinh atk_aura %d undying_bonus %d, want 5 (gift 2 + Mi Nuong 3) and 1", son.ATKAura, son.UndyingBonus)
	}
	if bride.ATKAura != 0 || bride.UndyingBonus != 0 || other.ATKAura != 0 || other.UndyingBonus != 0 {
		t.Errorf("Mi Nuong %+v and Coconut Boy %+v get nothing", bride, other)
	}
}

func TestMiNuongNeverSummonedByHand(t *testing.T) {
	g := weddingDuel(t, []string{"nine_tusk_elephant"}, "hand", 3)
	h := handOf(g, 0, "mi_nuong")
	if h < 0 {
		t.Fatal("no Mi Nuong in hand")
	}
	for _, a := range g.LegalActions(0) {
		if a.HandIdx == h && (a.Type == "summon" || a.Type == "set") {
			t.Fatalf("Mi Nuong has a hand summon: %s", a.ID)
		}
	}
}

// CRD-022: Nine-Mane Horse gives its monster one more attack this turn, on any Lạc Hồng monster.
func TestNineManeHorseGrantsExtraAttack(t *testing.T) {
	g := weddingDuel(t, []string{"coconut_boy", "nine_mane_horse"}, "none", 3)
	playHand(t, g, 0, "coconut_boy", "summon:%d:0:attack")
	playHand(t, g, 0, "nine_mane_horse", "cast:%d:0")
	if u := g.View(0).Me.Field[0]; u == nil || u.ExtraAttacks != 1 {
		t.Fatalf("unit %+v, want one extra attack", u)
	}
	if g.View(0).Decision != nil {
		t.Fatal("the horse opened a decision on a monster that is not a groom")
	}
}

// CRD-022: Nine-Spur Rooster draws its owner a card when its monster destroys one in battle.
func TestNineSpurRoosterDrawsOnKill(t *testing.T) {
	g := weddingDuel(t, []string{"coconut_boy", "nine_spur_rooster"}, "none", 3)
	playHand(t, g, 0, "coconut_boy", "summon:%d:0:attack")
	playHand(t, g, 0, "nine_spur_rooster", "cast:%d:0")
	if u := g.View(0).Me.Field[0]; u == nil || !u.EffectImmune {
		t.Fatalf("unit %+v, want effect_immune", u)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "pad", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")
	mustApply(t, g, 0, "to_battle")
	hand := len(g.View(0).Me.Hand)
	evs := mustApply(t, g, 0, "attack:0:0") // 0+2 ATK against a 1/1 Pad
	if g.View(1).Me.Field[0] != nil {
		t.Fatal("the Pad survived")
	}
	if got := len(g.View(0).Me.Hand); got != hand+1 {
		t.Fatalf("hand %d, want %d", got, hand+1)
	}
	if !slices.ContainsFunc(evs, func(e engine.Event) bool {
		return e.Type == engine.EvEffect && e.Detail == cards.TriggerKill && e.Card != nil && e.Card.ID == "nine_spur_rooster"
	}) {
		t.Fatalf("no Tiêu diệt effect event for the rooster: %+v", evs)
	}
}

func TestIronHorseGrantsFlying(t *testing.T) {
	g := weddingDuel(t, []string{"pad", "iron_horse"}, "none", 3)
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	playHand(t, g, 0, "iron_horse", "cast:%d:0")
	u := g.View(0).Me.Field[0]
	if u == nil || u.ATKAura != 2 || !u.FlyingGranted {
		t.Fatalf("unit %+v, want +2 ATK and a granted Bay", u)
	}
	if g.View(0).Decision != nil {
		t.Fatal("Iron Horse opened a decision")
	}
}
