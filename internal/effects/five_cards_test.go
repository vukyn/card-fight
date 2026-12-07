package effects

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// equipTargets lists the slots seat 0 may equip with its first hand card of this id.
func equipTargets(t *testing.T, g *engine.Game, id string) []string {
	t.Helper()
	prefix := fmt.Sprintf("cast:%d:", handOf(g, 0, id))
	var slots []string
	for _, a := range actionIDs(g.LegalActions(0)) {
		if s, ok := strings.CutPrefix(a, prefix); ok {
			slots = append(slots, s)
		}
	}
	return slots
}

// TestFactionEquipsTarget: Dragon Scale Armor and Goblin Axe list cast:<h>:<s> only for own
// units of their faction, never for a token or a unit of another faction.
func TestFactionEquipsTarget(t *testing.T) {
	g := spellDuel(t,
		shipped(t, "slime", "goblin_scout", "dragon_egg", "goblin_axe", "dragon_scale_armor"),
		[]engine.Card{ogre})
	playHand(t, g, 0, "slime", "summon:%d:0:attack")
	if a, s := equipTargets(t, g, "goblin_axe"), equipTargets(t, g, "dragon_scale_armor"); len(a)+len(s) != 0 {
		t.Fatalf("targets beside a faction-less Slime: axe %v armor %v", a, s)
	}
	mustApply(t, g, 0, "end_turn")
	playHand(t, g, 1, "ogre", "summon:%d:0:attack")
	mustApply(t, g, 1, "end_turn")

	// The Slime dies on the Ogre and leaves a token in slot 0; a Goblin joins it in slot 1.
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:0:0")
	mustApply(t, g, 0, "choose:summon")
	answerPlace(t, g, 0, 0, engine.StanceDefense)
	if u := g.View(0).Me.Field[0]; u == nil || !u.Card.Token {
		t.Fatalf("slot 0 %+v, want the Slime token", u)
	}
	mustApply(t, g, 0, "end_battle")
	playHand(t, g, 0, "goblin_scout", "summon:%d:1:attack")
	if a, s := equipTargets(t, g, "goblin_axe"), equipTargets(t, g, "dragon_scale_armor"); !slices.Equal(a, []string{"1"}) || len(s) != 0 {
		t.Fatalf("axe %v armor %v, want the axe on slot 1 only and no armor target", a, s)
	}
	mustApply(t, g, 0, "end_turn")
	mustApply(t, g, 1, "end_turn")

	playHand(t, g, 0, "dragon_egg", "summon:%d:2:defense")
	if a, s := equipTargets(t, g, "goblin_axe"), equipTargets(t, g, "dragon_scale_armor"); !slices.Equal(a, []string{"1"}) || !slices.Equal(s, []string{"2"}) {
		t.Fatalf("axe %v armor %v, want the axe on slot 1 and the armor on slot 2", a, s)
	}
	playHand(t, g, 0, "goblin_axe", "cast:%d:1")
	playHand(t, g, 0, "dragon_scale_armor", "cast:%d:2")
	v := g.View(0)
	// CRD-031: the axe gives +2 per other Goblin; the Slime token and the Dragon Egg are none, so +0.
	if got := unitATK(v.Me.Field[1]); got != 2 {
		t.Fatalf("Goblin Scout with the axe: ATK %d, want 2 (no other Goblin)", got)
	}
	if u := v.Me.Field[2]; u == nil || u.UndyingBonus != 1 {
		t.Fatalf("Dragon Egg with the armor: %+v, want undying bonus 1", u)
	}
}

// fiveCardsData is the spec table of the five ready cards (EFX-032, EFX-033, EFX-035), copied
// verbatim: a change to a card's data must change this table on purpose. text is the equip's
// rules text or the instant's cast effect.
var fiveCardsData = []struct {
	id, name, nameVI, rarity, faction, kind, text string
	no                                            int
}{
	{"dragon_scale_armor", "Dragon Scale Armor", "Giáp Vảy Rồng", "rare", "dragon", engine.SpellEquip, "Equip only to a Dragon monster. The equipped monster has Undying (1).", 7},
	{"dragon_heart", "Dragon Heart", "Tim Rồng", "rare", "dragon", engine.SpellInstant, "Choose 1 Dragon Whelp you control: +1 Growth counter.", 8},
	{"goblin_axe", "Goblin Axe", "Rìu Goblin", "common", "goblin", engine.SpellEquip, "Equip only to a Goblin monster. The equipped monster gets +2 ATK for each other Goblin monster on your field (max +4).", 19},
	{"goblin_rally", "Goblin Rally", "Hiệu Triệu Khẩn Cấp", "rare", "goblin", engine.SpellInstant, "Use only while you have no monsters on the field: Special Summon 2 Goblin monsters (except King, Queen) from your deck in defense stance.", 20},
	{"knighting_ceremony", "Knighting Ceremony", "Lễ Phong Tước", "common", "knight", engine.SpellInstant, "Choose 1 Squire you control: +1 Good or Evil counter.", 44},
}

// TestFiveCardsTextMatchesData is the anti-drift guard for the five cards' data.
func TestFiveCardsTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	for _, want := range fiveCardsData {
		c, ok := pool[want.id]
		if !ok {
			t.Fatalf("%s missing from the pool", want.id)
		}
		m := meta[want.id]
		if c.Name != want.name || m.NameVI != want.nameVI || m.No != want.no || m.Rarity != want.rarity || c.Faction != want.faction {
			t.Errorf("%s: name %q vi %q no %d rarity %q faction %q", want.id, c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
		}
		if !c.IsSpell() || c.Spell != want.kind || c.Cost != (engine.Cost{}) {
			t.Errorf("%s: type %q kind %q cost %+v", want.id, c.Type, c.Spell, c.Cost)
		}
		if want.kind == engine.SpellEquip {
			if c.Text != want.text || len(c.Effects) != 0 || r.Handles(want.id) || c.Equip.Faction != want.faction {
				t.Errorf("%s: text %q effects %+v equip %+v", want.id, c.Text, c.Effects, c.Equip)
			}
		} else if !slices.Equal(c.Effects, []engine.Effect{{Trigger: cards.TriggerCast, Text: want.text}}) || !r.Handles(want.id) {
			t.Errorf("%s: effects %+v handled %v", want.id, c.Effects, r.Handles(want.id))
		}
		img := want.id + ".webp"
		if len(m.Printings) != 3 || m.Printings[0] != (cards.Printing{Style: "normal", Image: img}) || m.Printings[1] != (cards.Printing{Style: "foil", Image: img}) || m.Printings[2] != (cards.Printing{Style: "fullart", Image: img}) {
			t.Errorf("%s: printings %+v, want normal, foil and fullart with image %s", want.id, m.Printings, img)
		}
	}
}

var (
	whelpAt = func(slot int) engine.FieldUnit {
		return engine.FieldUnit{Slot: slot, ID: "dragon_whelp", Name: "Dragon Whelp", DEF: 5, Faction: "dragon"}
	}
	squireAt = func(slot int) engine.FieldUnit {
		return engine.FieldUnit{Slot: slot, ID: "squire", Name: "Squire", DEF: 2, Faction: "knight"}
	}
	scoutAt = func(slot int) engine.FieldUnit {
		return engine.FieldUnit{Slot: slot, ID: "goblin_scout", Name: "Goblin Scout", DEF: 1, Faction: "goblin"}
	}
	rallySkip = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
)

// ---- Dragon Heart ----

func TestDragonHeartGate(t *testing.T) {
	pool, r := loadReal(t)
	heart := pool["dragon_heart"]
	if r.CanCast(&recAPI{}, 0, heart) {
		t.Fatal("castable with an empty field")
	}
	if r.CanCast(&recAPI{ownField: []engine.FieldUnit{scoutAt(0), {Slot: 1, ID: "slime_token", Name: "Baby Slime"}}}, 0, heart) {
		t.Fatal("castable without a Dragon Whelp")
	}
	if !r.CanCast(&recAPI{ownField: []engine.FieldUnit{scoutAt(0), whelpAt(2)}}, 0, heart) {
		t.Fatal("not castable beside a Dragon Whelp")
	}
}

func TestDragonHeartPicksTheChosenWhelp(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	heart := pool["dragon_heart"]
	api := &recAPI{ownField: []engine.FieldUnit{whelpAt(0), scoutAt(1), whelpAt(3)}}
	r.OnCast(api, 0, heart)
	if len(api.offered) != 1 || api.offered[0].private {
		t.Fatalf("offers %+v, want one public decision", api.offered)
	}
	got := r.ChoiceOptions(api, 0, heart, cards.TriggerCast)
	want := []engine.ChoiceOption{{ID: "slot:0", Label: "Dragon Whelp (ô 1)", LabelEN: "Dragon Whelp (slot 1)", Card: "dragon_whelp"}, {ID: "slot:3", Label: "Dragon Whelp (ô 4)", LabelEN: "Dragon Whelp (slot 4)", Card: "dragon_whelp"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v (no skip)", got, want)
	}
	r.OnChoice(api, 0, heart, cards.TriggerCast, "slot:3")
	if !slices.Equal(api.counterAt, []string{"growth:3"}) || l.text() != "" {
		t.Fatalf("counters %v log %q, want growth on slot 3", api.counterAt, l.text())
	}
}

// heartGame: seat 0 has a Dragon Whelp (summoned without its Hiến tế) in slot 1 and three
// Dragon Hearts in hand; the game stops in seat 0's Main 1 of turn 3.
func heartGame(t *testing.T, r *Runner, pool map[string]engine.Card) *engine.Game {
	t.Helper()
	whelp := pool["dragon_whelp"]
	whelp.Cost = engine.Cost{}
	d0 := fill([]engine.Card{whelp, pool["dragon_heart"], pool["dragon_heart"], pool["dragon_heart"]}, ogre, 10)
	return elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		needHand(p, "dragon_heart")
		if p.err == nil && handIndex(p.g, "dragon_heart") >= 0 && legalHasPrefix(p.g, fmt.Sprintf("cast:%d", handIndex(p.g, "dragon_heart"))) {
			p.err = fmt.Errorf("Dragon Heart castable with no Whelp")
		}
		p.summon(0, "dragon_whelp", 1)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		needHand(p, "dragon_heart", "dragon_heart", "dragon_heart")
	}, func(g *engine.Game) bool { return countID(g.View(0).Me.Hand, "dragon_heart") == 3 })
}

// TestDragonHeartGrowsUpToTheCap: each cast adds one Trưởng thành to the Whelp; at 2 the spell
// still resolves (it is spent) but changes nothing and emits no counter event.
func TestDragonHeartGrowsUpToTheCap(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	g := heartGame(t, r, pool)
	for i, wantCount := range []int{1, 2, 2} {
		mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "dragon_heart")))
		d := g.View(0).Decision
		if d == nil || d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "slot:1", Label: "Dragon Whelp (ô 2)", LabelEN: "Dragon Whelp (slot 2)", Card: "dragon_whelp"}}) {
			t.Fatalf("cast %d: decision %+v", i, d)
		}
		evs := mustApply(t, g, 0, "choose:slot:1")
		hasCounter := slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvCounter })
		v := g.View(0)
		if got, want := counters(g, 1), []string{fmt.Sprintf("growth:%d", wantCount)}; !slices.Equal(got, want) || hasCounter != (i < 2) || v.Decision != nil {
			t.Fatalf("cast %d: counters %v (want %v), counter event %v", i, got, want, hasCounter)
		}
		if n := countID(v.Me.Discard, "dragon_heart"); n != i+1 {
			t.Fatalf("cast %d: %d hearts in the graveyard", i, n)
		}
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// ---- Goblin Rally ----

// rallyIDs is every Phe Goblin monster of the pool except Goblin King and Goblin Queen.
func rallyIDs(pool map[string]engine.Card) []string {
	var ids []string
	for id, c := range pool {
		if c.Faction == "goblin" && !c.IsSpell() && !c.IsTrap() && id != "goblin_king" && id != "goblin_queen" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func TestGoblinRallyGate(t *testing.T) {
	pool, r := loadReal(t)
	rally := pool["goblin_rally"]
	if !r.CanCast(&recAPI{}, 0, rally) {
		t.Fatal("not castable with an empty field")
	}
	if r.CanCast(&recAPI{ownField: []engine.FieldUnit{{Slot: 2, ID: "slime_token", Name: "Baby Slime"}}}, 0, rally) {
		t.Fatal("castable beside a token")
	}
	if r.CanCast(&recAPI{ownField: []engine.FieldUnit{scoutAt(0)}}, 0, rally) {
		t.Fatal("castable beside a Goblin")
	}
}

// TestGoblinRallyIDsMatchPool pins the script's id list: with every card in the deck, the step
// offers exactly the pool's Phe Goblin monsters except King and Queen, labelled by name, then
// Bỏ qua.
func TestGoblinRallyIDsMatchPool(t *testing.T) {
	pool, r := loadReal(t)
	has := map[string]bool{}
	for id := range pool {
		has["deck:"+id] = true
	}
	api := &recAPI{step: "pick:1", private: true, free: []int{0, 1, 2, 3, 4}, has: has}
	got := r.ChoiceOptions(api, 0, pool["goblin_rally"], cards.TriggerCast)
	if len(got) == 0 || got[len(got)-1] != rallySkip {
		t.Fatalf("options %+v, want Bỏ qua last", got)
	}
	var ids []string
	for _, o := range got[:len(got)-1] {
		ids = append(ids, o.ID)
		if o.Label != pool[o.ID].Name {
			t.Errorf("option %s labelled %q, want %q", o.ID, o.Label, pool[o.ID].Name)
		}
		if n := len("pick:") + len(o.ID); n > 32 {
			t.Errorf("id %q too long", o.ID)
		}
	}
	slices.Sort(ids)
	if want := rallyIDs(pool); !slices.Equal(ids, want) || len(want) == 0 {
		t.Fatalf("ids %v, want %v", ids, want)
	}
}

func TestGoblinRallyOptionsFollowTheDeck(t *testing.T) {
	pool, r := loadReal(t)
	rally := pool["goblin_rally"]
	api := &recAPI{step: "pick:1", private: true, free: []int{0, 1, 2, 3, 4},
		has: map[string]bool{"deck:goblin_king": true, "deck:goblin_queen": true, "hand:goblin_scout": true, "deck:baby_goblin": true}}
	got := r.ChoiceOptions(api, 0, rally, cards.TriggerCast)
	if want := []engine.ChoiceOption{{ID: "baby_goblin", Label: "Baby Goblin", LabelEN: "Baby Goblin", Card: "baby_goblin"}, rallySkip}; !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v (no King, Queen or hand card)", got, want)
	}
	api.has = map[string]bool{"deck:goblin_king": true}
	api.step = "pick:2"
	if got := r.ChoiceOptions(api, 0, rally, cards.TriggerCast); !reflect.DeepEqual(got, []engine.ChoiceOption{rallySkip}) {
		t.Fatalf("options %+v, want only Bỏ qua", got)
	}
	api.free = nil
	if got := r.ChoiceOptions(api, 0, rally, cards.TriggerCast); len(got) != 0 {
		t.Fatalf("options %+v with no free slot, want none", got)
	}
}

func TestGoblinRallyChoices(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	rally := pool["goblin_rally"]
	api := &recAPI{free: []int{0, 1, 2, 3, 4}}
	r.OnCast(api, 0, rally)
	if !reflect.DeepEqual(api.offered, []offerRec{{"pick:1", true, false}}) {
		t.Fatalf("offers %+v, want the private pick:1", api.offered)
	}
	api = &recAPI{step: "pick:1", free: []int{2, 4}}
	r.OnChoice(api, 0, rally, cards.TriggerCast, "goblin_warrior")
	// WEB-023: the engine asks for the slot; the stance is fixed in defense.
	if !slices.Equal(api.placed, []string{"card:deck:goblin_warrior:defense"}) || !reflect.DeepEqual(api.offered, []offerRec{{"pick:2", true, false}}) {
		t.Fatalf("placed %v offers %+v", api.placed, api.offered)
	}
	api = &recAPI{step: "pick:2", free: []int{3}}
	r.OnChoice(api, 0, rally, cards.TriggerCast, "goblin_scout")
	if !slices.Equal(api.placed, []string{"card:deck:goblin_scout:defense"}) || len(api.offered) != 0 {
		t.Fatalf("second pick: placed %v offers %+v", api.placed, api.offered)
	}
	for _, step := range []string{"pick:1", "pick:2"} {
		api = &recAPI{step: step, free: []int{0, 1}}
		r.OnChoice(api, 0, rally, cards.TriggerCast, "skip")
		if len(api.placed)+len(api.offered) != 0 {
			t.Fatalf("%s skip: placed %v offers %+v", step, api.placed, api.offered)
		}
	}
	if l.text() != "" {
		t.Fatalf("log %q", l.text())
	}
}

// rallyGame: seat 0 holds Goblin Rally on an empty field in Main 1 of turn 1, with deck the rest
// of its cards; ok filters the seed.
func rallyGame(t *testing.T, r *Runner, d0 []engine.Card, ok func(g *engine.Game) bool) *engine.Game {
	t.Helper()
	return elfGame(t, r, d0, cardsOf(brute, len(d0)), 30, func(p *play) { needHand(p, "goblin_rally") }, ok)
}

// TestGoblinRallySummonsTwoFromDeckInDefense: two private picks, each a deck take that reshuffles,
// both in defense in the slot the owner picks (WEB-023); the opponent sees the picks without options.
func TestGoblinRallySummonsTwoFromDeckInDefense(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := fill([]engine.Card{pool["goblin_rally"], pool["goblin_warrior"], pool["goblin_warrior"], pool["goblin_scout"], pool["goblin_scout"]}, ogre, 12)
	g := rallyGame(t, r, d0, func(g *engine.Game) bool {
		h := g.View(0).Me.Hand
		return countID(h, "goblin_warrior") == 0 && countID(h, "goblin_scout") == 0
	})
	cast := fmt.Sprintf("cast:%d", handIndex(g, "goblin_rally"))
	if !legalHas(g, cast) {
		t.Fatalf("rally not castable on an empty field: %v", actionIDs(g.LegalActions(0)))
	}
	mustApply(t, g, 0, cast)
	for i, pick := range []string{"goblin_warrior", "goblin_scout"} {
		d := g.View(0).Decision
		want := []engine.ChoiceOption{{ID: "goblin_scout", Label: "Goblin Scout", LabelEN: "Goblin Scout"}, {ID: "goblin_warrior", Label: "Goblin Warrior", LabelEN: "Goblin Warrior"}, rallySkip}
		if d == nil || !d.Private || d.Decider != 0 || d.Card.ID != "goblin_rally" || !sameOptions(d.Options, want) {
			t.Fatalf("pick %d: decision %+v", i, d)
		}
		if opp := g.View(1).Decision; opp == nil || !opp.Private || len(opp.Options) != 0 {
			t.Fatalf("pick %d: the opponent sees %+v", i, opp)
		}
		deckBefore := g.View(0).Me.DeckCount
		evs := mustApply(t, g, 0, "choose:"+pick)
		if d := g.View(0).Decision; d == nil || d.Window != "place" || hasOption(d, "attack") {
			t.Fatalf("pick %d: placement %+v, want a slot step with the stance fixed", i, d)
		}
		evs = append(evs, answerPlace(t, g, 0, i, engine.StanceDefense)...)
		si := slices.IndexFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSummon })
		if si < 0 || evs[si].From != "deck" || !slices.ContainsFunc(evs[si:], func(e engine.Event) bool { return e.Type == engine.EvShuffle && e.Player == 0 }) {
			t.Fatalf("pick %d: events %v, want a deck summon then a shuffle", i, eventTypes(evs))
		}
		v := g.View(0)
		if u := v.Me.Field[i]; u == nil || u.Card.ID != pick || u.Stance != engine.StanceDefense || v.Me.DeckCount != deckBefore-1 {
			t.Fatalf("pick %d: slot %d %+v deck %d -> %d", i, i, u, deckBefore, v.Me.DeckCount)
		}
	}
	if g.View(0).Decision != nil || !hasSummon(actionIDs(g.LegalActions(0))) || l.text() != "" {
		t.Fatalf("decision %+v left open, turn summon used, or log %q", g.View(0).Decision, l.text())
	}
}

// sameOptions compares option lists ignoring order (the deck holds whatever the script lists).
func sameOptions(got, want []engine.ChoiceOption) bool {
	key := func(o engine.ChoiceOption) string { return o.ID + "|" + o.Label }
	a, b := make([]string, len(got)), make([]string, len(want))
	for i, o := range got {
		a[i] = key(o)
	}
	for i, o := range want {
		b[i] = key(o)
	}
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b) && len(got) > 0 && got[len(got)-1] == want[len(want)-1]
}

// TestGoblinRallyOneGoblinThenOnlySkip: with one Goblin in the deck the first pick summons it and
// the second step opens with only Bỏ qua.
func TestGoblinRallyOneGoblinThenOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	d0 := fill([]engine.Card{pool["goblin_rally"], pool["goblin_scout"], pool["goblin_king"], pool["goblin_queen"]}, ogre, 12)
	g := rallyGame(t, r, d0, func(g *engine.Game) bool { return countID(g.View(0).Me.Hand, "goblin_scout") == 0 })
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "goblin_rally")))
	if d := g.View(0).Decision; d == nil || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "goblin_scout", Label: "Goblin Scout", LabelEN: "Goblin Scout", Card: "goblin_scout"}, rallySkip}) {
		t.Fatalf("first step %+v, want the Scout and Bỏ qua (never King or Queen)", d)
	}
	mustApply(t, g, 0, "choose:goblin_scout")
	answerPlace(t, g, 0, 0, engine.StanceDefense)
	d := g.View(0).Decision
	if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{rallySkip}) {
		t.Fatalf("second step %+v, want a private step with only Bỏ qua", d)
	}
	if opp := g.View(1).Decision; opp == nil || len(opp.Options) != 0 {
		t.Fatalf("the opponent sees %+v", opp)
	}
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[0] == nil || v.Me.Field[0].Card.ID != "goblin_scout" || v.Me.Field[1] != nil {
		t.Fatalf("field %+v decision %+v", v.Me.Field, v.Decision)
	}
}

// TestGoblinRallyNoGoblinOnlySkip: with no Goblin in the deck the step still opens, holding only
// Bỏ qua, and skipping spends the spell for nothing.
func TestGoblinRallyNoGoblinOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	d0 := fill([]engine.Card{pool["goblin_rally"], pool["goblin_king"]}, ogre, 12)
	g := rallyGame(t, r, d0, always)
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "goblin_rally")))
	if d := g.View(0).Decision; d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{rallySkip}) {
		t.Fatalf("decision %+v, want a private step with only Bỏ qua", d)
	}
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[0] != nil || countID(v.Me.Discard, "goblin_rally") != 1 {
		t.Fatalf("skip: decision %+v field %+v discard %+v", v.Decision, v.Me.Field, v.Me.Discard)
	}
}

// TestGoblinRallyNeedsAnEmptyField: one own monster closes the gate.
func TestGoblinRallyNeedsAnEmptyField(t *testing.T) {
	pool, r := loadReal(t)
	d0 := fill([]engine.Card{pool["goblin_rally"], pool["goblin_scout"]}, ogre, 12)
	g := elfGame(t, r, d0, cardsOf(brute, 12), 30, func(p *play) {
		needHand(p, "goblin_rally", "goblin_scout")
		p.summon(0, "goblin_scout", 0)
	}, always)
	if legalHas(g, fmt.Sprintf("cast:%d", handIndex(g, "goblin_rally"))) {
		t.Fatalf("rally castable beside a monster: %v", actionIDs(g.LegalActions(0)))
	}
}

// ---- Knighting Ceremony ----

func TestKnightingCeremonyGate(t *testing.T) {
	pool, r := loadReal(t)
	ceremony := pool["knighting_ceremony"]
	if r.CanCast(&recAPI{}, 0, ceremony) || r.CanCast(&recAPI{ownField: []engine.FieldUnit{scoutAt(0), whelpAt(1)}}, 0, ceremony) {
		t.Fatal("castable without a Squire")
	}
	if !r.CanCast(&recAPI{ownField: []engine.FieldUnit{scoutAt(0), squireAt(3)}}, 0, ceremony) {
		t.Fatal("not castable beside a Squire")
	}
}

func TestKnightingCeremonyOptionsAndChoice(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	ceremony := pool["knighting_ceremony"]
	api := &recAPI{ownField: []engine.FieldUnit{squireAt(0), scoutAt(1), squireAt(2)}}
	r.OnCast(api, 0, ceremony)
	if len(api.offered) != 1 || api.offered[0].private {
		t.Fatalf("offers %+v, want one public decision", api.offered)
	}
	got := r.ChoiceOptions(api, 0, ceremony, cards.TriggerCast)
	want := []engine.ChoiceOption{
		{ID: "good:0", Label: "Thiện: Squire (ô 1)", LabelEN: "Good: Squire (slot 1)", Card: "squire"}, {ID: "evil:0", Label: "Ác: Squire (ô 1)", LabelEN: "Evil: Squire (slot 1)", Card: "squire"},
		{ID: "good:2", Label: "Thiện: Squire (ô 3)", LabelEN: "Good: Squire (slot 3)", Card: "squire"}, {ID: "evil:2", Label: "Ác: Squire (ô 3)", LabelEN: "Evil: Squire (slot 3)", Card: "squire"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v (no skip)", got, want)
	}
	r.OnChoice(api, 0, ceremony, cards.TriggerCast, "evil:2")
	r.OnChoice(api, 0, ceremony, cards.TriggerCast, "good:0")
	if !slices.Equal(api.counterAt, []string{"evil:2", "good:0"}) || l.text() != "" {
		t.Fatalf("counters %v log %q", api.counterAt, l.text())
	}
}

// TestKnightingCeremonyInGame: two Squires; the counter lands on the chosen slot only. The Squire
// in slot 0 already holds Thiện from its own Cuối lượt (it did not attack in turn 1).
func TestKnightingCeremonyInGame(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := fill([]engine.Card{pool["squire"], pool["squire"], pool["knighting_ceremony"], pool["knighting_ceremony"]}, ogre, 10)
	g := elfGame(t, r, d0, cardsOf(ogre, 10), 30, func(p *play) {
		needHand(p, "squire", "knighting_ceremony")
		p.summon(0, "squire", 0)
		p.do(0, "end_turn")
		p.do(1, "end_turn")
		needHand(p, "squire")
		p.summon(0, "squire", 2)
		needHand(p, "knighting_ceremony")
	}, func(g *engine.Game) bool { return countID(g.View(0).Me.Hand, "knighting_ceremony") == 2 })
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "knighting_ceremony")))
	d := g.View(0).Decision
	if d == nil || d.Private || len(d.Options) != 4 {
		t.Fatalf("decision %+v, want four public options", d)
	}
	mustApply(t, g, 0, "choose:evil:2")
	if c0, c2 := counters(g, 0), counters(g, 2); !slices.Equal(c0, []string{"good:1"}) || !slices.Equal(c2, []string{"evil:1"}) {
		t.Fatalf("counters slot 0 %v slot 2 %v", c0, c2)
	}
	mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIndex(g, "knighting_ceremony")))
	mustApply(t, g, 0, "choose:good:0")
	if c0, c2 := counters(g, 0), counters(g, 2); !slices.Equal(c0, []string{"good:2"}) || !slices.Equal(c2, []string{"evil:1"}) || l.text() != "" {
		t.Fatalf("counters slot 0 %v slot 2 %v log %q", c0, c2, l.text())
	}
}
