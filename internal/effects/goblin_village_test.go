package effects

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

const goblinVillageText = "Choose 1: Special Summon 1 Goblin monster (except King, Queen) from your hand; or sacrifice 1 of your Goblin monsters, destroy 1 of the opponent's Spells/Traps."

var (
	villageSummon  = engine.ChoiceOption{ID: "summon", Label: "Triệu hồi Goblin từ tay", LabelEN: "Summon Goblin from hand"}
	villageDestroy = engine.ChoiceOption{ID: "destroy", Label: "Hiến tế Goblin, phá Phép/Bẫy", LabelEN: "Sacrifice Goblin, destroy Spell/Trap"}
	villageSkip    = engine.ChoiceOption{ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}
)

// TestGoblinVillageTextMatchesData is the anti-drift guard for the card's data (EFX-044).
func TestGoblinVillageTextMatchesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	_, r := loadReal(t)
	c, ok := pool["goblin_village"]
	if !ok {
		t.Fatal("goblin_village missing from the pool")
	}
	m := meta["goblin_village"]
	if c.Name != "Goblin Village" || m.NameVI != "Làng Goblin" || m.No != 17 || m.Rarity != "epic" || c.Faction != "goblin" {
		t.Errorf("name %q vi %q no %d rarity %q faction %q", c.Name, m.NameVI, m.No, m.Rarity, c.Faction)
	}
	if c.Type != engine.CardTypeSpell || c.Spell != engine.SpellEnvironment || c.Environment.ATK != 0 {
		t.Errorf("type %q spell %q env %+v, want an environment with no ATK bonus", c.Type, c.Spell, c.Environment)
	}
	if !slices.Equal(c.Effects, []engine.Effect{{Trigger: cards.TriggerPerTurn, Text: goblinVillageText}}) || !r.Handles("goblin_village") {
		t.Errorf("effects %+v handled %v", c.Effects, r.Handles("goblin_village"))
	}
	if m.Effects == nil || m.Effects.Script != "goblin_village.lua" {
		t.Errorf("effects meta %+v", m.Effects)
	}
	img := "goblin_village.webp"
	if len(m.Printings) != 3 || m.Printings[0] != (cards.Printing{Style: "normal", Image: img}) || m.Printings[1] != (cards.Printing{Style: "foil", Image: img}) || m.Printings[2] != (cards.Printing{Style: "fullart", Image: img}) {
		t.Errorf("printings %+v, want normal, foil and fullart with image %s", m.Printings, img)
	}
}

// villageField is a full field (3 slots) of non-Goblins.
var villageField = []engine.FieldUnit{
	{Slot: 0, ID: "ogre", Name: "Ogre", DEF: 5},
	{Slot: 1, ID: "slime_token", Name: "Baby Slime", DEF: 1},
	{Slot: 2, ID: "treant", Name: "Treant", DEF: 4, Faction: "forest"},
}

func withGoblin(field []engine.FieldUnit, slot int) []engine.FieldUnit {
	out := slices.Clone(field)
	out[slot] = engine.FieldUnit{Slot: slot, ID: "goblin_scout", Name: "Goblin Scout", DEF: 1, Faction: "goblin"}
	return out
}

var (
	ownSpell   = engine.SpellRef{Player: 0, Zone: "env", ID: "goblin_village", Name: "Goblin Village"}
	enemySpell = engine.SpellRef{Player: 1, Zone: "1", ID: "iron_sword", Name: "Iron Sword"}
	enemyEnv   = engine.SpellRef{Player: 1, Zone: "env", ID: "ancient_forest", Name: "Ancient Forest"}
)

func TestGoblinVillageGate(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["goblin_village"]
	cases := map[string]struct {
		field  []engine.FieldUnit
		spells []engine.SpellRef
		want   bool
	}{
		"empty field":                     {nil, nil, true},
		"one free slot":                   {villageField[:2], nil, true},
		"full, no goblin, enemy spell":    {villageField, []engine.SpellRef{enemySpell}, false},
		"full, goblin, no spell":          {withGoblin(villageField, 0), nil, false},
		"full, goblin, own spell only":    {withGoblin(villageField, 0), []engine.SpellRef{ownSpell}, false},
		"full, goblin, enemy spell":       {withGoblin(villageField, 0), []engine.SpellRef{ownSpell, enemySpell}, true},
		"full, token only, enemy spell":   {villageField, []engine.SpellRef{enemyEnv}, false},
		"full, goblin, enemy environment": {withGoblin(villageField, 2), []engine.SpellRef{enemyEnv}, true},
	}
	for name, tc := range cases {
		api := &recAPI{ownField: tc.field, spellCards: tc.spells, maxField: 3}
		if got := r.CanActivate(api, 0, card); got != tc.want {
			t.Errorf("%s: gate %v, want %v", name, got, tc.want)
		}
	}
}

func TestGoblinVillagePickOptions(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["goblin_village"]
	cases := map[string]struct {
		field  []engine.FieldUnit
		spells []engine.SpellRef
		want   []engine.ChoiceOption
	}{
		"room only":          {villageField[:2], []engine.SpellRef{ownSpell}, []engine.ChoiceOption{villageSummon, villageSkip}},
		"destroy only":       {withGoblin(villageField, 0), []engine.SpellRef{enemySpell}, []engine.ChoiceOption{villageDestroy, villageSkip}},
		"both":               {withGoblin(villageField, 0)[:2], []engine.SpellRef{enemySpell}, []engine.ChoiceOption{villageSummon, villageDestroy, villageSkip}},
		"neither (re-check)": {villageField, []engine.SpellRef{enemySpell}, nil},
	}
	for name, tc := range cases {
		api := &recAPI{step: "pick", ownField: tc.field, spellCards: tc.spells, maxField: 3}
		got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn)
		if len(got) == 0 && len(tc.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: options %+v, want %+v", name, got, tc.want)
		}
	}
}

func TestGoblinVillageActivateOffersPublicPick(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{}
	r.OnActivate(api, 0, pool["goblin_village"], cards.TriggerPerTurn)
	if !reflect.DeepEqual(api.offered, []offerRec{{"pick", false, false}}) {
		t.Fatalf("offers %+v, want one public pick", api.offered)
	}
	for id, want := range map[string][]offerRec{
		"summon":  {{"card", true, false}},
		"destroy": {{"sac", false, false}},
		"skip":    nil,
	} {
		api := &recAPI{step: "pick"}
		r.OnChoice(api, 0, pool["goblin_village"], cards.TriggerPerTurn, id)
		if !reflect.DeepEqual(api.offered, want) {
			t.Errorf("%s: offers %+v, want %+v", id, api.offered, want)
		}
	}
}

// TestGoblinVillageSacrificeOptions: only own Goblin-faction units are offered (never a token or
// another faction); the list drops when no enemy spell is left.
func TestGoblinVillageSacrificeOptions(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["goblin_village"]
	field := []engine.FieldUnit{
		{Slot: 0, ID: "goblin_token", Name: "Goblin", DEF: 1}, // a token: faction ""
		{Slot: 1, ID: "goblin_warrior", Name: "Goblin Warrior", DEF: 2, Faction: "goblin"},
		{Slot: 2, ID: "treant", Name: "Treant", DEF: 4, Faction: "forest"},
	}
	api := &recAPI{step: "sac", ownField: field, spellCards: []engine.SpellRef{ownSpell, enemySpell}}
	got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn)
	want := []engine.ChoiceOption{{ID: "sac:1", Label: "Goblin Warrior (ô 2)", LabelEN: "Goblin Warrior (slot 2)", Card: "goblin_warrior"}, villageSkip}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	api.spellCards = []engine.SpellRef{ownSpell}
	if got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn); len(got) != 0 {
		t.Fatalf("options %+v with only an own spell, want none", got)
	}
	api.spellCards = []engine.SpellRef{enemySpell}
	api.ownField = field[:1]
	if got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn); len(got) != 0 {
		t.Fatalf("options %+v with only a token, want none", got)
	}
	api = &recAPI{step: "sac"}
	r.OnChoice(api, 0, card, cards.TriggerPerTurn, "sac:1")
	if !reflect.DeepEqual(api.offered, []offerRec{{"spell:1", false, false}}) || len(api.slotSacrificed) != 0 {
		t.Fatalf("offers %+v sacrificed %v, want the spell step and nothing paid yet", api.offered, api.slotSacrificed)
	}
}

// TestGoblinVillageSpellOptions: only the opponent's spells are offered (never the owner's own);
// the step drops when the chosen Goblin left its slot or no enemy spell is left.
func TestGoblinVillageSpellOptions(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["goblin_village"]
	field := withGoblin(villageField, 1)
	api := &recAPI{step: "spell:1", ownField: field, spellCards: []engine.SpellRef{ownSpell, {Player: 0, Zone: "0", ID: "iron_sword", Name: "Iron Sword"}, enemySpell, enemyEnv}}
	got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn)
	want := []engine.ChoiceOption{{ID: "p1:1", Label: "Iron Sword (đối thủ)", LabelEN: "Iron Sword (opponent)", Card: "iron_sword"}, {ID: "p1:env", Label: "Ancient Forest (đối thủ)", LabelEN: "Ancient Forest (opponent)", Card: "ancient_forest"}, villageSkip}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	// Seat 1 owning the village: seat 0's spells are the enemy ones.
	got = r.ChoiceOptions(api, 1, card, cards.TriggerPerTurn)
	want = []engine.ChoiceOption{{ID: "p0:env", Label: "Goblin Village (đối thủ)", LabelEN: "Goblin Village (opponent)", Card: "goblin_village"}, {ID: "p0:0", Label: "Iron Sword (đối thủ)", LabelEN: "Iron Sword (opponent)", Card: "iron_sword"}, villageSkip}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("seat 1: options %+v, want %+v", got, want)
	}
	for name, a := range map[string]*recAPI{
		"goblin gone":    {step: "spell:1", ownField: villageField, spellCards: []engine.SpellRef{enemySpell}},
		"no enemy spell": {step: "spell:1", ownField: field, spellCards: []engine.SpellRef{ownSpell}},
	} {
		if got := r.ChoiceOptions(a, 0, card, cards.TriggerPerTurn); len(got) != 0 {
			t.Errorf("%s: options %+v, want none", name, got)
		}
	}
}

// TestGoblinVillageLabelsFaceDownTrapWithoutName: an opponent's set trap is offered by its zone
// ("Lá úp (ô N)", as Gust labels it), never by a name; ctx.spell_cards() already blanks it.
func TestGoblinVillageLabelsFaceDownTrapWithoutName(t *testing.T) {
	pool, r := loadReal(t)
	card := pool["goblin_village"]
	faceDown := engine.SpellRef{Player: 1, Zone: "2", FaceDown: true}
	api := &recAPI{step: "spell:1", ownField: withGoblin(villageField, 1), spellCards: []engine.SpellRef{enemySpell, faceDown}}
	got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn)
	want := []engine.ChoiceOption{{ID: "p1:1", Label: "Iron Sword (đối thủ)", LabelEN: "Iron Sword (opponent)", Card: "iron_sword"}, {ID: "p1:2", Label: "Lá úp (ô 3) (đối thủ)", LabelEN: "Face-down (slot 3) (opponent)"}, villageSkip}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options %+v, want %+v", got, want)
	}
	// A face-down trap alone still opens the destroy branch.
	api = &recAPI{step: "pick", ownField: withGoblin(villageField, 0), spellCards: []engine.SpellRef{faceDown}, maxField: 3}
	if got := r.ChoiceOptions(api, 0, card, cards.TriggerPerTurn); !reflect.DeepEqual(got, []engine.ChoiceOption{villageDestroy, villageSkip}) {
		t.Fatalf("pick options %+v with only a face-down enemy trap", got)
	}
}

// TestGoblinVillageSacrificesThenDestroys: the answer of the spell step pays the Goblin, then
// destroys the chosen spell; skip pays nothing.
func TestGoblinVillageSacrificesThenDestroys(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	card := pool["goblin_village"]
	api := &recAPI{step: "spell:2"}
	r.OnChoice(api, 0, card, cards.TriggerPerTurn, "p1:env")
	if !slices.Equal(api.slotSacrificed, []int{2}) || !slices.Equal(api.destroyed, []string{"1:env"}) || l.text() != "" {
		t.Fatalf("sacrificed %v destroyed %v log %q", api.slotSacrificed, api.destroyed, l.text())
	}
	api = &recAPI{step: "spell:2"}
	r.OnChoice(api, 0, card, cards.TriggerPerTurn, "skip")
	if len(api.slotSacrificed) != 0 || len(api.destroyed) != 0 {
		t.Fatalf("skip paid: %v %v", api.slotSacrificed, api.destroyed)
	}
	// A refused sacrifice stops the effect before the destroy.
	api = &recAPI{step: "spell:2", sacrificeSlotErr: errors.New("slot 2 is empty")}
	r.OnChoice(api, 0, card, cards.TriggerPerTurn, "p1:env")
	if len(api.destroyed) != 0 || l.text() == "" {
		t.Fatalf("destroyed %v after a refused sacrifice, log %q", api.destroyed, l.text())
	}
}

// TestGoblinVillageCardStepRechecksRoom: the private card step drops when the field filled.
func TestGoblinVillageCardStepRechecksRoom(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{step: "card", private: true, hand: []engine.Card{pool["goblin_scout"]}}
	if got := r.ChoiceOptions(api, 0, pool["goblin_village"], cards.TriggerPerTurn); len(got) != 0 {
		t.Fatalf("options %+v with no free slot, want none", got)
	}
	api.free = []int{2}
	got := r.ChoiceOptions(api, 0, pool["goblin_village"], cards.TriggerPerTurn)
	want := []engine.ChoiceOption{{ID: "card:goblin_scout", Label: "Goblin Scout", LabelEN: "Goblin Scout", Card: "goblin_scout"}, villageSkip}
	if !reflect.DeepEqual(got, want) || len(api.handMatches) != 1 || api.handMatches[0] != (engine.Presence{Faction: "goblin"}) {
		t.Fatalf("options %+v matches %+v", got, api.handMatches)
	}
}

// TestGoblinVillageStepIDsFitCap: every Goblin-faction monster id fits the longest step id,
// "stance:<id>:<slot>" (32 chars).
func TestGoblinVillageStepIDsFitCap(t *testing.T) {
	pool, _ := loadReal(t)
	for id, c := range pool {
		if c.Faction != "goblin" || c.IsSpell() {
			continue
		}
		if n := len(fmt.Sprintf("stance:%s:%d", id, engine.DefaultRuleset().MaxField-1)); n > 32 {
			t.Errorf("step id for %q is %d chars, want at most 32", id, n)
		}
	}
}

// cast plays seat's first hand card with this id as a spell.
func (p *play) cast(seat engine.PlayerID, id string) {
	i := slices.IndexFunc(p.g.View(seat).Me.Hand, func(c engine.Card) bool { return c.ID == id })
	if i < 0 && p.err == nil {
		p.err = fmt.Errorf("no %s in seat %d's hand", id, seat)
	}
	p.do(seat, fmt.Sprintf("cast:%d", i))
}

// needHand fails the seed unless seat 0's hand holds every id.
func needHand(p *play, ids ...string) {
	for _, id := range ids {
		if p.err == nil && handIndex(p.g, id) < 0 {
			p.err = fmt.Errorf("no %s in hand", id)
		}
	}
}

func fill(d []engine.Card, c engine.Card, n int) []engine.Card {
	for len(d) < n {
		d = append(d, c)
	}
	return d
}

// TestGoblinVillageSummonInGame: cast the village, activate it, take the summon branch; the
// private step offers the hand's Goblins except King and Queen (and never the spell itself),
// then a slot and a stance; the turn's summon stays unused.
func TestGoblinVillageSummonInGame(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := fill([]engine.Card{pool["goblin_village"], pool["goblin_village"], pool["goblin_scout"], pool["goblin_king"], pool["goblin_queen"]}, ogre, 10)
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		needHand(p, "goblin_village", "goblin_scout", "goblin_king", "goblin_queen")
		p.cast(0, "goblin_village")
	}, always)
	mustApply(t, g, 0, "activate:env")
	d := g.View(0).Decision
	if d == nil || d.Private || d.Card.ID != "goblin_village" || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{villageSummon, villageSkip}) {
		t.Fatalf("pick decision %+v", d)
	}
	mustApply(t, g, 0, "choose:summon")
	d = g.View(0).Decision
	if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "card:goblin_scout", Label: "Goblin Scout", LabelEN: "Goblin Scout", Card: "goblin_scout"}, villageSkip}) {
		t.Fatalf("card decision %+v", d)
	}
	mustApply(t, g, 0, "choose:card:goblin_scout")
	mustApply(t, g, 0, "choose:slot:1")
	mustApply(t, g, 0, "choose:defense")
	v := g.View(0)
	if u := v.Me.Field[1]; u == nil || u.Card.ID != "goblin_scout" || u.Stance != engine.StanceDefense || v.Decision != nil {
		t.Fatalf("slot 1 %+v decision %+v", u, v.Decision)
	}
	if !hasSummon(actionIDs(g.LegalActions(0))) || legalHas(g, "activate:env") || !v.Me.EnvActivated || l.text() != "" {
		t.Fatalf("legal %v env used %v log %q", actionIDs(g.LegalActions(0)), v.Me.EnvActivated, l.text())
	}
}

// TestGoblinVillageNoGoblinInHandOnlySkip: the private step opens with no Goblin in hand, holding
// only Bỏ qua.
func TestGoblinVillageNoGoblinInHandOnlySkip(t *testing.T) {
	pool, r := loadReal(t)
	d0 := fill([]engine.Card{pool["goblin_village"], pool["goblin_king"]}, ogre, 10)
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		needHand(p, "goblin_village", "goblin_king")
		p.cast(0, "goblin_village")
	}, always)
	mustApply(t, g, 0, "activate:env")
	mustApply(t, g, 0, "choose:summon")
	d := g.View(0).Decision
	if d == nil || !d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{villageSkip}) {
		t.Fatalf("decision %+v, want a private step with only skip", d)
	}
	if d1 := g.View(1).Decision; d1 == nil || len(d1.Options) != 0 {
		t.Fatalf("opponent sees %+v", d1)
	}
	mustApply(t, g, 0, "choose:skip")
	if g.View(0).Decision != nil || g.View(0).Me.Field[0] != nil {
		t.Fatal("skip did something")
	}
}

// TestGoblinVillageDestroyInGame: the destroy branch sacrifices the chosen Goblin, then destroys
// the opponent's environment; the owner's own village is never offered.
func TestGoblinVillageDestroyInGame(t *testing.T) {
	pool, r := loadReal(t)
	l := &logs{}
	r.logf = l.logf
	d0 := fill([]engine.Card{pool["goblin_village"], pool["goblin_warrior"]}, ogre, 10)
	d1 := fill([]engine.Card{pool["ancient_forest"]}, brute, 10)
	g := elfGame(t, r, d0, d1, 30, func(p *play) {
		needHand(p, "goblin_village", "goblin_warrior")
		p.summon(0, "goblin_warrior", 0)
		p.cast(0, "goblin_village")
		p.do(0, "end_turn")
		p.cast(1, "ancient_forest")
		p.do(1, "end_turn")
	}, always)
	mustApply(t, g, 0, "activate:env")
	d := g.View(0).Decision
	if d == nil || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{villageSummon, villageDestroy, villageSkip}) {
		t.Fatalf("pick decision %+v", d)
	}
	mustApply(t, g, 0, "choose:destroy")
	if d := g.View(0).Decision; d == nil || d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "sac:0", Label: "Goblin Warrior (ô 1)", LabelEN: "Goblin Warrior (slot 1)", Card: "goblin_warrior"}, villageSkip}) {
		t.Fatalf("sac decision %+v", d)
	}
	mustApply(t, g, 0, "choose:sac:0")
	d = g.View(0).Decision
	if d == nil || d.Private || !reflect.DeepEqual(d.Options, []engine.ChoiceOption{{ID: "p1:env", Label: "Ancient Forest (đối thủ)", LabelEN: "Ancient Forest (opponent)", Card: "ancient_forest"}, villageSkip}) {
		t.Fatalf("spell decision %+v", d)
	}
	if g.View(0).Me.Field[0] == nil {
		t.Fatal("the Goblin was paid before the spell was chosen")
	}
	evs := mustApply(t, g, 0, "choose:p1:env")
	got := eventTypes(evs)
	si, di := slices.Index(got, engine.EvSacrifice), slices.Index(got, engine.EvDestroy)
	if si < 0 || di < 0 || si > di {
		t.Fatalf("events %v, want the sacrifice before the destroy", got)
	}
	v := g.View(0)
	if v.Me.Field[0] != nil || v.Opponent.Env != nil || v.Me.Env == nil || v.Me.Env.ID != "goblin_village" || l.text() != "" {
		t.Fatalf("field %v opp env %v own env %v log %q", v.Me.Field[0], v.Opponent.Env, v.Me.Env, l.text())
	}
}

// TestGoblinVillageDestroyCancelCostsNothing: skipping the spell step keeps the Goblin.
func TestGoblinVillageDestroyCancelCostsNothing(t *testing.T) {
	pool, r := loadReal(t)
	d0 := fill([]engine.Card{pool["goblin_village"], pool["goblin_warrior"]}, ogre, 10)
	d1 := fill([]engine.Card{pool["ancient_forest"]}, brute, 10)
	g := elfGame(t, r, d0, d1, 30, func(p *play) {
		needHand(p, "goblin_village", "goblin_warrior")
		p.summon(0, "goblin_warrior", 0)
		p.cast(0, "goblin_village")
		p.do(0, "end_turn")
		p.cast(1, "ancient_forest")
		p.do(1, "end_turn")
	}, always)
	mustApply(t, g, 0, "activate:env")
	mustApply(t, g, 0, "choose:destroy")
	mustApply(t, g, 0, "choose:sac:0")
	mustApply(t, g, 0, "choose:skip")
	v := g.View(0)
	if v.Decision != nil || v.Me.Field[0] == nil || v.Opponent.Env == nil {
		t.Fatalf("decision %+v field %v opp env %v", v.Decision, v.Me.Field[0], v.Opponent.Env)
	}
}

// TestEnvActivateUnitCallsFail: through the real sandbox, an environment's activation and its
// decision refuse every unit-bound call (a script error caught by pcall) or answer a documented
// no-op (counter 0, self_slot -1, end_attacks nothing), and nothing panics.
func TestEnvActivateUnitCallsFail(t *testing.T) {
	const src = `
local function must_fail(name, f, ...)
  if pcall(f, ...) then error(name .. " succeeded without a unit") end
end
local function unit_calls(ctx)
  must_fail("add_atk", ctx.add_atk, 1)
  must_fail("grant_extra_attack", ctx.grant_extra_attack)
  must_fail("add_counter", ctx.add_counter, "growth")
  must_fail("summon_self", ctx.summon_self, 1, "attack")
  must_fail("sacrifice_self", ctx.sacrifice_self)
  if ctx.counter("growth") ~= 0 then error("counter answered") end
end
function can_activate(ctx) return true end
function on_activate(ctx)
  unit_calls(ctx)
  ctx.end_attacks()
  ctx.offer{}
end
function choice_options(ctx)
  if ctx.self_slot ~= -1 and ctx.self_slot ~= nil then error("self_slot " .. tostring(ctx.self_slot)) end
  return { { id = "go", label = "Go", label_en = "Go" } }
end
function on_choice(ctx, id)
  unit_calls(ctx)
  must_fail("add_counter slot", ctx.add_counter, "growth", 0)
  must_fail("end_attacks", ctx.end_attacks)
  if ctx.self_slot ~= -1 and ctx.self_slot ~= nil then error("self_slot " .. tostring(ctx.self_slot)) end
  ctx.draw(ctx.owner, 1)
end
`
	r, l := loadTriggers(t, src, cards.TriggerPerTurn)
	env := engine.Card{ID: "probe", Name: "Probe", Type: engine.CardTypeSpell, Spell: engine.SpellEnvironment, Effects: []engine.Effect{{Trigger: cards.TriggerPerTurn}}}
	d0 := fill([]engine.Card{env, victim}, ogre, 10)
	g := elfGame(t, r, d0, cardsOf(brute, 10), 30, func(p *play) {
		p.summon(0, "victim", 0)
		p.cast(0, "probe")
	}, always)
	mustApply(t, g, 0, "activate:env")
	hand := len(g.View(0).Me.Hand)
	evs := mustApply(t, g, 0, "choose:go")
	v := g.View(0)
	// The on_choice draw proves the script ran to its end; the unit in slot 0 is untouched.
	if l.text() != "" || len(v.Me.Hand) != hand+1 {
		t.Fatalf("log %q hand %d -> %d", l.text(), hand, len(v.Me.Hand))
	}
	u := v.Me.Field[0]
	if u == nil || u.ATKBonus != 0 || u.ExtraAttacks != 0 || len(u.Counters) != 0 || slices.Contains(eventTypes(evs), engine.EvSacrifice) {
		t.Fatalf("unit %+v events %v", u, eventTypes(evs))
	}
}
