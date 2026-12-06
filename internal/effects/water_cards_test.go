package effects

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// RUL-020: Thủy Tinh, Sơn Tinh, Sóng Thần, Văn Lang and Lạc Hầu through the real scripts and the real engine.

// weak0 is a 1/0 unit: any Mực nước above 0 recalls it. weak1 has DEF 1.
var (
	weak0 = engine.Card{ID: "weak0", Name: "Weak Zero", ATK: 1, DEF: 0}
	weak1 = engine.Card{ID: "weak1", Name: "Weak One", ATK: 1, DEF: 1}
)

// waterDuel searches seeds for a five-slot game, seat 0 first, holding d0 against seat 1's d1, in
// which every move applies and the opening hand holds need.
func waterDuel(t *testing.T, r *Runner, d0, d1 []engine.Card, moves func(p *play)) *engine.Game {
	t.Helper()
	rules := engine.DefaultRuleset()
	rules.StartHand = 5
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	rules.MaxHand = 10
	rules.MaxField = 5
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, d1}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		moves(p)
		if p.err == nil {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

func waterDeck(pool map[string]engine.Card, ids ...string) []engine.Card {
	var d []engine.Card
	for _, id := range ids {
		d = append(d, free(pool, id))
	}
	return fill(d, ogre, 10)
}

func fieldCardIDs(g *engine.Game, seat engine.PlayerID) []string {
	var out []string
	for _, u := range g.View(seat).Me.Field {
		if u == nil {
			out = append(out, "-")
		} else {
			out = append(out, u.Card.ID)
		}
	}
	return out
}

func TestWaterCardsData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	type want struct {
		no             int
		nameVI, rarity string
		atk, def       int
		spell, script  string
		triggers       []string
		taunt, immune  bool
		sacrifice      int
		textVI, textEN string
	}
	wants := map[string]want{
		"thuy_tinh": {18, "Thủy Tinh", "epic", 6, 3, "", "thuy_tinh.lua", []string{"turn_start"}, false, true, 1,
			"Nâng Mực nước 1. Không bị Mực nước Thu hồi.", "Raise the Water Level by 1. Is never Recalled by the Water Level."},
		"son_tinh": {19, "Sơn Tinh", "epic", 3, 7, "", "son_tinh.lua", []string{"per_turn", "on_field"}, true, false, 0,
			"Hạ Mực nước 1.", "Lower the Water Level by 1."},
		"tsunami": {20, "Sóng Thần", "epic", 0, 0, "instant", "tsunami.lua", []string{"cast"}, false, false, 0,
			"Nâng Mực nước 2. Khi Mực nước dâng, mọi quái có DEF thấp hơn Mực nước bị Thu hồi.", "Raise the Water Level by 2. When the Water Level rises, every monster with DEF lower than the Water Level is Recalled."},
		"van_lang": {21, "Văn Lang", "epic", 0, 0, "environment", "van_lang.lua", []string{"per_turn"}, false, false, 0,
			"Nâng hoặc hạ Mực nước 1.", "Raise or lower the Water Level by 1."},
		"lac_hau": {22, "Lạc Hầu", "common", 1, 2, "", "lac_hau.lua", []string{"summoned"}, false, false, 0,
			"Nâng hoặc hạ Mực nước 1.", "Raise or lower the Water Level by 1."},
	}
	for id, w := range wants {
		c, m := pool[id], meta[id]
		if m.Series.Code != "MYT" || m.No != w.no || m.NameVI != w.nameVI || m.Rarity != w.rarity || c.Faction != "lac_hong" ||
			c.ATK != w.atk || c.DEF != w.def || c.Spell != w.spell || c.Taunt != w.taunt || c.WaterImmune != w.immune ||
			c.Cost != (engine.Cost{Sacrifice: w.sacrifice}) || m.Effects.Script != w.script || !r.Handles(id) {
			t.Errorf("%s: card %+v meta %+v", id, c, m)
			continue
		}
		var triggers []string
		for _, e := range c.Effects {
			triggers = append(triggers, e.Trigger)
		}
		if !slices.Equal(triggers, w.triggers) || m.Loc.Effects[0].VI != w.textVI || m.Loc.Effects[0].EN != w.textEN {
			t.Errorf("%s: triggers %v loc %+v", id, triggers, m.Loc.Effects)
		}
		var styles []string
		for _, p := range m.Printings {
			styles = append(styles, p.Style)
			if p.Image != id+".webp" {
				t.Errorf("%s printing %s image %q", id, p.Style, p.Image)
			}
		}
		if !slices.Equal(styles, []string{"normal", "foil"}) {
			t.Errorf("%s printings %v", id, styles)
		}
	}
	if v := pool["van_lang"]; v.Environment.ATK != 1 || v.Environment.Faction != "lac_hong" {
		t.Errorf("Van Lang aura %+v", v.Environment)
	}
}

func TestTsunamiGate(t *testing.T) {
	pool, r := loadReal(t)
	for level, want := range map[int]bool{0: true, 3: true, 4: true, 5: false} {
		if got := r.CanCast(&recAPI{waterLevel: level}, 0, pool["tsunami"]); got != want {
			t.Errorf("level %d: castable %v, want %v", level, got, want)
		}
	}
	api := &recAPI{waterLevel: 4}
	r.OnCast(api, 0, pool["tsunami"])
	if !reflect.DeepEqual(api.waterCalls, []string{"raise:2"}) {
		t.Fatalf("calls %v", api.waterCalls)
	}
}

// TestTsunamiRecallsBothFields: the cast raises to 2, so the units with DEF below 2 go home on
// both sides; DEF 2 and up stay.
func TestTsunamiRecallsBothFields(t *testing.T) {
	pool, r := loadReal(t)
	d0 := append([]engine.Card{weak1, weak1}, waterDeck(pool, "tsunami")...)
	g := waterDuel(t, r, d0, cardsOf(weak0, len(d0)), func(p *play) {
		needHand(p, "weak1", "tsunami")
		p.summon(0, "weak1", 0)
		p.do(0, "end_turn")
		p.summon(1, "weak0", 0)
		p.do(1, "end_turn")
		p.cast(0, "tsunami")
	})
	if got := g.View(0).WaterLevel; got != 2 || g.View(1).WaterLevel != 2 {
		t.Fatalf("water %d / %d", got, g.View(1).WaterLevel)
	}
	if got := fieldCardIDs(g, 0)[0]; got != "-" {
		t.Fatalf("own weak1 stayed: %v", fieldCardIDs(g, 0))
	}
	if got := fieldCardIDs(g, 1)[0]; got != "-" {
		t.Fatalf("opponent weak0 stayed: %v", fieldCardIDs(g, 1))
	}
}

// TestThuyTinhRisesAtTurnStartAndStaysAbove: Đầu lượt raises 1 each own turn start; Thủy Tinh
// (DEF 3) is never recalled, while the opponent's DEF 0 monster goes home at the first rise.
func TestThuyTinhRisesAtTurnStartAndStaysAbove(t *testing.T) {
	pool, r := loadReal(t)
	g := waterDuel(t, r, waterDeck(pool, "thuy_tinh"), fill(nil, weak0, 10), func(p *play) {
		needHand(p, "thuy_tinh")
		p.summon(0, "thuy_tinh", 0)
		p.do(0, "end_turn")
		p.summon(1, "weak0", 0)
		p.do(1, "end_turn") // turn 3: seat 0's turn start raises the water
	})
	if got := g.View(0).WaterLevel; got != 1 {
		t.Fatalf("water %d, want 1", got)
	}
	if got := fieldCardIDs(g, 1)[0]; got != "-" {
		t.Fatalf("opponent field %v: weak0 should be home", fieldCardIDs(g, 1))
	}
	if got := fieldCardIDs(g, 0)[0]; got != "thuy_tinh" {
		t.Fatalf("own field %v", fieldCardIDs(g, 0))
	}
	// The water recedes on the opponent's turn, so Thủy Tinh alone only holds the level at 1
	// (owner decision 2026-12-01); it never leaves the field.
	for i := 0; i < 4; i++ {
		mustApply(t, g, 0, "end_turn")
		mustApply(t, g, 1, "end_turn")
	}
	if got := g.View(0).WaterLevel; got != 1 || fieldCardIDs(g, 0)[0] != "thuy_tinh" {
		t.Fatalf("water %d field %v", got, fieldCardIDs(g, 0))
	}
}

func TestSonTinhLowersWaterAndGainsDEF(t *testing.T) {
	pool, r := loadReal(t)
	g := waterDuel(t, r, waterDeck(pool, "son_tinh", "tsunami"), cardsOf(ogre, 10), func(p *play) {
		needHand(p, "son_tinh", "tsunami")
		p.summon(0, "son_tinh", 0)
		p.cast(0, "tsunami")
	})
	son := g.View(0).Me.Field[0]
	if g.View(0).WaterLevel != 2 || son == nil || son.DEFAura != 2 || son.Card.DEF != 7 {
		t.Fatalf("water %d unit %+v", g.View(0).WaterLevel, son)
	}
	mustApply(t, g, 0, "activate:field:0")
	son = g.View(0).Me.Field[0]
	if g.View(0).WaterLevel != 1 || son.DEFAura != 1 {
		t.Fatalf("after the lower: water %d aura %d", g.View(0).WaterLevel, son.DEFAura)
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("a second activation in the same turn is legal")
	}
}

func TestSonTinhGateNeedsWater(t *testing.T) {
	pool, r := loadReal(t)
	if r.CanActivate(&recAPI{waterLevel: 0}, 0, pool["son_tinh"]) {
		t.Fatal("activation open at level 0")
	}
	if !r.CanActivate(&recAPI{waterLevel: 1}, 0, pool["son_tinh"]) {
		t.Fatal("activation closed at level 1")
	}
	api := &recAPI{waterLevel: 3}
	if got := r.OnField(api, 0, pool["son_tinh"]); got.SelfDEF != 3 || got.Self != 0 || got.Others != 0 {
		t.Fatalf("on_field %+v", got)
	}
	r.OnActivate(api, 0, pool["son_tinh"], cards.TriggerPerTurn)
	if !reflect.DeepEqual(api.waterCalls, []string{"lower:1"}) {
		t.Fatalf("calls %v", api.waterCalls)
	}
}

// Rising Mountain cancels an attack on the card with this id (RUL-020 ships it).
func TestSonTinhIDMatchesRisingMountain(t *testing.T) {
	pool, _ := loadReal(t)
	if _, ok := pool["son_tinh"]; !ok {
		t.Fatal("no son_tinh card")
	}
	if got := pool["son_tinh"].Name; got != "Son Tinh" {
		t.Fatalf("name %q", got)
	}
}

// waterOptions is what Văn Lang and Lạc Hầu offer, by level: only the legal moves.
func TestRaiseOrLowerOptions(t *testing.T) {
	pool, r := loadReal(t)
	raise := engine.ChoiceOption{ID: "raise", Label: "Nâng Mực nước 1", LabelEN: "Raise the Water Level by 1"}
	lower := engine.ChoiceOption{ID: "lower", Label: "Hạ Mực nước 1", LabelEN: "Lower the Water Level by 1"}
	for _, tc := range []struct {
		id, trigger string
		level       int
		want        []engine.ChoiceOption
	}{
		{"van_lang", cards.TriggerPerTurn, 0, []engine.ChoiceOption{raise}},
		{"van_lang", cards.TriggerPerTurn, 3, []engine.ChoiceOption{raise, lower}},
		{"van_lang", cards.TriggerPerTurn, 5, []engine.ChoiceOption{lower}},
		{"lac_hau", cards.TriggerSummoned, 0, []engine.ChoiceOption{raise}},
		{"lac_hau", cards.TriggerSummoned, 4, []engine.ChoiceOption{raise, lower}},
		{"lac_hau", cards.TriggerSummoned, 5, []engine.ChoiceOption{lower}},
	} {
		got := r.ChoiceOptions(&recAPI{waterLevel: tc.level}, 0, pool[tc.id], tc.trigger)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s at %d: options %+v, want %+v", tc.id, tc.level, got, tc.want)
		}
		for _, id := range []string{"raise", "lower"} {
			api := &recAPI{waterLevel: tc.level}
			r.OnChoice(api, 0, pool[tc.id], tc.trigger, id)
			want := []string{map[string]string{"raise": "raise:1", "lower": "lower:1"}[id]}
			if !reflect.DeepEqual(api.waterCalls, want) {
				t.Errorf("%s choose %s: calls %v", tc.id, id, api.waterCalls)
			}
		}
	}
}

func TestVanLangActivationRaisesPublicly(t *testing.T) {
	pool, r := loadReal(t)
	g := waterDuel(t, r, waterDeck(pool, "van_lang"), cardsOf(ogre, 10), func(p *play) {
		needHand(p, "van_lang")
		p.cast(0, "van_lang")
	})
	mustApply(t, g, 0, "activate:env")
	d := g.View(0).Decision
	if d == nil || d.Private || d.Card.ID != "van_lang" || len(d.Options) != 1 || d.Options[0].ID != "raise" {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:raise")
	if g.View(0).WaterLevel != 1 || g.View(1).WaterLevel != 1 {
		t.Fatalf("water %d", g.View(0).WaterLevel)
	}
}

func TestLacHauSummonOffersTheMove(t *testing.T) {
	pool, r := loadReal(t)
	g := waterDuel(t, r, waterDeck(pool, "lac_hau"), cardsOf(ogre, 10), func(p *play) {
		needHand(p, "lac_hau")
		p.summon(0, "lac_hau", 0)
	})
	d := g.View(0).Decision
	if d == nil || d.Private || d.Card.ID != "lac_hau" || len(d.Options) != 1 || d.Options[0].ID != "raise" {
		t.Fatalf("decision %+v", d)
	}
	mustApply(t, g, 0, "choose:raise")
	if g.View(0).WaterLevel != 1 {
		t.Fatalf("water %d", g.View(0).WaterLevel)
	}
}
