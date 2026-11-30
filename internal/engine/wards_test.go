package engine

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// EFX-055 cards 3 and 4: turn-wide destroy and damage wards set by a trap result.

// wardEvents lists the ward events of evs as "<player>:<detail>:<card id>:<slot>:<amount>".
func wardEvents(evs []Event) []string {
	var out []string
	for _, e := range eventsOf(evs, EvWard) {
		id, slot := "", -1
		if e.Card != nil {
			id = e.Card.ID
		}
		if e.Slot != nil {
			slot = *e.Slot
		}
		out = append(out, string(rune('0'+e.Player))+":"+e.Detail+":"+id+":"+itoaSigned(slot)+":"+itoaSigned(e.Amount))
	}
	return out
}

func itoaSigned(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// attackGame is player 0's battle phase on turn 3: player 0 has an 8/1 Striker in slot 0, player
// 1 a 3/3 Victim in attack stance in slot 1. Every card is handled by a hookFake.
func attackGame(t *testing.T, f *hookFake) *Game {
	t.Helper()
	g := setup(t)
	if f == nil {
		f = &hookFake{}
	}
	g.effects = f
	g.setField(0, &Unit{Card: Card{ID: "striker", Name: "Striker", ATK: 8, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1})
	g.setField(1, nil, &Unit{Card: Card{ID: "victim", Name: "Victim", ATK: 3, DEF: 3}, Stance: StanceAttack, SummonedTurn: 1})
	g.forcePhase(PhaseBattle)
	return g
}

func TestWardDestroyStopsBattleDestroy(t *testing.T) {
	// The defender's side is warded: the defender stays.
	g := attackGame(t, nil)
	g.setWard(1, WardDestroy)
	evs := mustApply(t, g, 0, "attack:0:1")
	if g.fields[1][1] == nil || g.fields[1][1].Card.ID != "victim" || len(g.discard[1]) != 0 {
		t.Fatalf("victim left: field %+v discard %+v", g.fields[1], g.discard[1])
	}
	if d := monsterDestroys(evs); len(d) != 0 {
		t.Fatalf("destroy events %v", d)
	}
	if got := wardEvents(evs); !reflect.DeepEqual(got, []string{"1:turn:victim:1:0"}) {
		t.Fatalf("ward events %v", got)
	}

	// The attacker's side is warded and its attack loses: the attacker stays, in its own turn.
	g = attackGame(t, nil)
	g.fields[1][1].Card.ATK = 9
	g.setWard(0, WardDestroy)
	evs = mustApply(t, g, 0, "attack:0:1")
	if g.fields[0][0] == nil || g.fields[0][0].Card.ID != "striker" {
		t.Fatalf("attacker left: %+v", g.fields[0])
	}
	if got := wardEvents(evs); !reflect.DeepEqual(got, []string{"0:turn:striker:0:0"}) {
		t.Fatalf("ward events %v", got)
	}
	if g.hp[0] != 30-1 {
		t.Fatalf("hp %v, want the 1 battle damage", g.hp)
	}

	// A ward on the other side changes nothing.
	g = attackGame(t, nil)
	g.setWard(0, WardDestroy)
	mustApply(t, g, 0, "attack:0:1")
	if g.fields[1][1] != nil {
		t.Fatal("the attacker's ward kept the defender")
	}
}

func TestWardDestroyKeepsBattleDamage(t *testing.T) {
	g := attackGame(t, nil)
	g.fields[1][1].UndyingUsed = 0
	g.setWard(1, WardDestroy)
	evs := mustApply(t, g, 0, "attack:0:1")
	if g.hp[1] != 30-5 {
		t.Fatalf("hp %v, want the 5 battle damage", g.hp)
	}
	if dmg := eventsOf(evs, EvDamage); len(dmg) != 1 || dmg[0].Amount != 5 || dmg[0].Player != 1 {
		t.Fatalf("damage %+v", dmg)
	}
	// The ward goes before Bất tử: no save is spent.
	g = attackGame(t, nil)
	g.fields[1][1].Card.Undying = 1
	g.setWard(1, WardDestroy)
	evs = mustApply(t, g, 0, "attack:0:1")
	if g.fields[1][1].UndyingUsed != 0 || len(eventsOf(evs, EvProtect)) != 0 {
		t.Fatalf("Bất tử spent under the ward: used %d events %v", g.fields[1][1].UndyingUsed, typesOf(evs))
	}
}

func TestWardDestroyStopsEffectDestroy(t *testing.T) {
	g := setup(t)
	g.setField(1, named("kept"), named("plain"))
	g.setWard(1, WardDestroy)
	start := len(g.log)
	if g.destroyByEffect(1, 0) || g.fields[1][0] == nil {
		t.Fatal("warded unit destroyed by effect")
	}
	if got := wardEvents(g.log[start:]); !reflect.DeepEqual(got, []string{"1:turn:kept:0:0"}) {
		t.Fatalf("ward events %v", got)
	}
	// Cataclysm goes through the same path: the warded side stays, the other side goes.
	g.setField(0, named("mine"))
	n, err := cataclysmAPI(g, 0).DestroyAllMonsters()
	if err != nil || n != 1 || g.fields[0][0] != nil || g.fields[1][0] == nil || g.fields[1][1] == nil {
		t.Fatalf("n %d err %v fields %+v / %+v", n, err, g.fields[0], g.fields[1])
	}
	// An equip's immunity keeps its own event (no detail); only one ward event per unit.
	g = setup(t)
	g.setField(1, named("both"))
	g.equipOn(1, 0, 0, wardEquip())
	g.setWard(1, WardDestroy)
	start = len(g.log)
	g.destroyByEffect(1, 0)
	if got := wardEvents(g.log[start:]); len(got) != 1 {
		t.Fatalf("ward events %v", got)
	}
}

func TestWardDestroyNoBiPhaNoKillNoWindow(t *testing.T) {
	g, f := battleDestroyGame(t, true, true)
	g.setWard(1, WardDestroy)
	evs := mustApply(t, g, 0, "attack:0:1")
	if g.decision != nil {
		t.Fatalf("a window opened for a kept unit: %+v", g.decision)
	}
	if len(f.gates) != 0 || len(f.order) != 0 {
		t.Fatalf("gates %v order %v: no Bị phá, Xuống mộ, Tiêu diệt or trap", f.gates, f.order)
	}
	for _, e := range eventsOf(evs, EvEffect) {
		t.Fatalf("effect event %+v", e)
	}
	if g.fields[1][1] == nil || g.spells[1][0] == nil || !g.spells[1][0].FaceDown {
		t.Fatalf("victim %+v trap %+v", g.fields[1][1], g.spells[1][0])
	}
}

func TestWardDestroyIgnoresSelfDestructAndSacrifice(t *testing.T) {
	g := setup(t)
	g.setField(0, named("sd"), named("sac"), named("back"))
	g.setWard(0, WardDestroy)
	start := len(g.log)
	g.selfDestruct(0, 0, SDAfterAttack)
	g.sacrificeUnit(0, 1)
	g.returnToHand(0, 2)
	if g.fields[0][0] != nil || g.fields[0][1] != nil || g.fields[0][2] != nil {
		t.Fatalf("field %+v: Tự huỷ, Hiến tế and return are not stopped", g.fields[0])
	}
	if got := wardEvents(g.log[start:]); len(got) != 0 {
		t.Fatalf("ward events %v", got)
	}
}

func TestWardDamageStopsBattleAndEffectDamage(t *testing.T) {
	// Battle damage: a direct attack.
	g := attackGame(t, nil)
	g.setField(1)
	g.setWard(1, WardDamage)
	evs := mustApply(t, g, 0, "attack:0:direct")
	if g.hp[1] != 30 || len(eventsOf(evs, EvDamage)) != 0 {
		t.Fatalf("hp %v events %v", g.hp, typesOf(evs))
	}
	if got := wardEvents(evs); !reflect.DeepEqual(got, []string{"1:damage::-1:8"}) {
		t.Fatalf("ward events %v", got)
	}
	// Battle damage in a battle: the monster is still destroyed.
	g = attackGame(t, nil)
	g.setWard(1, WardDamage)
	mustApply(t, g, 0, "attack:0:1")
	if g.hp[1] != 30 || g.fields[1][1] != nil {
		t.Fatalf("hp %v field %+v", g.hp, g.fields[1])
	}
	// Effect damage (ctx.damage): prevented, returns 0.
	g = setup(t)
	g.setWard(1, WardDamage)
	start := len(g.log)
	api := effectAPI{g: g, hook: hookActivate, owner: 0, card: Card{ID: "mage", Name: "Mage"}, slot: -1, trigger: "per_turn"}
	if n := api.Damage(2); n != 0 || g.hp[1] != 30 {
		t.Fatalf("damage returned %d, hp %v", n, g.hp)
	}
	if got := wardEvents(g.log[start:]); !reflect.DeepEqual(got, []string{"1:damage::-1:2"}) {
		t.Fatalf("ward events %v", got)
	}
	// The other side is not warded.
	g.setWard(0, WardDamage)
	g.wardDamage[1] = 0
	if n := api.Damage(2); n != 2 || g.hp[1] != 28 {
		t.Fatalf("damage returned %d, hp %v", n, g.hp)
	}
}

func TestWardDamageKeepsHPCosts(t *testing.T) {
	g := setup(t)
	g.setWard(0, WardDamage)
	// pay_hp
	api := effectAPI{g: g, hook: hookActivate, owner: 0, card: Card{ID: "x", Name: "x"}, slot: -1, trigger: "per_turn"}
	if err := api.PayHP(2); err != nil || g.hp[0] != 28 {
		t.Fatalf("pay_hp err %v hp %v", err, g.hp)
	}
	// a summon's HP cost
	g.hands[0] = []Card{costCard("blood", 0, 3)}
	mustApply(t, g, 0, summonIDs(g, 0)[0])
	if g.hp[0] != 25 {
		t.Fatalf("hp %v after the summon cost", g.hp)
	}
	// a continuous spell's upkeep
	castLabyrinth(t, g)
	start := len(g.log)
	g.continuousUpkeep(0)
	if g.hp[0] != 22 {
		t.Fatalf("hp %v after the upkeep", g.hp)
	}
	if got := wardEvents(g.log[start:]); len(got) != 0 {
		t.Fatalf("ward events %v", got)
	}
}

func TestWardDamagePreventsLethal(t *testing.T) {
	g := attackGame(t, nil)
	g.setField(1)
	g.hp[1] = 3
	g.setWard(1, WardDamage)
	mustApply(t, g, 0, "attack:0:direct")
	if g.over || g.hp[1] != 3 {
		t.Fatalf("over %v hp %v", g.over, g.hp)
	}
	api := effectAPI{g: g, hook: hookActivate, owner: 0, card: Card{ID: "mage", Name: "Mage"}, slot: -1, trigger: "per_turn"}
	api.Damage(9)
	if g.over || g.hp[1] != 3 {
		t.Fatalf("over %v hp %v after effect damage", g.over, g.hp)
	}
}

func TestWardLastsOnlyThisTurn(t *testing.T) {
	// Player 1's wards fire in player 0's turn 3 and must not reach player 1's turn 4.
	g := setup(t)
	g.effects = &hookFake{}
	g.setWard(1, WardDestroy)
	g.setWard(1, WardDamage)
	if got := g.View(1).Me.Wards; !reflect.DeepEqual(got, []string{WardDestroy, WardDamage}) {
		t.Fatalf("wards on turn 3: %v", got)
	}
	mustApply(t, g, 0, "end_turn")
	if g.turn != 4 || g.current != 1 {
		t.Fatalf("turn %d current %d", g.turn, g.current)
	}
	if got := g.View(1).Me.Wards; got != nil {
		t.Fatalf("wards carried into turn 4: %v", got)
	}
	g.setField(1, named("u"))
	if !g.destroyByEffect(1, 0) {
		t.Fatal("destroy ward still active on turn 4")
	}
	g.damage(1, 2)
	if g.hp[1] != 28 {
		t.Fatalf("hp %v: damage ward still active on turn 4", g.hp)
	}
}

func TestWardFromAttackedWindowCoversThatBattle(t *testing.T) {
	// Guardian Veil: the victim stays, the battle damage still applies.
	g, f := trapGame(t, true, 0)
	f.ward = WardDestroy
	g.setField(1, nil, &Unit{Card: Card{ID: "victim", Name: "Victim", ATK: 3, DEF: 3}, Stance: StanceAttack, SummonedTurn: 1})
	mustApply(t, g, 0, "attack:0:1")
	evs := mustApply(t, g, 1, "choose:trap:0")
	if g.fields[1][1] == nil || g.hp[1] != 30-5 {
		t.Fatalf("victim %+v hp %v", g.fields[1][1], g.hp)
	}
	if got := wardEvents(evs); !reflect.DeepEqual(got, []string{"1:turn:victim:1:0"}) {
		t.Fatalf("ward events %v", got)
	}
	if g.wardDestroy[1] != 3 || g.wardDamage[1] != 0 {
		t.Fatalf("flags %v %v", g.wardDestroy, g.wardDamage)
	}

	// Warding Charm: no damage, the victim is destroyed.
	g, f = trapGame(t, true, 0)
	f.ward = WardDamage
	g.setField(1, nil, &Unit{Card: Card{ID: "victim", Name: "Victim", ATK: 3, DEF: 3}, Stance: StanceAttack, SummonedTurn: 1})
	mustApply(t, g, 0, "attack:0:1")
	evs = mustApply(t, g, 1, "choose:trap:0")
	if g.fields[1][1] != nil || g.hp[1] != 30 {
		t.Fatalf("victim %+v hp %v", g.fields[1][1], g.hp)
	}
	if got := wardEvents(evs); !reflect.DeepEqual(got, []string{"1:damage::-1:5"}) {
		t.Fatalf("ward events %v", got)
	}

	// With a modifier: both apply.
	g, f = trapGame(t, true, -3)
	f.ward = WardDamage
	g.setField(1)
	mustApply(t, g, 0, "attack:0:direct")
	evs = mustApply(t, g, 1, "choose:trap:0")
	if g.hp[1] != 30 || !reflect.DeepEqual(wardEvents(evs), []string{"1:damage::-1:5"}) {
		t.Fatalf("hp %v ward events %v", g.hp, wardEvents(evs))
	}
}

func TestWardIgnoredWithInvalidTrapCombos(t *testing.T) {
	for name, set := range map[string]func(f *trapFake){
		"cancel":    func(f *trapFake) { f.cancel = true },
		"redirect":  func(f *trapFake) { f.redirect = []int{0} },
		"targetDEF": func(f *trapFake) { f.targetDEF = 2 },
		"destroy":   func(f *trapFake) { f.destroyAttacker = true },
		"unknown":   func(f *trapFake) { f.ward = "everything" },
	} {
		g, f := trapGame(t, true, 0)
		f.ward = WardDamage
		set(f)
		g.setField(1, named("other"), &Unit{Card: Card{ID: "wall", Name: "Wall", DEF: 6}, Stance: StanceDefense, SummonedTurn: 1})
		mustApply(t, g, 0, "attack:0:1")
		mustApply(t, g, 1, "choose:trap:0")
		if g.wardDamage[1] != 0 || g.wardDestroy[1] != 0 {
			t.Errorf("%s: ward set %v %v", name, g.wardDestroy, g.wardDamage)
		}
	}
}

func TestWardFromOppEffectWindow(t *testing.T) {
	// Warding Charm answers a Battle Mage-like activation: its 2 damage is prevented, and so is a
	// later direct attack in the same turn.
	f := &hookFake{
		onActivate:      func(api EffectAPI, _ PlayerID, _ Card) { api.Damage(2) },
		canTriggerChain: func(EffectAPI, PlayerID, Card, LinkInfo) bool { return true },
		onTriggerChain: func(EffectAPI, PlayerID, Card, LinkInfo) ChainTrapResult {
			return ChainTrapResult{Ward: WardDamage}
		},
	}
	g := setup(t)
	g.effects = f
	g.setField(0, &Unit{Card: perTurnCard("mage"), Stance: StanceDefense, SummonedTurn: 1},
		&Unit{Card: Card{ID: "striker", Name: "Striker", ATK: 8, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1})
	setChainTrap(g, 1, 0, chainTrap("charm"))
	mustApply(t, g, 0, "activate:field:0")
	if g.decision == nil || g.decision.Window != chainWindow || g.decision.Decider != 1 {
		t.Fatalf("no chain window: %+v", g.decision)
	}
	evs := mustApply(t, g, 1, "choose:trap:0")
	if g.hp[1] != 30 || len(eventsOf(evs, EvDamage)) != 0 {
		t.Fatalf("hp %v events %v", g.hp, typesOf(evs))
	}
	if got := wardEvents(evs); !reflect.DeepEqual(got, []string{"1:damage::-1:2"}) {
		t.Fatalf("ward events %v", got)
	}
	mustApply(t, g, 0, "to_battle")
	mustApply(t, g, 0, "attack:1:direct")
	if g.hp[1] != 30 {
		t.Fatalf("hp %v after a direct attack the same turn", g.hp)
	}

	// With negate: both the ward and the negation apply.
	f.onTriggerChain = func(EffectAPI, PlayerID, Card, LinkInfo) ChainTrapResult {
		return ChainTrapResult{Negate: true, Ward: WardDestroy}
	}
	g = setup(t)
	g.effects = f
	g.setField(0, &Unit{Card: perTurnCard("mage"), Stance: StanceDefense, SummonedTurn: 1})
	setChainTrap(g, 1, 0, chainTrap("veil"))
	mustApply(t, g, 0, "activate:field:0")
	evs = mustApply(t, g, 1, "choose:trap:0")
	if len(eventsOf(evs, EvNegate)) != 1 || g.hp[1] != 30 || g.wardDestroy[1] != 3 {
		t.Fatalf("negate %v hp %v flags %v", eventsOf(evs, EvNegate), g.hp, g.wardDestroy)
	}
}

func TestNegatedWardTrapSetsNothing(t *testing.T) {
	g, tf := trapGame(t, true, 0)
	tf.ward = WardDamage
	tf.handled["seal"] = true
	g.effects = &windowChainFake{trapFake: tf, negate: true}
	g.setField(1)
	setChainTrap(g, 0, 0, chainTrap("seal"))
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 1, "choose:trap:0")
	evs := mustApply(t, g, 0, "choose:trap:0")
	if len(eventsOf(evs, EvNegate)) != 1 {
		t.Fatalf("no negate: %v", typesOf(evs))
	}
	if g.wardDamage[1] != 0 || g.hp[1] != 30-8 {
		t.Fatalf("flags %v hp %v: a negated ward trap sets nothing", g.wardDamage, g.hp)
	}

	// A negated opp_effect ward trap sets nothing either.
	var calls []string
	g = threeLinkGame(t, &calls, true)
	f := g.effects.(*hookFake)
	inner := f.onTriggerChain
	f.onTriggerChain = func(api EffectAPI, owner PlayerID, c Card, ev LinkInfo) ChainTrapResult {
		r := inner(api, owner, c, ev)
		if c.ID == "t1" {
			r = ChainTrapResult{Ward: WardDamage}
		}
		return r
	}
	mustApply(t, g, 0, "activate:field:0")
	mustApply(t, g, 1, "choose:trap:0")
	mustApply(t, g, 0, "choose:trap:1")
	if g.wardDamage[1] != 0 {
		t.Fatalf("negated t1 set a ward: %v (calls %v)", g.wardDamage, calls)
	}
}

func TestWardInBothViews(t *testing.T) {
	g := setup(t)
	g.setWard(1, WardDamage)
	g.setWard(1, WardDestroy)
	want := []string{WardDestroy, WardDamage}
	if got := g.View(0).Opponent.Wards; !reflect.DeepEqual(got, want) {
		t.Fatalf("seat 0 sees %v", got)
	}
	if got := g.View(1).Me.Wards; !reflect.DeepEqual(got, want) {
		t.Fatalf("seat 1 sees %v", got)
	}
	if g.View(0).Me.Wards != nil || g.View(1).Opponent.Wards != nil {
		t.Fatal("player 0 has no ward")
	}
	b, err := json.Marshal(g.View(0))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), `"wards":["destroy","damage"]`) != 1 {
		t.Fatalf("json %s", b)
	}
}
