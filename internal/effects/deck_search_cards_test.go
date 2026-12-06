package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-058: the four deck-search monsters and Taishang Laojun's summon search.

var bruiser = engine.Card{ID: "bruiser", Name: "Bruiser", ATK: 9, DEF: 9}

var (
	searchSkip = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
)

// searchDuel starts a game with seat 0 first whose opening hand holds every id in hand and
// whose deck holds three copies of every id in deck (draws before the search cannot empty it).
// Seat 1 plays Bruisers (9/9).
func copiesInHand(g *engine.Game, id string) int { return countID(g.View(0).Me.Hand, id) }

func searchDuel(t *testing.T, hand, deck []string, startHP int) *engine.Game {
	t.Helper()
	_, r := loadReal(t)
	const deckSize = 20
	rules := engine.DefaultRuleset()
	rules.StartHand = 9
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = deckSize, deckSize
	if startHP > 0 {
		rules.StartHP = startHP
	}
	var d0 []engine.Card
	ids := slices.Clone(hand)
	for _, id := range deck {
		ids = append(ids, id, id, id)
	}
	for _, id := range ids {
		if id == "pad" {
			d0 = append(d0, pad)
		} else {
			d0 = append(d0, shipped(t, id)...)
		}
	}
	d0 = append(d0, slices.Repeat([]engine.Card{pad}, deckSize-len(d0))...)
	d1 := slices.Repeat([]engine.Card{bruiser}, deckSize)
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
		if ok {
			return g
		}
	}
	t.Fatalf("no seed with hand %v and deck %v", hand, deck)
	return nil
}

func searchEndTurn(t *testing.T, g *engine.Game, p engine.PlayerID) {
	t.Helper()
	mustApply(t, g, p, "end_turn")
	for legalHas(g, "discard:0") {
		mustApply(t, g, p, "discard:0")
	}
}

// summonWithPad: seat 0 summons a Pad (turn 1), the turns pass, then id is summoned in turn 3
// into slot, sacrificing the Pad.
func summonWithPad(t *testing.T, g *engine.Game, id string, slot int) {
	t.Helper()
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	searchEndTurn(t, g, 0)
	searchEndTurn(t, g, 1)
	h := handOf(g, 0, id)
	mustApply(t, g, 0, fmt.Sprintf("summon:%d:%d:attack:0", h, slot))
}

func wantTakeSkip(card, name, nameEN string) []engine.ChoiceOption {
	return []engine.ChoiceOption{{ID: "card:" + card, Label: "Lấy " + name, LabelEN: "Take " + nameEN, Card: card}, searchSkip}
}

type searcher struct {
	id, target, name, nameEN string
	trigger                  string // destroyed or summoned
}

var searchers = []searcher{
	{"kinh_duong_vuong", "lac_long_quan", "Lạc Long Quân", "Lac Long Quan", "destroyed"},
	{"cao_lo", "divine_crossbow", "Nỏ Thần", "Divine Crossbow", "summoned"},
	{"golden_silver_horn_kings", "purple_gold_gourd", "Bình Hồ Lô", "Purple-Gold Gourd", "summoned"},
}

// open brings the searcher's trigger about: a summon (with a Pad sacrificed for Horn Kings), or
// the Bruiser destroying Kinh Duong Vuong in battle.
func (s searcher) open(t *testing.T, g *engine.Game) {
	t.Helper()
	switch s.id {
	case "kinh_duong_vuong":
		playHand(t, g, 0, s.id, "summon:%d:0:attack")
		searchEndTurn(t, g, 0)
		mustApply(t, g, 1, "summon:0:0:attack")
		mustApply(t, g, 1, "to_battle")
		mustApply(t, g, 1, "attack:0:0")
	case "cao_lo":
		playHand(t, g, 0, s.id, "summon:%d:0:attack")
	default:
		summonWithPad(t, g, s.id, 1)
	}
}

func (s searcher) hand() []string {
	if s.id == "golden_silver_horn_kings" {
		return []string{s.id, "pad"}
	}
	return []string{s.id}
}

func TestDeckSearchersTake(t *testing.T) {
	for _, s := range searchers {
		t.Run(s.id, func(t *testing.T) {
			g := searchDuel(t, s.hand(), []string{s.target}, 0)
			s.open(t, g)
			d := g.View(0).Decision
			if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != s.id || !reflect.DeepEqual(d.Options, wantTakeSkip(s.target, s.name, s.nameEN)) {
				t.Fatalf("decision %+v", d)
			}
			if o := g.View(1).Decision; o == nil || !o.Private || len(o.Options) != 0 {
				t.Fatalf("the opponent's view of the step: %+v", o)
			}
			deck, hand, copies := g.View(0).Me.DeckCount, len(g.View(0).Me.Hand), copiesInHand(g, s.target)
			evs := mustApply(t, g, 0, "choose:card:"+s.target)
			v := g.View(0)
			if v.Decision != nil || copiesInHand(g, s.target) != copies+1 || len(v.Me.Hand) != hand+1 || v.Me.DeckCount != deck-1 {
				t.Fatalf("decision %+v hand %d (was %d) deck %d (was %d), want %s taken", v.Decision, len(v.Me.Hand), hand, v.Me.DeckCount, deck, s.target)
			}
			if !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSearch && e.Card != nil && e.Card.ID == s.target }) {
				t.Fatalf("no search event in %+v", evs)
			}
		})
	}
}

func TestDeckSearchersSkip(t *testing.T) {
	for _, s := range searchers {
		t.Run(s.id, func(t *testing.T) {
			g := searchDuel(t, s.hand(), []string{s.target}, 0)
			s.open(t, g)
			deck, hand, copies := g.View(0).Me.DeckCount, len(g.View(0).Me.Hand), copiesInHand(g, s.target)
			mustApply(t, g, 0, "choose:skip")
			v := g.View(0)
			if v.Decision != nil || copiesInHand(g, s.target) != copies || len(v.Me.Hand) != hand || v.Me.DeckCount != deck {
				t.Fatalf("decision %+v hand %d (was %d) deck %d (was %d), want nothing moved", v.Decision, len(v.Me.Hand), hand, v.Me.DeckCount, deck)
			}
		})
	}
}

// The step always opens: with the card absent from the deck it holds only Bỏ qua, and the
// opponent still sees a private decision with no options.
func TestDeckSearchersAbsentOnlySkip(t *testing.T) {
	for _, s := range searchers {
		t.Run(s.id, func(t *testing.T) {
			g := searchDuel(t, s.hand(), nil, 0)
			s.open(t, g)
			d := g.View(0).Decision
			if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{searchSkip}) {
				t.Fatalf("decision %+v, want a private step holding only skip", d)
			}
			if o := g.View(1).Decision; o == nil || !o.Private || o.Options == nil || len(o.Options) != 0 {
				t.Fatalf("the opponent's view: %+v, want a decision with options []", o)
			}
			mustApply(t, g, 0, "choose:skip")
			if g.View(0).Decision != nil {
				t.Fatal("decision still open after skip")
			}
		})
	}
}

// A lethal battle destroying Kinh Duong Vuong opens nothing: the effect is gated on !over.
func TestKinhDuongVuongLethalBattleOpensNothing(t *testing.T) {
	g := searchDuel(t, []string{"kinh_duong_vuong"}, []string{"lac_long_quan"}, 6)
	searchers[0].open(t, g)
	v := g.View(0)
	if v.Decision != nil || g.View(1).Decision != nil || v.Me.HP > 0 {
		t.Fatalf("decision %+v hp %d, want game over and no step", v.Decision, v.Me.HP)
	}
}

func TestHungKingXVIIIGate(t *testing.T) {
	const act = "activate:field:1"
	offerings := []string{"square_rice_cake", "hung_kings_offering"}

	// No Lễ vật in the deck: not legal.
	g := searchDuel(t, []string{"pad", "hung_king_xviii"}, nil, 0)
	summonWithPad(t, g, "hung_king_xviii", 1)
	if legalHas(g, act) {
		t.Fatal("Hung King XVIII activates with no Lễ vật in the deck")
	}

	// HP 2 (not above 2): not legal. HP 3: legal, and pays 2.
	g = searchDuel(t, []string{"pad", "hung_king_xviii"}, offerings, 2)
	summonWithPad(t, g, "hung_king_xviii", 1)
	if legalHas(g, act) {
		t.Fatal("Hung King XVIII activates at 2 HP")
	}
	g = searchDuel(t, []string{"pad", "hung_king_xviii"}, offerings, 3)
	summonWithPad(t, g, "hung_king_xviii", 1)
	if !legalHas(g, act) {
		t.Fatalf("not activatable at 3 HP: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, act)
	if hp := g.View(0).Me.HP; hp != 1 {
		t.Fatalf("hp %d, want 1", hp)
	}
}

func TestHungKingXVIIIPaysThenPicks(t *testing.T) {
	g := searchDuel(t, []string{"pad", "hung_king_xviii"}, []string{"square_rice_cake", "hung_kings_offering"}, 0)
	summonWithPad(t, g, "hung_king_xviii", 1)
	hp, hand := g.View(0).Me.HP, len(g.View(0).Me.Hand)
	cakes, offerings := copiesInHand(g, "square_rice_cake"), copiesInHand(g, "hung_kings_offering")
	mustApply(t, g, 0, "activate:field:1")
	v := g.View(0)
	if v.Me.HP != hp-2 {
		t.Fatalf("hp %d, want %d (2 paid)", v.Me.HP, hp-2)
	}
	d := v.Decision
	want := []engine.ChoiceOption{
		{ID: "card:hung_kings_offering", Label: "Hung King's Offering", LabelEN: "Hung King's Offering", Card: "hung_kings_offering"},
		{ID: "card:square_rice_cake", Label: "Square Rice Cake", LabelEN: "Square Rice Cake", Card: "square_rice_cake"},
		searchSkip,
	}
	if d == nil || !d.Private || d.Card.ID != "hung_king_xviii" || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	if o := g.View(1).Decision; o == nil || !o.Private || len(o.Options) != 0 {
		t.Fatalf("the opponent's view: %+v", o)
	}
	mustApply(t, g, 0, "choose:card:square_rice_cake")
	v = g.View(0)
	if copiesInHand(g, "square_rice_cake") != cakes+1 || copiesInHand(g, "hung_kings_offering") != offerings || len(v.Me.Hand) != hand+1 || v.Decision != nil {
		t.Fatalf("hand %d (was %d), want only the rice cake taken", len(v.Me.Hand), hand)
	}
	if legalHas(g, "activate:field:1") {
		t.Fatal("Hung King XVIII activates twice in a turn")
	}
}

// Hung King's Offering reads the new card's id: its second branch fires.
func TestHungKingsOfferingSeesHungKingXVIII(t *testing.T) {
	draws := func(king bool) int {
		hand := []string{"pad", "hung_kings_offering"}
		if king {
			hand = []string{"pad", "hung_king_xviii", "hung_kings_offering"}
		}
		g := searchDuel(t, hand, nil, 0)
		if king {
			summonWithPad(t, g, "hung_king_xviii", 1)
		}
		before := len(g.View(0).Me.Hand)
		playHand(t, g, 0, "hung_kings_offering", "cast:%d")
		return len(g.View(0).Me.Hand) - before + 1
	}
	if without, with := draws(false), draws(true); without != 1 || with != 2 {
		t.Fatalf("draws without the king %d, with %d, want 1 and 2", without, with)
	}
}

// Purple-Gold Gourd draws 1 with Golden & Silver Horn Kings on its owner's field (the script
// matches the English name).
func TestPurpleGoldGourdDrawsWithHornKings(t *testing.T) {
	run := func(horn bool) int {
		hand := []string{"pad", "purple_gold_gourd"}
		if horn {
			hand = append(hand, "golden_silver_horn_kings")
		}
		g := searchDuel(t, hand, nil, 0)
		playHand(t, g, 0, "pad", "summon:%d:0:attack")
		playHand(t, g, 0, "purple_gold_gourd", "set:%d")
		searchEndTurn(t, g, 0)
		searchEndTurn(t, g, 1)
		if horn {
			h := handOf(g, 0, "golden_silver_horn_kings")
			mustApply(t, g, 0, fmt.Sprintf("summon:%d:1:attack:0", h))
			mustApply(t, g, 0, "choose:skip") // the summon search step
		}
		searchEndTurn(t, g, 0)
		mustApply(t, g, 1, "summon:0:0:attack")
		mustApply(t, g, 1, "to_battle")
		target := "attack:0:0"
		if horn {
			target = "attack:0:1"
		}
		mustApply(t, g, 1, target)
		if d := g.View(0).Decision; d == nil || d.Window != "trap" {
			t.Fatalf("decision %+v, want the trap window", d)
		}
		before := len(g.View(0).Me.Hand)
		mustApply(t, g, 0, "choose:trap:0")
		return len(g.View(0).Me.Hand) - before
	}
	if without, with := run(false), run(true); without != 0 || with != 1 {
		t.Fatalf("cards drawn without Horn Kings %d, with %d, want 0 and 1", without, with)
	}
}

func TestTaishangLaojunSummonSearch(t *testing.T) {
	for _, take := range []bool{true, false} {
		g := searchDuel(t, []string{"taishang_laojun"}, []string{"alchemy_furnace"}, 0)
		playHand(t, g, 0, "taishang_laojun", "summon:%d:0:attack")
		furnaces := copiesInHand(g, "alchemy_furnace")
		d := g.View(0).Decision
		if d == nil || !d.Private || !reflect.DeepEqual(d.Options, wantTakeSkip("alchemy_furnace", "Lò Luyện Đan", "Alchemy Furnace")) {
			t.Fatalf("decision %+v", d)
		}
		if take {
			mustApply(t, g, 0, "choose:card:alchemy_furnace")
		} else {
			mustApply(t, g, 0, "choose:skip")
		}
		if got := copiesInHand(g, "alchemy_furnace") - furnaces; got != map[bool]int{true: 1, false: 0}[take] || g.View(0).Decision != nil {
			t.Fatalf("take %v: furnace in hand %v decision %+v", take, got, g.View(0).Decision)
		}
	}
	// Absent from the deck: only Bỏ qua.
	g := searchDuel(t, []string{"taishang_laojun"}, nil, 0)
	playHand(t, g, 0, "taishang_laojun", "summon:%d:0:attack")
	if d := g.View(0).Decision; d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{searchSkip}) {
		t.Fatalf("decision %+v, want only skip", d)
	}
}

// After the summon search, Laojun's per_turn still sacrifices and draws (its public pick is
// unchanged: the shared choice hooks branch on the trigger).
func TestTaishangLaojunPerTurnAfterSummonSearch(t *testing.T) {
	g := searchDuel(t, []string{"taishang_laojun", "pad"}, []string{"alchemy_furnace"}, 0)
	playHand(t, g, 0, "pad", "summon:%d:0:attack")
	searchEndTurn(t, g, 0)
	searchEndTurn(t, g, 1)
	playHand(t, g, 0, "taishang_laojun", "summon:%d:1:attack")
	mustApply(t, g, 0, "choose:skip")
	hand := len(g.View(0).Me.Hand)
	mustApply(t, g, 0, "activate:field:1")
	d := g.View(0).Decision
	if d == nil || d.Private || !slices.Equal(optionIDs(g, 0), []string{"slot:0", "skip"}) {
		t.Fatalf("decision %+v, want the public sacrifice pick", d)
	}
	mustApply(t, g, 0, "choose:slot:0")
	if v := g.View(0); len(v.Me.Hand) != hand+2 || v.Me.Field[0] != nil {
		t.Fatalf("hand %d (was %d) slot 0 %+v, want 2 drawn and the pad gone", len(v.Me.Hand), hand, v.Me.Field[0])
	}
}
