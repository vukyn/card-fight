package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// RUL-022: Khắc nhập, two own monsters in one slot. The top keeps its card; the material adds its
// printed ATK and DEF, has no effects, and leaves with the top.

// mergeGame is seat 0's turn 3 with a 3/3 "top" (Bị phá and Xuống mộ effects) in slot 0 and a 2/4
// "mat" in slot 1; a recorder fake logs the effect hooks.
func mergeGame(t *testing.T) (*Game, *battleDestroyFake) {
	t.Helper()
	g := setup(t)
	f := &battleDestroyFake{castFake: newCastFake("top", "mat", "victim"), gate: false}
	g.effects = f
	both := []Effect{{Trigger: "destroyed", Text: "x"}, {Trigger: "graveyard", Text: "x"}}
	top, mat := bdMonster("top", 3, 3), bdMonster("mat", 2, 4)
	top.Card.Effects, mat.Card.Effects = both, both
	g.setField(0, top, mat)
	g.forcePhase(PhaseMain1)
	return g, f
}

func mustMerge(t *testing.T, g *Game, top, material int) {
	t.Helper()
	if err := castAPI(g, hookChoice, TriggerCast).Merge(top, material); err != nil {
		t.Fatal(err)
	}
}

func TestMergeMovesMaterialUnderTop(t *testing.T) {
	g, _ := mergeGame(t)
	top := g.fields[0][0]
	top.ATKBonus, top.Counters = 1, map[string]int{"good": 1}
	g.log = nil
	mustMerge(t, g, 0, 1)
	if g.fields[0][1] != nil || g.fields[0][0] != top || top.Material == nil || top.Material.ID != "mat" {
		t.Fatalf("field %v material %v", fieldIDs(g, 0), top.Material)
	}
	if top.ATKBonus != 1 || top.Counters["good"] != 1 || top.Card.ID != "top" {
		t.Fatal("the top lost something")
	}
	if len(g.log) != 1 {
		t.Fatalf("events %v", typesOf(g.log))
	}
	e := g.log[0]
	if e.Type != EvMerge || e.Player != 0 || e.Card.ID != "top" || *e.Slot != 0 || e.Target.ID != "mat" || *e.TargetSlot != 1 {
		t.Fatalf("merge event %+v", e)
	}
	if len(g.discard[0]) != 0 || len(g.hands[0]) != 0 {
		t.Fatal("the material must go nowhere")
	}
}

func TestMergeFiresNoEffectsAndDetachesEquips(t *testing.T) {
	g, f := mergeGame(t)
	g.spells[0][0] = &SpellSlot{Card: Card{ID: "sword", Name: "Sword", Type: CardTypeSpell, Spell: SpellEquip}, EquipTo: 1}
	g.spells[0][1] = &SpellSlot{Card: Card{ID: "sword2", Name: "Sword2", Type: CardTypeSpell, Spell: SpellEquip}, EquipTo: 0}
	g.fields[0][1].ATKBonus, g.fields[0][1].DEFBonus = 2, 2
	mustMerge(t, g, 0, 1)
	g.resolveQueued()
	if len(f.order) != 0 {
		t.Fatalf("effects fired: %v", f.order)
	}
	if g.spells[0][0] != nil || g.spells[0][1] == nil || g.spells[0][1].EquipTo != 0 {
		t.Fatal("only the material's equip leaves; the top's stays")
	}
	if !slices.ContainsFunc(g.discard[0], func(c Card) bool { return c.ID == "sword" }) {
		t.Fatal("the material's equip is not in the graveyard")
	}
	// Bonuses on the material are lost: its printed stats only.
	if g.effectiveATK(0, 0) != 5 || g.effectiveDEF(0, 0) != 7 {
		t.Fatalf("stats %d/%d", g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
}

func TestMergeStatsInBattleAndViews(t *testing.T) {
	g, _ := mergeGame(t)
	g.setField(1, bdMonster("victim", 1, 4))
	mustMerge(t, g, 0, 1)
	if g.effectiveATK(0, 0) != 5 || g.effectiveDEF(0, 0) != 7 {
		t.Fatalf("stats %d/%d", g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
	for _, v := range []PlayerView{g.View(0), g.View(1)} {
		side := v.Me
		if v.You == 1 {
			side = v.Opponent
		}
		u := side.Field[0]
		if u.Material == nil || u.Material.ID != "mat" || u.Card.ATK+u.ATKBonus+u.ATKAura != 5 || u.Card.DEF+u.DEFBonus+u.DEFAura != 7 {
			t.Fatalf("view unit %+v", u)
		}
	}
	if v := StripPrinting(g.View(0)); v.Me.Field[0].Material == nil {
		t.Fatal("StripPrinting drops the material")
	}
	g.forcePhase(PhaseBattle)
	// 3 ATK alone could not break DEF 4; the material's 2 can.
	apply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil {
		t.Fatal("the merged unit's combined ATK did not win the battle")
	}
}

func TestMergeStatsCapped(t *testing.T) {
	g, _ := mergeGame(t)
	g.fields[0][0].Card.ATK, g.fields[0][0].Card.DEF = 95, 95
	g.fields[0][1].Card.ATK, g.fields[0][1].Card.DEF = 9, 9
	mustMerge(t, g, 0, 1)
	if g.effectiveATK(0, 0) != MaxATK || g.effectiveDEF(0, 0) != MaxDEF {
		t.Fatalf("stats %d/%d", g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
	u := g.View(0).Me.Field[0]
	if u.Card.ATK+u.ATKBonus+u.ATKAura != MaxATK || u.Card.DEF+u.DEFBonus+u.DEFAura != MaxDEF {
		t.Fatalf("view %+v", u)
	}
}

func TestMergeMaterialDEFCountsForWater(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("top", 1), wUnit("mat", 3))
	mustMerge(t, g, 0, 1)
	g.raiseWater(3, waterSource, 0) // DEF 1 alone would be recalled; 1+3 is not below 3
	if g.fields[0][0] == nil {
		t.Fatal("the merged unit was recalled below its effective DEF")
	}
	g.raiseWater(2, waterSource, 0) // level 5 > 4
	if g.fields[0][0] != nil {
		t.Fatal("the merged unit stayed above the water")
	}
	if len(g.hands[0]) != 2 {
		t.Fatalf("both cards return: hand %v", g.hands[0])
	}
}

func TestMergedDestroyBothToGraveyardInOrder(t *testing.T) {
	g, f := mergeGame(t)
	mustMerge(t, g, 0, 1)
	g.log = nil
	g.destroy(0, 0)
	g.resolveQueued()
	if g.fields[0][0] != nil {
		t.Fatal("slot not empty")
	}
	if got := []string{g.discard[0][0].ID, g.discard[0][1].ID}; !reflect.DeepEqual(got, []string{"top", "mat"}) {
		t.Fatalf("graveyard %v", got)
	}
	// Bị phá of the top only; Xuống mộ of each card, top first.
	if want := []string{"destroyed:top", "graveyard:top", "graveyard:mat"}; !reflect.DeepEqual(f.order, want) {
		t.Fatalf("order %v, want %v", f.order, want)
	}
	d := eventsOf(g.log, EvDestroy)
	if len(d) != 2 || d[0].Card.ID != "top" || d[1].Card.ID != "mat" || d[1].Detail != "material" {
		t.Fatalf("destroy events %+v", d)
	}
}

func TestMergedBattleDestroyAndUndyingKeepMaterial(t *testing.T) {
	g, _ := mergeGame(t)
	g.setField(1, bdMonster("victim", 20, 1))
	g.fields[0][0].Card.Undying = 1
	mustMerge(t, g, 0, 1)
	g.current = 1
	g.forcePhase(PhaseBattle)
	apply(t, g, 1, "attack:0:0")
	if g.fields[0][0] == nil || g.fields[0][0].Material == nil {
		t.Fatal("a Bất tử save keeps the material")
	}
	g.fields[1][0].Attacked = false
	apply(t, g, 1, "attack:0:0")
	if g.fields[0][0] != nil || len(g.discard[0]) != 2 {
		t.Fatalf("after the second hit: field %v discard %v", fieldIDs(g, 0), g.discard[0])
	}
}

func TestMergedRecallToHandBoth(t *testing.T) {
	g, f := mergeGame(t)
	mustMerge(t, g, 0, 1)
	g.log = nil
	g.recall(0, 0, RecallHand)
	g.resolveQueued()
	if len(g.hands[0]) != 2 || len(g.discard[0]) != 0 || len(f.order) != 0 {
		t.Fatalf("hand %v discard %v order %v", g.hands[0], g.discard[0], f.order)
	}
	r := eventsOf(g.log, EvReturn)
	if len(r) != 2 || r[0].Card.ID != "top" || r[1].Card.ID != "mat" || r[0].HandIdx == nil || r[1].HandIdx == nil {
		t.Fatalf("returns %+v", r)
	}
	for _, e := range r {
		if g.hands[0][*e.HandIdx].ID != e.Card.ID && !slices.ContainsFunc(g.hands[0], func(c Card) bool { return c.ID == e.Card.ID }) {
			t.Fatalf("card %s not in hand", e.Card.ID)
		}
	}
}

func TestMergedRecallToDeckShufflesBothIn(t *testing.T) {
	g, _ := mergeGame(t)
	g.decks[0] = []Card{{ID: "d1"}, {ID: "d2"}}
	mustMerge(t, g, 0, 1)
	g.log = nil
	g.recall(0, 0, RecallDeck)
	if len(g.decks[0]) != 4 || countID(g.decks[0], "top") != 1 || countID(g.decks[0], "mat") != 1 {
		t.Fatalf("deck %v", g.decks[0])
	}
	if got := typesOf(g.log); !reflect.DeepEqual(got, []string{"return(deck)", "return(deck)", "shuffle"}) {
		t.Fatalf("events %v", got)
	}
}

func TestMergedSacrificeIsOneMonsterBothToGraveyard(t *testing.T) {
	g, f := mergeGame(t)
	mustMerge(t, g, 0, 1)
	c := g.sacrificeToGraveyard(0, 0)
	g.resolveQueued()
	if c.ID != "top" || g.fields[0][0] != nil {
		t.Fatalf("sacrificed %v field %v", c.ID, fieldIDs(g, 0))
	}
	if got := []string{g.discard[0][0].ID, g.discard[0][1].ID}; !reflect.DeepEqual(got, []string{"top", "mat"}) {
		t.Fatalf("graveyard %v", got)
	}
	if want := []string{"graveyard:top", "graveyard:mat"}; !reflect.DeepEqual(f.order, want) {
		t.Fatalf("order %v (no Bị phá on a sacrifice)", f.order)
	}
	if len(eventsOf(g.log, EvDestroy)) != 0 || len(eventsOf(g.log, EvSacrifice)) != 1 {
		t.Fatalf("events %v", typesOf(g.log))
	}
}

func TestMergedSummonCostSacrificeSendsMaterialToo(t *testing.T) {
	g, _ := mergeGame(t)
	mustMerge(t, g, 0, 1)
	_, mat := g.sacrificeUnitWithMaterial(0, 0)
	if mat == nil || mat.ID != "mat" {
		t.Fatalf("material %v", mat)
	}
}

func TestTokenMaterialVanishesAndCreatedMaterialVanishes(t *testing.T) {
	for name, mark := range map[string]func(*Card){
		"token":   func(c *Card) { c.Token = true },
		"created": func(c *Card) { c.Created = true },
	} {
		t.Run(name, func(t *testing.T) {
			g, f := mergeGame(t)
			mark(&g.fields[0][1].Card)
			mustMerge(t, g, 0, 1)
			g.destroy(0, 0)
			g.resolveQueued()
			if len(g.discard[0]) != 1 || g.discard[0][0].ID != "top" {
				t.Fatalf("graveyard %v", g.discard[0])
			}
			if slices.Contains(f.order, "graveyard:mat") {
				t.Fatalf("a vanished material ran Xuống mộ: %v", f.order)
			}
		})
	}
	// A token top with an ordinary material: the material is an ordinary card in the graveyard.
	g, _ := mergeGame(t)
	g.fields[0][0].Card.Token = true
	mustMerge(t, g, 0, 1)
	g.destroy(0, 0)
	if len(g.discard[0]) != 1 || g.discard[0][0].ID != "mat" {
		t.Fatalf("graveyard %v", g.discard[0])
	}
	// Recall of a token material to hand: nothing arrives for it.
	g, _ = mergeGame(t)
	g.fields[0][1].Card.Token = true
	mustMerge(t, g, 0, 1)
	g.recall(0, 0, RecallHand)
	if len(g.hands[0]) != 1 || g.hands[0][0].ID != "top" {
		t.Fatalf("hand %v", g.hands[0])
	}
}

func TestMergeRefusals(t *testing.T) {
	g, _ := mergeGame(t)
	g.setField(1, bdMonster("victim", 1, 1))
	g.setField(0, bdMonster("top", 3, 3), bdMonster("mat", 2, 4), bdMonster("third", 1, 1))
	cases := map[string]struct{ top, material int }{
		"same slot":      {0, 0},
		"empty top":      {4, 1},
		"empty material": {0, 4},
		"negative":       {-1, 1},
		"out of range":   {0, 99},
	}
	for name, c := range cases {
		before := fieldIDs(g, 0)
		if err := castAPI(g, hookChoice, TriggerCast).Merge(c.top, c.material); !errors.Is(err, ErrBadMerge) {
			t.Fatalf("%s: err %v", name, err)
		}
		if !reflect.DeepEqual(before, fieldIDs(g, 0)) || g.fields[0][0].Material != nil {
			t.Fatalf("%s: something moved", name)
		}
	}
	mustMerge(t, g, 0, 1)
	// Already merged, as top or as material of another merge.
	for name, c := range map[string]struct{ top, material int }{"merged top": {0, 2}, "merged material": {2, 0}} {
		if err := castAPI(g, hookChoice, TriggerCast).Merge(c.top, c.material); !errors.Is(err, ErrBadMerge) {
			t.Fatalf("%s: err %v", name, err)
		}
	}
	// Only in a cast choice.
	for _, a := range []effectAPI{castAPI(g, hookCast, TriggerCast), castAPI(g, hookChoice, TriggerPerTurn), castAPI(g, hookOptions, TriggerCast)} {
		if err := a.Merge(2, 3); !errors.Is(err, ErrBadMerge) {
			t.Fatalf("hook %v: err %v", a.hook, err)
		}
	}
	g.over = true
	before := len(g.log)
	if err := castAPI(g, hookChoice, TriggerCast).Merge(2, 3); err != nil || len(g.log) != before {
		t.Fatalf("game over: err %v", err)
	}
}

func TestMergeOpponentSlotNotReachable(t *testing.T) {
	g, _ := mergeGame(t)
	g.setField(1, bdMonster("victim", 1, 1), bdMonster("victim2", 1, 1))
	g.setField(0, bdMonster("top", 3, 3))
	// Slot 1 is empty on the owner's side although the opponent has a unit there.
	if err := castAPI(g, hookChoice, TriggerCast).Merge(0, 1); !errors.Is(err, ErrBadMerge) {
		t.Fatalf("err %v", err)
	}
}

func TestFieldUnitMerged(t *testing.T) {
	g, _ := mergeGame(t)
	g.setField(0, bdMonster("top", 3, 3), bdMonster("mat", 2, 4), bdMonster("solo", 1, 1))
	mustMerge(t, g, 0, 1)
	fu := castAPI(g, hookChoice, TriggerCast).OwnField()
	if len(fu) != 2 || !fu[0].Merged || fu[1].Merged {
		t.Fatalf("own field %+v", fu)
	}
}
