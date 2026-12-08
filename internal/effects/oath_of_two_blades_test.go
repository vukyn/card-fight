package effects

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
)

// EFX-093: Oath of Two Blades / Lời Thề Song Kiếm.

const oathText = "Only while your HP is above 5: pay 5 HP, send 1 Elite Swordsman and 1 Dark Knight from your hand or field to the graveyard, then Special Summon 1 Knight Commander from your hand or deck. You skip your Battle phase this turn."

func TestOathOfTwoBladesData(t *testing.T) {
	pool, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	c, m := pool["oath_of_two_blades"], meta["oath_of_two_blades"]
	if c.Name != "Oath of Two Blades" || m.NameVI != "Lời Thề Song Kiếm" || m.Series.Code != "BAS" || m.No != 51 || m.Rarity != "epic" ||
		c.Faction != "knight" || c.Spell != engine.SpellInstant || !slices.Equal(c.Tags, []string{"oath"}) {
		t.Errorf("identity: %q %q %s %d %q %q %q %v", c.Name, m.NameVI, m.Series.Code, m.No, m.Rarity, c.Faction, c.Spell, c.Tags)
	}
	want := []engine.Effect{{Trigger: cards.TriggerCast, Text: oathText}}
	if !slices.Equal(c.Effects, want) || m.Effects == nil || m.Effects.Script != "oath_of_two_blades.lua" {
		t.Errorf("effects %+v meta %+v", c.Effects, m.Effects)
	}
	if kc := pool["knight_commander"]; !kc.NoSpecialSummon || kc.SpecialByTag != "oath" {
		t.Errorf("knight commander no_special_summon %v special_by_tag %q", kc.NoSpecialSummon, kc.SpecialByTag)
	}
}

// oathSetup is one Oath scenario: seat 0's hand holds hand (ids), its deck still holds deck (ids),
// field summons these ids (free copies, one per turn, slots 0, 1, ...) before the cast.
type oathSetup struct {
	hp, maxField int
	hand, deck   []string
	field        []string
}

// oathGame searches seeds for a game where seat 0, in Main 1 of turn 3 or later, has the setup's
// field and hand, and the deck cards still in the deck.
func oathGame(t *testing.T, s oathSetup) *engine.Game {
	t.Helper()
	pool, r := loadReal(t)
	card := func(id string) engine.Card {
		if id == "knight_commander" || id == "oath_of_two_blades" {
			return pool[id]
		}
		return free(pool, id)
	}
	var d0 []engine.Card
	for _, ids := range [][]string{s.hand, s.deck, s.field} {
		for _, id := range ids {
			d0 = append(d0, card(id))
		}
	}
	d0 = fill(d0, ogre, 16)
	rules := engine.DefaultRuleset()
	rules.StartHand = len(s.hand) + len(s.field) + 2
	rules.MaxHand = 12
	rules.DeckMin, rules.DeckMax = len(d0), len(d0)
	if s.hp > 0 {
		rules.StartHP = s.hp
	}
	if s.maxField > 0 {
		rules.MaxField = s.maxField
	}
	for seed := int64(1); seed < 20000; seed++ {
		g, err := engine.New(rules, [2][]engine.Card{d0, cardsOf(victim, 16)}, seed, engine.WithEffects(r))
		if err != nil {
			t.Fatal(err)
		}
		enginetest.Start(t, g)
		if g.Current() != 0 {
			continue
		}
		p := &play{g: g}
		needHand(p, s.field...)
		for slot, id := range s.field {
			p.summon(0, id, slot)
			p.nextTurn()
		}
		if len(s.field) == 0 {
			p.nextTurn()
		}
		if p.err != nil {
			continue
		}
		v := g.View(0)
		ok := true
		for _, id := range s.hand {
			if countID(v.Me.Hand, id) < countID(cardsByID(s.hand), id) {
				ok = false
			}
		}
		for _, id := range s.deck {
			if countID(v.Me.Hand, id) > countID(cardsByID(s.hand), id) {
				ok = false // a deck card was drawn
			}
		}
		if ok {
			return g
		}
	}
	t.Fatal("no seed plays the scenario")
	return nil
}

func cardsByID(ids []string) []engine.Card {
	out := make([]engine.Card, len(ids))
	for i, id := range ids {
		out[i] = engine.Card{ID: id}
	}
	return out
}

func canCastOath(g *engine.Game) bool {
	i := handIdx(g, "oath_of_two_blades")
	return i >= 0 && slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == fmt.Sprintf("cast:%d", i) })
}

// castOath casts the spell and skips the opponent's empty chain window; it returns every event.
func castOath(t *testing.T, g *engine.Game) []engine.Event {
	t.Helper()
	if !canCastOath(g) {
		t.Fatalf("oath not castable; legal %v", g.LegalActions(0))
	}
	evs := mustApply(t, g, 0, fmt.Sprintf("cast:%d", handIdx(g, "oath_of_two_blades")))
	return append(evs, enginetest.SkipEmptyChainWindows(t, g)...)
}

func oathOptionIDs(g *engine.Game, seat engine.PlayerID) []string {
	var out []string
	for _, o := range options(g, seat) {
		out = append(out, o.ID)
	}
	return out
}

// answer chooses id and returns the events.
func answer(t *testing.T, g *engine.Game, id string) []engine.Event {
	t.Helper()
	return mustApply(t, g, 0, "choose:"+id)
}

// placeCommander answers the placement steps (slot when asked, then attack).
func placeCommander(t *testing.T, g *engine.Game, slot int) []engine.Event {
	t.Helper()
	var evs []engine.Event
	if d := g.View(0).Decision; d != nil && d.Window == "place" && hasOption(d, fmt.Sprintf("slot:%d", slot)) {
		evs = append(evs, answer(t, g, fmt.Sprintf("slot:%d", slot))...)
	}
	if d := g.View(0).Decision; d != nil && d.Window == "place" && hasOption(d, "attack") {
		evs = append(evs, answer(t, g, "attack")...)
	}
	return evs
}

func commanderSlot(g *engine.Game) int {
	return slices.IndexFunc(g.View(0).Me.Field, func(u *engine.Unit) bool { return u != nil && u.Card.ID == "knight_commander" })
}

func graveIDs(g *engine.Game) []string {
	var out []string
	for _, c := range g.View(0).Me.Discard {
		out = append(out, c.ID)
	}
	return out
}

// oathEvents keeps the cost, battle_skip, discard, sacrifice and summon events, as "type:card".
func oathEvents(evs []engine.Event) []string {
	var out []string
	for _, e := range evs {
		switch e.Type {
		case engine.EvCost, engine.EvBattleSkip, engine.EvDiscard, engine.EvSacrifice, engine.EvSummon:
			id := ""
			if e.Card != nil {
				id = e.Card.ID
			}
			out = append(out, string(e.Type)+":"+id)
		}
	}
	return out
}

func noToBattle(g *engine.Game) bool {
	return !slices.ContainsFunc(g.LegalActions(0), func(a engine.Action) bool { return a.ID == "to_battle" })
}

func TestOathFromHandAllInHand(t *testing.T) {
	g := oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight", "knight_commander"}})
	hp := g.View(0).Me.HP
	evs := castOath(t, g)
	// No material on the field: no material step; the Commander step opens (private).
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"hand"}) {
		t.Fatalf("commander options %v, want [hand]", got)
	}
	if d := g.View(1).Decision; d == nil || len(d.Options) != 0 {
		t.Fatalf("opponent sees %+v, want the decision with no options", d)
	}
	evs = append(evs, answer(t, g, "hand")...)
	evs = append(evs, placeCommander(t, g, 0)...)
	if commanderSlot(g) < 0 || g.View(0).Me.HP != hp-5 {
		t.Fatalf("field %+v hp %d", g.View(0).Me.Field, g.View(0).Me.HP)
	}
	want := []string{"cost:", "battle_skip:oath_of_two_blades", "discard:elite_swordsman", "discard:dark_knight", "summon:knight_commander"}
	if got := oathEvents(evs); !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	grave := graveIDs(g)
	for _, id := range []string{"elite_swordsman", "dark_knight", "oath_of_two_blades"} {
		if !slices.Contains(grave, id) {
			t.Fatalf("graveyard %v lacks %s", grave, id)
		}
	}
	if !noToBattle(g) {
		t.Fatal("to_battle still legal")
	}
}

func TestOathCommanderFromDeck(t *testing.T) {
	g := oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight"}, deck: []string{"knight_commander"}})
	castOath(t, g)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"deck"}) {
		t.Fatalf("commander options %v, want [deck]", got)
	}
	evs := answer(t, g, "deck")
	evs = append(evs, placeCommander(t, g, 0)...)
	if commanderSlot(g) < 0 {
		t.Fatalf("no commander: %+v", g.View(0).Me.Field)
	}
	if slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvSummon && e.From == "deck" }) == false {
		t.Fatal("no summon from the deck")
	}
}

func TestOathCommanderHandOrDeckChoice(t *testing.T) {
	g := oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight", "knight_commander"}, deck: []string{"knight_commander"}})
	castOath(t, g)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"hand", "deck"}) {
		t.Fatalf("commander options %v, want [hand deck]", got)
	}
	answer(t, g, "deck")
	placeCommander(t, g, 0)
	if commanderSlot(g) < 0 || handIdx(g, "knight_commander") < 0 {
		t.Fatalf("commander from the deck, the hand copy stays: field %+v hand %+v", g.View(0).Me.Field, g.View(0).Me.Hand)
	}
}

func TestOathMaterialsFromField(t *testing.T) {
	g := oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "knight_commander"}, field: []string{"elite_swordsman", "dark_knight"}})
	evs := castOath(t, g)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"slot:0"}) {
		t.Fatalf("elite options %v, want [slot:0]", got)
	}
	evs = append(evs, answer(t, g, "slot:0")...)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"slot:1"}) {
		t.Fatalf("dark knight options %v, want [slot:1]", got)
	}
	evs = append(evs, answer(t, g, "slot:1")...)
	evs = append(evs, answer(t, g, "hand")...)
	evs = append(evs, placeCommander(t, g, 0)...)
	want := []string{"cost:", "battle_skip:oath_of_two_blades", "sacrifice:elite_swordsman", "sacrifice:dark_knight", "summon:knight_commander"}
	if got := oathEvents(evs); !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
	if commanderSlot(g) < 0 {
		t.Fatalf("no commander: %+v", g.View(0).Me.Field)
	}
}

func TestOathMixedMaterials(t *testing.T) {
	// Elite Swordsman on the field, Dark Knight only in the hand: one material step, then the Commander's.
	g := oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "dark_knight", "knight_commander"}, field: []string{"elite_swordsman"}})
	evs := castOath(t, g)
	evs = append(evs, answer(t, g, "slot:0")...)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"hand"}) {
		t.Fatalf("after the elite, options %v, want the commander's [hand]", got)
	}
	evs = append(evs, answer(t, g, "hand")...)
	evs = append(evs, placeCommander(t, g, 0)...)
	want := []string{"cost:", "battle_skip:oath_of_two_blades", "sacrifice:elite_swordsman", "discard:dark_knight", "summon:knight_commander"}
	if got := oathEvents(evs); !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}

	// Dark Knight on the field, Elite Swordsman only in the hand.
	g = oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "knight_commander"}, field: []string{"dark_knight"}})
	evs = castOath(t, g)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"slot:0"}) {
		t.Fatalf("dark knight options %v", got)
	}
	evs = append(evs, answer(t, g, "slot:0")...)
	evs = append(evs, answer(t, g, "hand")...)
	evs = append(evs, placeCommander(t, g, 0)...)
	want = []string{"cost:", "battle_skip:oath_of_two_blades", "discard:elite_swordsman", "sacrifice:dark_knight", "summon:knight_commander"}
	if got := oathEvents(evs); !slices.Equal(got, want) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

func TestOathPlayerChoosesMaterialSource(t *testing.T) {
	g := oathGame(t, oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight", "knight_commander"}, field: []string{"elite_swordsman", "dark_knight"}})
	castOath(t, g)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"slot:0", "hand"}) {
		t.Fatalf("elite options %v, want [slot:0 hand]", got)
	}
	if d := g.View(1).Decision; d == nil || len(d.Options) != 0 {
		t.Fatalf("opponent sees %+v", d)
	}
	answer(t, g, "hand")
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"slot:1", "hand"}) {
		t.Fatalf("dark knight options %v, want [slot:1 hand]", got)
	}
	answer(t, g, "slot:1")
	answer(t, g, "hand")
	placeCommander(t, g, 1)
	v := g.View(0)
	if v.Me.Field[0] == nil || v.Me.Field[0].Card.ID != "elite_swordsman" || commanderSlot(g) != 1 {
		t.Fatalf("field %+v, want the field Elite kept and the Commander in slot 1", v.Me.Field)
	}
	if countID(v.Me.Hand, "dark_knight") != 1 || countID(v.Me.Hand, "elite_swordsman") != 0 {
		t.Fatalf("hand %+v", v.Me.Hand)
	}
}

func TestOathFullFieldNeedsAFieldMaterial(t *testing.T) {
	// A full field with Elite Swordsman on it: the hand Elite is not offered (no Dark Knight on the
	// field to free a slot), so the slot frees and the Commander lands.
	g := oathGame(t, oathSetup{maxField: 2, hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight", "knight_commander"}, field: []string{"elite_swordsman", "ogre"}})
	castOath(t, g)
	if got := oathOptionIDs(g, 0); !slices.Equal(got, []string{"slot:0"}) {
		t.Fatalf("elite options %v, want only [slot:0]", got)
	}
	answer(t, g, "slot:0")
	answer(t, g, "hand")
	placeCommander(t, g, 0)
	if commanderSlot(g) != 0 {
		t.Fatalf("field %+v", g.View(0).Me.Field)
	}
	// A full field with every material in the hand: not castable.
	g = oathGame(t, oathSetup{maxField: 2, hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight", "knight_commander"}, field: []string{"ogre", "ogre"}})
	if canCastOath(g) {
		t.Fatal("castable with a full field and no field material")
	}
}

func TestOathGate(t *testing.T) {
	all := []string{"oath_of_two_blades", "elite_swordsman", "dark_knight", "knight_commander"}
	cases := []struct {
		name string
		s    oathSetup
		want bool
	}{
		{"ready", oathSetup{hp: 6, hand: all}, true},
		{"hp 5", oathSetup{hp: 5, hand: all}, false},
		{"no commander", oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "dark_knight"}}, false},
		{"no elite", oathSetup{hand: []string{"oath_of_two_blades", "dark_knight", "knight_commander"}}, false},
		{"no dark knight", oathSetup{hand: []string{"oath_of_two_blades", "elite_swordsman", "knight_commander"}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := oathGame(t, c.s)
			if got := canCastOath(g); got != c.want {
				t.Fatalf("castable %v, want %v", got, c.want)
			}
		})
	}
}

// TestOathRevivesStillRefuseCommander: Blood Resurrection's gate still finds nothing to revive when
// the graveyard holds only the Commander (it keeps no_special_summon; special_by_tag is for oath cards).
func TestOathRevivesStillRefuseCommander(t *testing.T) {
	pool, r := loadReal(t)
	api := &recAPI{phase: engine.PhaseMain1, hp: 30, maxField: 3, graveCards: []engine.Card{pool["knight_commander"]}}
	if r.CanCast(api, 0, pool["blood_resurrection"]) {
		t.Fatal("Blood Resurrection can revive the Commander")
	}
}
