package effects

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// readyFactionData is the spec table of the eight ready faction cards (EFX-032..035), copied
// verbatim: a change to a card's data must change this table on purpose.
var readyFactionData = []struct {
	id, name, nameVI, rarity, faction, trigger, text string
	no, atk, def                                     int
}{
	{"dragon_matriarch", "Dragon Matriarch", "Rồng Mẹ", "epic", "dragon", "per_turn", "Special Summon 1 Dragon Egg from your hand or deck in defense stance.", 4, 6, 7},
	{"fire_dragonkin", "Fire Dragonkin", "Hoả Long Nhân", "common", "dragon", "kill", "deal 2 damage to the opponent.", 5, 5, 2},
	{"goblin_elder", "Goblin Elder", "Goblin Già Làng", "rare", "goblin", "per_turn", "sacrifice 1 of your other Goblin monsters, draw 1 card.", 17, 2, 4},
	{"forest_cleric", "Forest Cleric", "Tu Sĩ Rừng", "common", "forest", "per_turn", "heal 2 HP.", 33, 2, 3},
	{"thornbush", "Thornbush", "Bụi Gai", "common", "forest", "destroyed", "the opponent loses 2 HP.", 34, 0, 5},
	{"forest_rain", "Forest Rain", "Mưa Rừng", "common", "forest", "cast", "Heal 4 HP.", 35, 0, 0},
	{"knights_page", "Knight's Page", "Thị Đồng", "common", "knight", "destroyed", "Special Summon 1 Squire from your deck.", 45, 2, 2},
	{"cavalier", "Cavalier", "Kỵ Binh", "rare", "knight", "attack", "the attacked monster gets −3 DEF for that battle.", 46, 5, 3},
}

// TestReadyFactionTextMatchesData is the anti-drift guard for the eight cards' data.
func TestReadyFactionTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	for _, want := range readyFactionData {
		c, ok := pool[want.id]
		if !ok {
			t.Fatalf("%s missing from the pool", want.id)
		}
		m := meta[want.id]
		if c.Name != want.name || m.NameVI != want.nameVI || m.No != want.no || m.Rarity != want.rarity || c.Faction != want.faction {
			t.Errorf("%s: name %q vi %q no %d rarity %q faction %q", want.id, c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
		}
		if c.ATK != want.atk || c.DEF != want.def {
			t.Errorf("%s: stats %d/%d, want %d/%d", want.id, c.ATK, c.DEF, want.atk, want.def)
		}
		if !slices.Equal(c.Effects, []engine.Effect{{Trigger: want.trigger, Text: want.text, Draws: want.id == "goblin_elder"}}) || !r.Handles(want.id) {
			t.Errorf("%s: effects %+v handled %v", want.id, c.Effects, r.Handles(want.id))
		}
		img := want.id + ".webp"
		// A spell also has a fullart printing of the same image (2026-11-28, every spell and trap).
		wantPrintings := []cards.Printing{{Style: "normal", Image: img}, {Style: "foil", Image: img}}
		if c.IsSpell() {
			wantPrintings = append(wantPrintings, cards.Printing{Style: "fullart", Image: img})
		}
		if !slices.Equal(m.Printings, wantPrintings) {
			t.Errorf("%s: printings %+v, want %+v", want.id, m.Printings, wantPrintings)
		}
		wantCost := engine.Cost{}
		if want.id == "dragon_matriarch" {
			wantCost = engine.Cost{Sacrifice: 1}
		}
		if c.Cost != wantCost {
			t.Errorf("%s: cost %+v, want %+v", want.id, c.Cost, wantCost)
		}
	}
	rain := pool["forest_rain"]
	if rain.Type != engine.CardTypeSpell || rain.Spell != engine.SpellInstant {
		t.Errorf("forest_rain is %q/%q, want an instant spell", rain.Type, rain.Spell)
	}
}

// ---- Dragon Matriarch ----

func TestDragonMatriarchOptions(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["dragon_matriarch"]
	api := &recAPI{private: true, free: []int{0, 2}, has: map[string]bool{"hand:dragon_egg": true, "deck:dragon_egg": true}}
	got := r.ChoiceOptions(api, 0, card, "per_turn")
	// WEB-023: the step picks only the source; the engine asks for the slot afterwards.
	want := []engine.ChoiceOption{{ID: "hand", Label: "Từ tay", LabelEN: "From hand"}, {ID: "deck", Label: "Từ deck", LabelEN: "From deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	// Only the zone that holds an Egg is offered; with none anywhere the step is just Bỏ qua.
	api.has = map[string]bool{"deck:dragon_egg": true}
	got = r.ChoiceOptions(api, 0, card, "per_turn")
	if len(got) != 2 || got[0].ID != "deck" || got[1].ID != "skip" {
		t.Fatalf("deck-only options %+v", got)
	}
	api.has = nil
	got = r.ChoiceOptions(api, 0, card, "per_turn")
	if !reflect.DeepEqual(got, []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}) {
		t.Fatalf("no-egg options %+v, want only skip", got)
	}
	// A slot filled since the offer was queued drops the offer.
	api.free = nil
	if got := r.ChoiceOptions(api, 0, card, "per_turn"); len(got) != 0 {
		t.Fatalf("options %+v with no free slot, want none", got)
	}
}

func TestDragonMatriarchOfferAndChoice(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	card := pool["dragon_matriarch"]
	api := &recAPI{free: []int{1}}
	r.OnActivate(api, 0, card, "per_turn")
	if len(api.offered) != 1 || !api.offered[0].private {
		t.Fatalf("offers %+v, want one private step", api.offered)
	}
	api = &recAPI{}
	r.OnActivate(api, 0, card, "per_turn")
	if api.offers != 0 {
		t.Fatalf("offers %d on a full field, want none", api.offers)
	}
	api = &recAPI{}
	r.OnChoice(api, 0, card, "per_turn", "deck")
	r.OnChoice(api, 0, card, "per_turn", "hand")
	r.OnChoice(api, 0, card, "per_turn", "skip")
	if want := []string{"card:deck:dragon_egg:defense", "card:hand:dragon_egg:defense"}; !slices.Equal(api.placed, want) {
		t.Fatalf("placed %v, want %v", api.placed, want)
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// matriarchGame: seat 0 holds a Matriarch (summoned without its Hiến tế, as the other card
// tests do) and Dragon Eggs in hand and deck; the game stops in seat 0's Main 1 of turn 3.
func matriarchGame(t *testing.T, r *Runner, pool map[string]engine.Card) *engine.Game {
	t.Helper()
	matriarch := pool["dragon_matriarch"]
	matriarch.Cost = engine.Cost{}
	d0 := append([]engine.Card{matriarch}, cardsOf(pool["dragon_egg"], 9)...)
	return elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "dragon_matriarch", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
	}, always)
}

func TestDragonMatriarchSummonsEggInDefense(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := matriarchGame(t, r, pool)
	if !legalHas(g, "activate:field:0") {
		t.Fatal("activation not legal")
	}
	mustApply(t, g, 0, "activate:field:0")
	d := g.View(0).Decision
	if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "dragon_matriarch" {
		t.Fatalf("decision %+v, want the owner's private step", d)
	}
	ids := make([]string, len(d.Options))
	for i, o := range d.Options {
		ids[i] = o.ID
	}
	if !slices.Contains(ids, "hand") || !slices.Contains(ids, "deck") || ids[len(ids)-1] != "skip" {
		t.Fatalf("option ids %v", ids)
	}
	if opp := g.View(1).Decision; opp == nil || len(opp.Options) != 0 {
		t.Fatalf("the opponent sees %+v, want no options", opp)
	}
	deckBefore := g.View(0).Me.DeckCount
	evs := mustApply(t, g, 0, "choose:deck")
	// The engine asks for the slot (1 and 2 free); the stance is fixed in defense, so no stance step.
	if d := g.View(0).Decision; d == nil || d.Window != "place" || hasOption(d, "attack") {
		t.Fatalf("placement %+v", d)
	}
	evs = append(evs, answerPlace(t, g, 0, 1, engine.StanceDefense)...)
	v := g.View(0)
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "dragon_egg" || u.Stance != engine.StanceDefense || v.Me.DeckCount != deckBefore-1 {
		t.Fatalf("slot 1 %+v, deck %d -> %d", v.Me.Field[1], deckBefore, v.Me.DeckCount)
	}
	if si := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSummon }); si < 0 || evs[si].From != "deck" {
		t.Fatalf("events %v, want a summon from the deck", eventTypes(evs))
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// ---- Fire Dragonkin ----

func TestFireDragonkinDamages2OnKill(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnKill(api, 0, pool["fire_dragonkin"])
	if !slices.Equal(api.damaged, []int{2}) {
		t.Fatalf("damaged %v, want [2]", api.damaged)
	}
	// In a real battle: the Dragonkin destroys a defender and the opponent also loses 2 to the effect.
	weak := engine.Card{ID: "weak", Name: "Weak", ATK: 1, DEF: 1}
	g := elfGame(t, r, cardsOf(pool["fire_dragonkin"], 10), cardsOf(weak, 10), 30, func(p *play) {
		p.summon(0, "fire_dragonkin", 0)
		p.do(0, "end_turn")
		p.do(1, "summon:0:0:defense")
		p.do(1, "end_turn")
	}, always)
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	var dealt int
	for _, e := range evs {
		if e.Type == engine.EvDamage && e.Card != nil && e.Card.ID == "fire_dragonkin" {
			dealt += e.Amount
		}
	}
	if dealt != 2 || g.View(0).Opponent.Field[0] != nil {
		t.Fatalf("effect damage %d, defender left %v, events %v", dealt, g.View(0).Opponent.Field[0] != nil, eventTypes(evs))
	}
}

// ---- Goblin Elder ----

func TestGoblinElderGate(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["goblin_elder"]
	elder := engine.FieldUnit{Slot: 1, ID: "goblin_elder", Name: "Goblin Elder", DEF: 4, Faction: "goblin"}
	cases := map[string]struct {
		field []engine.FieldUnit
		want  bool
	}{
		"alone":                 {[]engine.FieldUnit{elder}, false},
		"with a token":          {[]engine.FieldUnit{{Slot: 0, ID: "slime_token", Name: "Baby Slime", DEF: 1}, elder}, false},
		"with a no-faction":     {[]engine.FieldUnit{{Slot: 0, ID: "slime", Name: "Slime", DEF: 2}, elder}, false},
		"with another faction":  {[]engine.FieldUnit{{Slot: 0, ID: "treant", Name: "Treant", DEF: 4, Faction: "forest"}, elder}, false},
		"with another goblin":   {[]engine.FieldUnit{{Slot: 0, ID: "goblin_scout", Name: "Goblin Scout", DEF: 1, Faction: "goblin"}, elder}, true},
		"with two goblins":      {[]engine.FieldUnit{{Slot: 0, ID: "goblin_scout", Name: "Goblin Scout", Faction: "goblin"}, elder, {Slot: 2, ID: "goblin_king", Name: "Goblin King", Faction: "goblin"}}, true},
		"goblin beside a token": {[]engine.FieldUnit{{Slot: 0, ID: "slime_token", Name: "Baby Slime"}, elder, {Slot: 2, ID: "goblin_scout", Name: "Goblin Scout", Faction: "goblin"}}, true},
	}
	for name, tc := range cases {
		if got := r.CanActivate(&recAPI{ownField: tc.field}, 0, card); got != tc.want {
			t.Errorf("%s: gate %v, want %v", name, got, tc.want)
		}
	}
}

func TestGoblinElderOptionsListOnlyOtherGoblins(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{selfSlot: 1, ownField: []engine.FieldUnit{
		{Slot: 0, ID: "goblin_scout", Name: "Goblin Scout", DEF: 1, Faction: "goblin"},
		{Slot: 1, ID: "goblin_elder", Name: "Goblin Elder", DEF: 4, Faction: "goblin"},
		{Slot: 2, ID: "slime_token", Name: "Baby Slime", DEF: 1},
	}}
	got := r.ChoiceOptions(api, 0, pool["goblin_elder"], "per_turn")
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Goblin Scout", LabelEN: "Goblin Scout", Card: "goblin_scout"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	api.ownField = api.ownField[1:2]
	if got := r.ChoiceOptions(api, 0, pool["goblin_elder"], "per_turn"); len(got) != 0 {
		t.Fatalf("options %+v with no other goblin, want none", got)
	}
}

func TestGoblinElderSacrificesThenDraws(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	api := &recAPI{}
	r.OnChoice(api, 1, pool["goblin_elder"], "per_turn", "slot:0")
	if !slices.Equal(api.slotSacrificed, []int{0}) || !reflect.DeepEqual(api.calls, [][2]int{{1, 1}}) {
		t.Fatalf("sacrificed %v draws %v, want slot 0 then one card for the owner", api.slotSacrificed, api.calls)
	}
	api = &recAPI{}
	r.OnChoice(api, 0, pool["goblin_elder"], "per_turn", "skip")
	if len(api.slotSacrificed) != 0 || len(api.calls) != 0 || l.text() != "" {
		t.Fatalf("skip did something: %v %v log %q", api.slotSacrificed, api.calls, l.text())
	}
}

func TestGoblinElderInGame(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	scout := pool["goblin_scout"]
	d0 := []engine.Card{scout, pool["goblin_elder"]}
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "goblin_scout", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "goblin_elder", 1)
	}, always)
	mustApply(t, g, 0, "activate:field:1")
	d := g.View(0).Decision
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Goblin Scout", LabelEN: "Goblin Scout", Card: "goblin_scout"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, want) {
		t.Fatalf("decision %+v", d)
	}
	handBefore := len(g.View(0).Me.Hand)
	mustApply(t, g, 0, "choose:slot:0")
	v := g.View(0)
	// One card from the Elder, one from the sacrificed Scout's own Xuống mộ.
	if v.Me.Field[0] != nil || v.Me.Field[1] == nil || len(v.Me.Discard) != 1 || len(v.Me.Hand) != handBefore+2 || l.text() != "" {
		t.Fatalf("field %v/%v discard %d hand %d -> %d log %q", v.Me.Field[0] != nil, v.Me.Field[1] != nil, len(v.Me.Discard), handBefore, len(v.Me.Hand), l.text())
	}
}

// ---- Forest Cleric ----

func TestForestClericGateAndHeal(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["forest_cleric"]
	if r.CanActivate(&recAPI{hp: 30, maxHP: 30}, 0, card) {
		t.Fatal("gate true at full HP")
	}
	if !r.CanActivate(&recAPI{hp: 29, maxHP: 30}, 0, card) {
		t.Fatal("gate false with 1 HP missing")
	}
	api := &recAPI{}
	r.OnActivate(api, 0, card, "per_turn")
	if !slices.Equal(api.healed, []int{2}) || api.offers != 0 {
		t.Fatalf("healed %v offers %d, want [2] and no decision", api.healed, api.offers)
	}
}

func TestForestClericHealsInGame(t *testing.T) {
	pool, r := loadReal(t)
	g := healGame(t, r, []engine.Card{payer("payer", 1, 5), pool["forest_cleric"]}, afterPayer("payer", "forest_cleric"))
	if hpOf(g) != 25 {
		t.Fatalf("hp %d before, want 25", hpOf(g))
	}
	evs := mustApply(t, g, 0, "activate:field:1")
	if n, ok := healAmount(evs); !ok || n != 2 || hpOf(g) != 27 || g.View(0).Decision != nil {
		t.Fatalf("heal %d (%v), hp %d, decision %+v", n, ok, hpOf(g), g.View(0).Decision)
	}
	if g.View(0).Me.Field[1] == nil {
		t.Fatal("the Cleric left the field")
	}
	full := healGame(t, r, []engine.Card{pool["forest_cleric"]}, func(p *play) { p.summon(0, "forest_cleric", 0) })
	if legalHas(full, "activate:field:0") {
		t.Fatal("activation listed at full HP")
	}
}

// ---- Thornbush ----

func TestThornbushDamages2WhenDestroyed(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnDestroyed(api, 0, pool["thornbush"])
	if !slices.Equal(api.damaged, []int{2}) {
		t.Fatalf("damaged %v, want [2]", api.damaged)
	}
	g := elfGame(t, r, cardsOf(pool["thornbush"], 10), cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "thornbush", 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
	}, always)
	hp1 := g.View(1).Me.HP
	evs := mustApply(t, g, 1, "attack:0:0")
	var dealt int
	for _, e := range evs {
		if e.Type == engine.EvDamage && e.Card != nil && e.Card.ID == "thornbush" {
			dealt += e.Amount
		}
	}
	if dealt != 2 || g.View(1).Me.HP != hp1-2 || g.View(1).Opponent.Field[0] != nil {
		t.Fatalf("effect damage %d, attacker hp %d -> %d, thornbush left %v", dealt, hp1, g.View(1).Me.HP, g.View(1).Opponent.Field[0] != nil)
	}
}

// ---- Forest Rain ----

func TestForestRainGate(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["forest_rain"]
	if r.CanCast(&recAPI{hp: 30, maxHP: 30}, 0, card) {
		t.Fatal("castable at full HP")
	}
	if !r.CanCast(&recAPI{hp: 29, maxHP: 30}, 0, card) {
		t.Fatal("not castable with 1 HP missing")
	}
	api := &recAPI{}
	r.OnCast(api, 0, card)
	if !slices.Equal(api.healed, []int{4}) {
		t.Fatalf("healed %v, want [4]", api.healed)
	}
}

func TestForestRainCastsAndHeals(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := []engine.Card{payer("payer", 1, 5), pool["forest_rain"]}
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) { p.summon(0, "payer", 0) },
		func(g *engine.Game) bool { return handIndex(g, "forest_rain") >= 0 })
	if hpOf(g) != 25 {
		t.Fatalf("hp %d, want 25", hpOf(g))
	}
	cast := fmt.Sprintf("cast:%d", handIndex(g, "forest_rain"))
	evs := mustApply(t, g, 0, cast)
	v := g.View(0)
	if n, ok := healAmount(evs); !ok || n != 4 || v.Me.HP != 29 || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != "forest_rain" || l.text() != "" {
		t.Fatalf("heal %d (%v) hp %d discard %+v log %q", n, ok, v.Me.HP, v.Me.Discard, l.text())
	}
	// At full HP the cast is not offered.
	full := elfGame(t, r, append([]engine.Card{pool["forest_rain"]}, cardsOf(ogre, 9)...), cardsOf(brute, 10), 30, func(p *play) {},
		func(g *engine.Game) bool { return handIndex(g, "forest_rain") >= 0 })
	if legalHasPrefix(full, "cast:") {
		t.Fatal("cast listed at full HP")
	}
}

// ---- Knight's Page ----

func TestKnightsPageOptions(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["knights_page"]
	api := &recAPI{private: true, free: []int{0, 2}, has: map[string]bool{"deck:squire": true}}
	got := r.ChoiceOptions(api, 0, card, "destroyed")
	// WEB-023: one summon / skip step; the engine asks for the slot and the stance.
	want := []engine.ChoiceOption{{ID: "summon", Label: "Triệu hồi Squire từ deck", LabelEN: "Summon Squire from deck"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	api.has = nil
	if got := r.ChoiceOptions(api, 0, card, "destroyed"); !reflect.DeepEqual(got, []engine.ChoiceOption{{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}) {
		t.Fatalf("no-squire options %+v, want only skip", got)
	}
	api.free = nil
	if got := r.ChoiceOptions(api, 0, card, "destroyed"); len(got) != 0 {
		t.Fatalf("options %+v with no free slot, want none", got)
	}
	api = &recAPI{free: []int{1}}
	r.OnDestroyed(api, 0, card)
	if len(api.offered) != 1 || !api.offered[0].private {
		t.Fatalf("offers %+v, want one private step", api.offered)
	}
	api = &recAPI{}
	r.OnDestroyed(api, 0, card)
	if api.offers != 0 {
		t.Fatalf("offers %d on a full field", api.offers)
	}
	api = &recAPI{}
	r.OnChoice(api, 0, card, "destroyed", "summon")
	r.OnChoice(api, 0, card, "destroyed", "skip")
	if !slices.Equal(api.placed, []string{"card:deck:squire:"}) {
		t.Fatalf("placed %v", api.placed)
	}
}

func TestKnightsPageSummonsSquireFromDeck(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := []engine.Card{pool["knights_page"], pool["squire"]}
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "knights_page", 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
	}, func(g *engine.Game) bool { return handIndex(g, "squire") < 0 }) // the one Squire is in the deck
	d := g.View(0).Decision
	if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "knights_page" || len(d.Options) != 2 {
		t.Fatalf("decision %+v", d)
	}
	if opp := g.View(1).Decision; opp == nil || len(opp.Options) != 0 {
		t.Fatalf("the opponent sees %+v, want no options", opp)
	}
	evs := mustApply(t, g, 0, "choose:summon")
	evs = append(evs, answerPlace(t, g, 0, 0, engine.StanceDefense)...)
	v := g.View(0)
	if u := v.Me.Field[0]; u == nil || u.Card.ID != "squire" || u.Stance != engine.StanceDefense || l.text() != "" {
		t.Fatalf("slot 0 %+v log %q", v.Me.Field[0], l.text())
	}
	if si := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSummon }); si < 0 || evs[si].From != "deck" {
		t.Fatalf("events %v, want a summon from the deck", eventTypes(evs))
	}
}

// ---- Cavalier ----

func TestCavalierBreaksDefenseWall(t *testing.T) {
	pool, r := loadReal(t)
	g := elfGame(t, r, cardsOf(pool["cavalier"], 10), cardsOf(ogre, 10), 30, func(p *play) {
		p.summon(0, "cavalier", 0)
		p.do(0, "end_turn")
		p.do(1, "summon:0:0:defense")
		p.do(1, "end_turn")
	}, always)
	mustApply(t, g, 0, "to_battle")
	evs := mustApply(t, g, 0, "attack:0:0")
	var mod string
	for _, e := range evs {
		if e.Type == engine.EvEffect && e.Detail == engine.TriggerAttack { // RUL-018 OC4: the mod rides on effect(attack)
			mod = e.Mod
		}
	}
	// 5 ATK against the Ogre's 5 DEF would bounce; at 5-3 = 2 DEF it falls.
	v := g.View(0)
	if mod != "0/-3" || v.Opponent.Field[0] != nil || v.Me.Field[0] == nil {
		t.Fatalf("mod %q, ogre left %v, cavalier left %v", mod, v.Opponent.Field[0] != nil, v.Me.Field[0] != nil)
	}
}

// ---- Edge cases: Bị phá / Tiêu diệt only fire where the trigger says ----

// A Hiến tế (summon-cost sacrifice) is not a destroy: no Bị phá runs and no decision opens.
func TestThornbushAndPageSacrificedDoNothing(t *testing.T) {
	pool, r := loadReal(t)
	tribute := engine.Card{ID: "tribute", Name: "Tribute", ATK: 1, DEF: 1, Cost: engine.Cost{Sacrifice: 1}}
	for _, id := range []string{"thornbush", "knights_page"} {
		d0 := []engine.Card{pool[id], tribute}
		for len(d0) < 10 {
			d0 = append(d0, ogre)
		}
		g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
			p.summon(0, id, 0)
			p.do(0, "end_turn")
			p.do(1, "end_turn")
		}, func(g *engine.Game) bool { return handIndex(g, "tribute") >= 0 })
		hp1 := g.View(0).Opponent.HP
		evs := mustApply(t, g, 0, fmt.Sprintf("summon:%d:1:attack:0", handIndex(g, "tribute")))
		for _, e := range evs {
			if e.Type == engine.EvEffect || e.Type == engine.EvDecision || e.Type == engine.EvDamage {
				t.Fatalf("%s: event %+v after a Hiến tế", id, e)
			}
		}
		v := g.View(0)
		if v.Decision != nil || v.Opponent.HP != hp1 || v.Me.Field[0] != nil || len(v.Me.Discard) != 1 || v.Me.Discard[0].ID != id {
			t.Fatalf("%s: decision %+v, opponent hp %d -> %d, discard %+v", id, v.Decision, hp1, v.Opponent.HP, v.Me.Discard)
		}
	}
}

// Discarded from the hand in the End phase, neither card's Bị phá runs.
func TestThornbushDiscardDoesNothing(t *testing.T) {
	g, evts := discardGame(t, "thornbush")
	assertDiscardInert(t, g, evts, "thornbush")
}

func TestKnightsPageDiscardDoesNothing(t *testing.T) {
	g, evts := discardGame(t, "knights_page")
	assertDiscardInert(t, g, evts, "knights_page")
}

// Battle HP damage runs before Bị phá, and when it ends the game Bị phá does not run.
func TestThornbushLethalBattleNoDamage(t *testing.T) {
	g, evts, deck := lethalGame(t, "thornbush")
	assertLethalInert(t, g, evts, deck, "thornbush")
	for _, e := range evts {
		if e.Type == engine.EvDamage && e.Card != nil && e.Card.ID == "thornbush" {
			t.Fatalf("thornbush damaged after game over: %+v", e)
		}
	}
}

func TestKnightsPageLethalBattleOpensNoDecision(t *testing.T) {
	g, evts, deck := lethalGame(t, "knights_page")
	assertLethalInert(t, g, evts, deck, "knights_page")
}

// The Dragonkin's lethal battle damage ends the game, so its Tiêu diệt damage never happens.
func TestFireDragonkinLethalBattleNoKillDamage(t *testing.T) {
	pool, r := loadReal(t)
	weak := engine.Card{ID: "weak", Name: "Weak", ATK: 1, DEF: 1}
	g := elfGame(t, r, cardsOf(pool["fire_dragonkin"], 10), cardsOf(weak, 10), 3, func(p *play) {
		p.summon(0, "fire_dragonkin", 0)
		p.do(0, "end_turn")
		p.do(1, "summon:0:0:attack")
		p.do(1, "end_turn")
		p.do(0, "to_battle")
	}, always)
	evs := mustApply(t, g, 0, "attack:0:0")
	if w, over := g.Winner(); !over || w != 0 {
		t.Fatalf("winner %d over %v, want seat 0", w, over)
	}
	for _, e := range evs {
		if e.Type == engine.EvEffect || (e.Type == engine.EvDamage && e.Card != nil) {
			t.Fatalf("event %+v after the lethal battle", e)
		}
	}
}

// ---- Edge cases: the two gates ----

// The Matriarch is not activatable on a full field, and is again once a slot frees.
func TestDragonMatriarchNeedsAFreeSlot(t *testing.T) {
	pool, r := loadReal(t)
	matriarch := pool["dragon_matriarch"]
	matriarch.Cost = engine.Cost{}
	d0 := append([]engine.Card{matriarch}, cardsOf(pool["dragon_egg"], 9)...)
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "dragon_matriarch", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "dragon_egg", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		p.summon(0, "dragon_egg", 2)
	}, always)
	for slot, u := range g.View(0).Me.Field {
		if u == nil {
			t.Fatalf("slot %d empty, want a full field", slot)
		}
	}
	if legalHas(g, "activate:field:0") {
		t.Fatal("activation legal with a full field")
	}
	// Seat 1's Brute destroys the Egg in slot 2 (Bị phá summons from the hand or deck, which the
	// Egg's own step may do; skip it), leaving a free slot on seat 0's next turn.
	p := &play{g: g}
	p.do(0, "end_turn")
	p.summon(1, "brute", 0)
	p.do(1, "to_battle")
	p.do(1, "attack:0:2")
	if p.err != nil {
		t.Fatal(p.err)
	}
	if d := g.View(0).Decision; d != nil {
		mustApply(t, g, 0, "choose:skip")
	}
	p.do(1, "end_turn")
	if p.err != nil {
		t.Fatal(p.err)
	}
	if g.View(0).Me.Field[2] != nil || !legalHas(g, "activate:field:0") {
		t.Fatalf("slot 2 %v, activation legal %v, want a free slot and a legal activation", g.View(0).Me.Field[2] != nil, legalHas(g, "activate:field:0"))
	}
}

// A token beside the Elder is not a Goblin: the activation is not offered.
func TestGoblinElderBesideTokenNotActivatable(t *testing.T) {
	pool, r := loadReal(t)
	d0 := []engine.Card{pool["slime"], pool["goblin_elder"]}
	for len(d0) < 10 {
		d0 = append(d0, ogre)
	}
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "slime", 0)
		p.do(0, "end_turn")
		p.summon(1, "brute", 0)
		p.do(1, "to_battle")
		p.do(1, "attack:0:0")
		p.do(0, "choose:summon")
		p.place(0, 0, engine.StanceAttack)
		p.do(1, "end_turn")
		p.summon(0, "goblin_elder", 1)
	}, always)
	v := g.View(0)
	if v.Me.Field[0] == nil || !v.Me.Field[0].Card.Token || v.Me.Field[1] == nil || v.Me.Field[1].Card.ID != "goblin_elder" {
		t.Fatalf("field %+v / %+v, want a token beside the Elder", v.Me.Field[0], v.Me.Field[1])
	}
	if legalHas(g, "activate:field:1") {
		t.Fatal("Elder activation offered with only a token beside it")
	}
}
