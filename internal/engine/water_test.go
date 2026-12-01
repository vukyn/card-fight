package engine

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// RUL-020: the Mực nước, one shared level 0..MaxWater. Every real rise recalls each monster whose
// effective DEF is below the new level (both fields), except WaterImmune cards.

// waterFake runs Đầu lượt (a unit "tide" raises the water) and Trên sân (a unit "son" gives
// itself DEF equal to the level), like the Thủy Tinh and Sơn Tinh scripts.
type waterFake struct {
	turnStartFake
}

func (f *waterFake) OnField(api EffectAPI, _ PlayerID, c Card) FieldBonus {
	if c.ID == "son" {
		return FieldBonus{SelfDEF: api.Water()}
	}
	return FieldBonus{}
}

func (f *waterFake) OnTurnStart(api EffectAPI, _ PlayerID, c Card) {
	if c.ID == "tide" {
		if _, err := api.RaiseWater(1); err != nil {
			panic(err)
		}
	}
}

// wUnit is a plain field unit with the given id and DEF.
func wUnit(id string, def int) *Unit {
	return &Unit{Card: Card{ID: id, Name: id, ATK: 1, DEF: def}, Stance: StanceAttack, SummonedTurn: 1}
}

func waterGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	g.effects = &waterFake{}
	return g
}

var waterSource = Card{ID: "src", Name: "Source"}

// fieldIDs lists the card ids on p's field by slot ("-" for an empty slot).
func fieldIDs(g *Game, p PlayerID) []string {
	var out []string
	for _, u := range g.fields[p] {
		if u == nil {
			out = append(out, "-")
		} else {
			out = append(out, u.Card.ID)
		}
	}
	return out
}

func waterEvents(g *Game) (water, returns []Event) {
	for _, e := range g.log {
		switch e.Type {
		case EvWater:
			water = append(water, e)
		case EvReturn:
			returns = append(returns, e)
		}
	}
	return
}

func TestWaterStartsAtZero(t *testing.T) {
	g := waterGame(t)
	if g.WaterLevel() != 0 || g.View(0).WaterLevel != 0 {
		t.Fatalf("water %d view %d", g.WaterLevel(), g.View(0).WaterLevel)
	}
}

func TestRiseRecallsLowerDEFOnBothFields(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("a1", 1), wUnit("a2", 2), wUnit("a3", 3))
	g.setField(1, wUnit("b1", 1), wUnit("b5", 5), wUnit("b0", 0))
	g.log = nil
	g.raiseWater(2, waterSource, 0)
	if got := fieldIDs(g, 0)[:3]; !reflect.DeepEqual(got, []string{"-", "a2", "a3"}) {
		t.Fatalf("p0 field %v", got)
	}
	if got := fieldIDs(g, 1)[:3]; !reflect.DeepEqual(got, []string{"-", "b5", "-"}) {
		t.Fatalf("p1 field %v", got)
	}
	if len(g.hands[0]) != 1 || g.hands[0][0].ID != "a1" || len(g.hands[1]) != 2 {
		t.Fatalf("hands %v %v", g.hands[0], g.hands[1])
	}
	water, returns := waterEvents(g)
	if len(water) != 1 || water[0].Amount != 2 || water[0].Detail != "raise" || water[0].Player != 0 || water[0].Card.ID != "src" {
		t.Fatalf("water events %+v", water)
	}
	var order []string
	for _, e := range returns {
		order = append(order, string(rune('0'+e.Player))+":"+e.Card.ID)
	}
	// The current player's side first, then the opponent's, each in slot order.
	if want := []string{"0:a1", "1:b1", "1:b0"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("return order %v, want %v", order, want)
	}
	if g.log[0].Type != EvWater {
		t.Fatalf("the water event must come before the returns: %v", typesOf(g.log))
	}
}

func TestRiseRecallOrderFollowsCurrentPlayer(t *testing.T) {
	g := waterGame(t)
	g.current = 1
	g.setField(0, wUnit("a1", 1))
	g.setField(1, wUnit("b1", 1))
	g.log = nil
	g.raiseWater(1, waterSource, 1)
	_, returns := waterEvents(g)
	if len(returns) != 0 {
		t.Fatalf("DEF 1 is not below level 1: %+v", returns)
	}
	g.raiseWater(1, waterSource, 1)
	_, returns = waterEvents(g)
	if len(returns) != 2 || returns[0].Player != 1 || returns[1].Player != 0 {
		t.Fatalf("returns %+v", returns)
	}
}

func TestWaterImmuneStaysAndTokenVanishes(t *testing.T) {
	g := waterGame(t)
	immune := wUnit("tide", 1)
	immune.Card.WaterImmune = true
	token := wUnit("t_token", 0)
	token.Card.Token = true
	g.setField(0, immune, token)
	g.setField(1, wUnit("b", 1))
	g.log = nil
	g.raiseWater(3, waterSource, 0)
	if got := fieldIDs(g, 0)[:2]; !reflect.DeepEqual(got, []string{"tide", "-"}) {
		t.Fatalf("p0 field %v", got)
	}
	if len(g.hands[0]) != 0 {
		t.Fatalf("a token went to the hand: %v", g.hands[0])
	}
	_, returns := waterEvents(g)
	if len(returns) != 2 || returns[0].Detail != "token" || returns[0].Card.ID != "t_token" || returns[1].Card.ID != "b" {
		t.Fatalf("returns %+v", returns)
	}
}

func TestLowerMovesNothing(t *testing.T) {
	g := waterGame(t)
	g.water = 4
	g.setField(0, wUnit("a", 1))
	g.setField(1, wUnit("b", 2))
	g.log = nil
	g.lowerWater(3, waterSource, 1)
	if g.water != 1 || fieldIDs(g, 0)[0] != "a" || fieldIDs(g, 1)[0] != "b" {
		t.Fatalf("water %d fields %v %v", g.water, fieldIDs(g, 0), fieldIDs(g, 1))
	}
	water, returns := waterEvents(g)
	if len(water) != 1 || water[0].Amount != 1 || water[0].Detail != "lower" || water[0].Player != 1 || len(returns) != 0 {
		t.Fatalf("water %+v returns %+v", water, returns)
	}
	g.lowerWater(5, waterSource, 1)
	g.log = nil
	g.lowerWater(1, waterSource, 1)
	if water, _ := waterEvents(g); g.water != 0 || len(water) != 0 {
		t.Fatalf("a lower at 0 changed %d / emitted %+v", g.water, water)
	}
}

func TestRiseAtTopChangesNothing(t *testing.T) {
	g := waterGame(t)
	g.water = 5
	g.setField(0, wUnit("a", 1))
	g.log = nil
	g.raiseWater(2, waterSource, 0)
	if water, returns := waterEvents(g); g.water != 5 || len(water) != 0 || len(returns) != 0 || fieldIDs(g, 0)[0] != "a" {
		t.Fatalf("water %d events %+v %+v", g.water, water, returns)
	}
}

func TestRiseClampsAtFiveAndChecksOnce(t *testing.T) {
	g := waterGame(t)
	g.water = 4
	g.setField(0, wUnit("a", 4), wUnit("b", 5))
	g.log = nil
	g.raiseWater(5, waterSource, 0)
	water, returns := waterEvents(g)
	if g.water != MaxWater || len(water) != 1 || water[0].Amount != MaxWater {
		t.Fatalf("water %d events %+v", g.water, water)
	}
	if len(returns) != 1 || returns[0].Card.ID != "a" {
		t.Fatalf("returns %+v", returns)
	}
}

func TestRiseOfTwoChecksOnlyTheFinalLevel(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("a", 1), wUnit("b", 2))
	g.log = nil
	g.raiseWater(2, waterSource, 0)
	water, returns := waterEvents(g)
	if len(water) != 1 || len(returns) != 1 || returns[0].Card.ID != "a" || fieldIDs(g, 0)[1] != "b" {
		t.Fatalf("water %+v returns %+v field %v", water, returns, fieldIDs(g, 0))
	}
}

// The DEF the rule reads is the one battle uses: printed + bonus + active timed mods + Trên sân self DEF,
// in either stance.
func TestRiseReadsEffectiveDEF(t *testing.T) {
	g := waterGame(t)
	bonus := wUnit("bonus", 1)
	bonus.DEFBonus = 1 // 2
	modded := wUnit("modded", 1)
	modded.DEFBonus = 1
	modded.Mods = []StatMod{{DEF: 1, UntilTurn: g.turn}} // 3
	expired := wUnit("expired", 1)
	expired.DEFBonus = 1
	expired.Mods = []StatMod{{DEF: 5, UntilTurn: g.turn - 1}} // 2: the mod ended
	son := wUnit("son", 1)
	son.Card.Effects = []Effect{{Trigger: TriggerOnField}}
	son.Stance = StanceDefense
	g.setField(0, bonus, modded, son)
	g.setField(1, expired)
	g.log = nil
	g.raiseWater(3, waterSource, 0)
	// son: DEF 1 + water 3 = 4, so it stays; modded: 3 stays; bonus and expired: 2 < 3.
	if got := fieldIDs(g, 0); !reflect.DeepEqual(got, []string{"-", "modded", "son"}) || fieldIDs(g, 1)[0] != "-" {
		t.Fatalf("fields %v %v", got, fieldIDs(g, 1))
	}
}

func TestSelfDEFFollowsWaterInViewAndBattle(t *testing.T) {
	g := waterGame(t)
	son := wUnit("son", 7)
	son.Card.Effects = []Effect{{Trigger: TriggerOnField}}
	g.setField(0, son)
	g.water = 3
	if got := g.effectiveDEF(0, 0); got != 10 {
		t.Fatalf("effective DEF %d, want 10", got)
	}
	if u := g.View(0).Me.Field[0]; u.DEFAura != 3 || u.Card.DEF != 7 {
		t.Fatalf("view unit %+v", u)
	}
	g.water = 0
	if got := g.effectiveDEF(0, 0); got != 7 {
		t.Fatalf("effective DEF %d, want 7", got)
	}
}

func TestSelfDEFIsCappedAtMaxDEF(t *testing.T) {
	g := waterGame(t)
	son := wUnit("son", 98)
	son.Card.Effects = []Effect{{Trigger: TriggerOnField}}
	g.setField(0, son)
	g.water = 5
	if g.effectiveDEF(0, 0) != MaxDEF || g.View(0).Me.Field[0].DEFAura != 1 {
		t.Fatalf("DEF %d aura %d", g.effectiveDEF(0, 0), g.View(0).Me.Field[0].DEFAura)
	}
}

func TestRiseDoesNothingAfterGameOver(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("a", 0))
	g.ForceGameOverForTest(1)
	g.log = nil
	g.raiseWater(2, waterSource, 0)
	if g.water != 0 || len(g.log) != 0 || fieldIDs(g, 0)[0] != "a" {
		t.Fatalf("water %d log %v field %v", g.water, g.log, fieldIDs(g, 0))
	}
}

func TestViewsCarryWaterLevelForBothSeats(t *testing.T) {
	g := waterGame(t)
	g.raiseWater(3, waterSource, 0)
	for p := PlayerID(0); p < 2; p++ {
		if got := g.View(p).WaterLevel; got != 3 {
			t.Errorf("seat %d sees water %d", p, got)
		}
	}
	raw, err := json.Marshal(g.View(1))
	if err != nil || !strings.Contains(string(raw), `"water_level":3`) {
		t.Fatalf("json %s err %v", raw, err)
	}
	g.lowerWater(5, waterSource, 0)
	raw, _ = json.Marshal(g.View(1))
	if strings.Contains(string(raw), "water_level") {
		t.Fatalf("level 0 is serialised: %s", raw)
	}
	if got := StripPrinting(g.View(0)).WaterLevel; got != 0 {
		t.Fatalf("stripped view %d", got)
	}
	g.raiseWater(2, waterSource, 0)
	if got := StripPrinting(g.View(0)).WaterLevel; got != 2 {
		t.Fatalf("StripPrinting dropped the level: %d", got)
	}
}

func TestWaterAPI(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("a", 0))
	api := effectAPI{g: g, hook: hookChoice, owner: 0, card: waterSource, slot: -1}
	if api.Water() != 0 {
		t.Fatal("level not 0")
	}
	if level, err := api.RaiseWater(2); err != nil || level != 2 || g.water != 2 {
		t.Fatalf("raise: %d %v", level, err)
	}
	if level, err := api.RaiseWater(5); err != nil || level != 5 {
		t.Fatalf("raise clamp: %d %v", level, err)
	}
	if level, err := api.LowerWater(2); err != nil || level != 3 {
		t.Fatalf("lower: %d %v", level, err)
	}
	for _, n := range []int{0, -1, 6} {
		if _, err := api.RaiseWater(n); err == nil || !strings.Contains(err.Error(), ErrBadWater.Error()) {
			t.Errorf("raise %d: %v", n, err)
		}
		if _, err := api.LowerWater(n); err == nil {
			t.Errorf("lower %d: no error", n)
		}
	}
	if g.water != 3 {
		t.Fatalf("a bad call moved the water to %d", g.water)
	}
}

func TestWaterAPIReadOnlyHooksChangeNothing(t *testing.T) {
	for _, hook := range []hookKind{hookOptions, hookField, hookGate, hookAttack, hookCastGate, hookTrap, hookTrapGate, hookHeal, hookCost} {
		g := waterGame(t)
		g.water = 2
		api := effectAPI{g: g, hook: hook, owner: 0, card: waterSource, slot: -1}
		if level, err := api.RaiseWater(1); err != nil || level != 2 {
			t.Errorf("hook %v raise: %d %v", hook, level, err)
		}
		if level, err := api.LowerWater(1); err != nil || level != 2 {
			t.Errorf("hook %v lower: %d %v", hook, level, err)
		}
		if api.Water() != 2 {
			t.Errorf("hook %v: Water() = %d", hook, api.Water())
		}
	}
}

// A Đầu lượt raise (Thủy Tinh) recalls the opponent's low-DEF monsters at the start of its owner's turn.
func TestTurnStartRaiseRecallsAtTheOpponentsExpense(t *testing.T) {
	g := waterGame(t)
	tide := &Unit{Card: Card{ID: "tide", Name: "Tide", ATK: 6, DEF: 3, WaterImmune: true, Effects: []Effect{{Trigger: TriggerTurnStart}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(1, tide)
	g.setField(0, wUnit("weak", 0), wUnit("solid", 4))
	mustApply(t, g, 0, "end_turn")
	if g.water != 1 {
		t.Fatalf("water %d", g.water)
	}
	if got := fieldIDs(g, 0)[:2]; !reflect.DeepEqual(got, []string{"-", "solid"}) {
		t.Fatalf("opponent field %v", got)
	}
	if fieldIDs(g, 1)[0] != "tide" {
		t.Fatalf("Thủy Tinh left: %v", fieldIDs(g, 1))
	}
	if g.View(0).WaterLevel != 1 || g.View(1).WaterLevel != 1 {
		t.Fatal("views disagree")
	}
}

// The water recedes 1 at the End phase of a turn in which nothing raised it (owner decision 2026-12-01).
func TestWaterRecedesAtEndWithoutRaise(t *testing.T) {
	g := waterGame(t)
	g.setField(0, wUnit("low", 0))
	g.water = 3
	g.log = nil
	mustApply(t, g, 0, "end_turn")
	if g.water != 2 {
		t.Fatalf("water %d, want 2", g.water)
	}
	water, returns := waterEvents(g)
	if len(water) != 1 || water[0].Detail != "recede" || water[0].Amount != 2 || water[0].Card != nil || water[0].Player != 0 {
		t.Fatalf("water events %+v", water)
	}
	if len(returns) != 0 || fieldIDs(g, 0)[0] != "low" {
		t.Fatalf("a receding water moved a card: %v %v", returns, fieldIDs(g, 0))
	}
}

func TestWaterHoldsWhenRaisedThisTurn(t *testing.T) {
	g := waterGame(t)
	g.water = 2
	g.raiseWater(1, waterSource, 0)
	mustApply(t, g, 0, "end_turn")
	if g.water != 3 {
		t.Fatalf("water %d, want 3", g.water)
	}
}

func TestClampedRaiseStillHoldsTheTop(t *testing.T) {
	g := waterGame(t)
	g.water = MaxWater
	g.raiseWater(1, waterSource, 0)
	mustApply(t, g, 0, "end_turn")
	if g.water != MaxWater {
		t.Fatalf("water %d, want %d", g.water, MaxWater)
	}
}

func TestWaterAtZeroDoesNotRecede(t *testing.T) {
	g := waterGame(t)
	g.log = nil
	mustApply(t, g, 0, "end_turn")
	if water, _ := waterEvents(g); g.water != 0 || len(water) != 0 {
		t.Fatalf("water %d events %+v", g.water, water)
	}
}

// One Thủy Tinh only holds the level: it raises on its owner's turn, the water recedes on the other.
func TestTideAloneHoldsTheLevel(t *testing.T) {
	g := waterGame(t)
	tide := &Unit{Card: Card{ID: "tide", Name: "Tide", ATK: 6, DEF: 3, WaterImmune: true, Effects: []Effect{{Trigger: TriggerTurnStart}}}, Stance: StanceAttack, SummonedTurn: 1}
	g.setField(1, tide)
	var levels []int
	for _, p := range []PlayerID{0, 1, 0, 1} {
		mustApply(t, g, p, "end_turn")
		levels = append(levels, g.water)
	}
	// p0 ends at 0 -> p1 raises to 1; p1 ends (raised, holds) -> p0 turn; p0 ends: recede to 0 -> p1 raises to 1.
	if want := []int{1, 1, 1, 1}; !reflect.DeepEqual(levels, want) {
		t.Fatalf("levels %v, want %v", levels, want)
	}
}
