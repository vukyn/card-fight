package engine

import (
	"errors"
	"testing"
)

// defWall is a 0/6 defence wall of seat 1 in slot 1 with a striker (8 ATK) of seat 0 in slot 0.
func defGame(t *testing.T) *Game {
	t.Helper()
	g := setup(t)
	g.setField(0, &Unit{Card: Card{ID: "striker", Name: "Striker", ATK: 8, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1})
	g.setField(1, nil, &Unit{Card: Card{ID: "wall", Name: "Wall", ATK: 0, DEF: 6}, Stance: StanceDefense, SummonedTurn: 1})
	g.forcePhase(PhaseBattle)
	return g
}

func killAPI(g *Game, owner PlayerID, slot int) effectAPI {
	u := g.fields[owner][slot]
	return effectAPI{g: g, hook: hookKill, owner: owner, card: u.Card, slot: slot, unit: u, trigger: "kill"}
}

func TestDEFBonusUsedInBattle(t *testing.T) {
	g := defGame(t)
	if err := killAPI(g, 1, 1).AddDEF(3); err != nil {
		t.Fatal(err)
	}
	e := g.log[len(g.log)-1]
	if e.Type != EvBuff || e.Detail != "def" || e.Amount != 3 || e.Player != 1 {
		t.Fatalf("buff event %+v", e)
	}
	if g.fields[1][1].DEFBonus != 3 || g.effectiveDEF(1, 1) != 9 {
		t.Fatalf("bonus %d effective %d", g.fields[1][1].DEFBonus, g.effectiveDEF(1, 1))
	}
	mustApply(t, g, 0, "attack:0:1")
	// 8 ATK against DEF 9: the striker takes 1 and the wall stands.
	if g.hp[0] != 29 || g.fields[1][1] == nil {
		t.Fatalf("hp %d wall %v", g.hp[0], g.fields[1][1])
	}
}

func TestAddDEFRefused(t *testing.T) {
	g := defGame(t)
	api := killAPI(g, 1, 1)
	for _, n := range []int{0, 10, -1} {
		if err := api.AddDEF(n); !errors.Is(err, ErrBadBuff) {
			t.Fatalf("n=%d: %v", n, err)
		}
	}
	api.hook = hookTrap
	if err := api.AddDEF(1); !errors.Is(err, ErrBadBuff) {
		t.Fatalf("trap hook: %v", err)
	}
	api.hook = hookTurnStart
	if err := api.AddDEF(2); err != nil || g.fields[1][1].DEFBonus != 2 {
		t.Fatalf("turn_start: %v bonus %d", err, g.fields[1][1].DEFBonus)
	}
	api.hook = hookTurnStart
	if err := api.AddATK(2); err != nil || g.fields[1][1].ATKBonus != 2 {
		t.Fatalf("AddATK under turn_start: %v bonus %d", err, g.fields[1][1].ATKBonus)
	}
	g.fields[1][1].Card.DEF = 98
	g.fields[1][1].DEFBonus = 0
	_ = api.AddDEF(9)
	if g.fields[1][1].EffectiveDEF() != MaxDEF {
		t.Fatalf("cap: %d", g.fields[1][1].EffectiveDEF())
	}
}

func TestBonusReadsStoredGains(t *testing.T) {
	g := defGame(t)
	u := g.fields[1][1]
	u.ATKBonus, u.DEFBonus = 2, 3
	u.Mods = []StatMod{{ATK: 4, DEF: 5, UntilTurn: g.turn}} // active, yet Bonus must not count it
	if g.effectiveDEF(1, 1) == u.Card.DEF+3 {
		t.Fatal("fixture: the mod is not active")
	}
	api := killAPI(g, 1, 1)
	atk, def, err := api.Bonus()
	if err != nil || atk != 2 || def != 3 {
		t.Fatalf("bonus %d %d %v", atk, def, err)
	}
	if _, _, err := castAPI(g, hookChoice, TriggerCast).Bonus(); err == nil {
		t.Fatal("no source unit must be an error")
	}
}

func boostWall(t *testing.T, g *Game, atk, def, until int) {
	t.Helper()
	g.setField(0, &Unit{Card: Card{ID: "own", Name: "Own", ATK: 2, DEF: 2}, Stance: StanceAttack, SummonedTurn: 1})
	if err := castAPI(g, hookChoice, TriggerCast).Boost(0, atk, def, until); err != nil {
		t.Fatal(err)
	}
}

func TestBoostTurnExpiresAtEndOfTurn(t *testing.T) {
	g := setup(t)
	boostWall(t, g, 3, 4, g.turn)
	u := g.fields[0][0]
	if g.effectiveATK(0, 0) != 5 || g.effectiveDEF(0, 0) != 6 {
		t.Fatalf("atk %d def %d", g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
	var atkEv, defEv *Event
	for i := range g.log {
		e := &g.log[i]
		if e.Type == EvBuff && e.Detail == "atk" {
			atkEv = e
		}
		if e.Type == EvBuff && e.Detail == "def" {
			defEv = e
		}
	}
	if atkEv == nil || defEv == nil || atkEv.Amount != 3 || defEv.Amount != 4 || atkEv.UntilTurn != 3 || defEv.UntilTurn != 3 {
		t.Fatalf("events %+v %+v", atkEv, defEv)
	}
	v := g.View(0).Me.Field[0]
	if len(v.ModView) != 1 || v.ModView[0] != (StatModView{ATK: 3, DEF: 4, UntilTurn: 3}) {
		t.Fatalf("view mods %+v", v.ModView)
	}
	mustApply(t, g, 0, "end_turn")
	if g.turn != 4 || g.effectiveATK(0, 0) != 2 || g.effectiveDEF(0, 0) != 2 {
		t.Fatalf("turn %d atk %d def %d", g.turn, g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
	if len(g.View(0).Opponent.Field) == 0 || len(g.View(1).Opponent.Field[0].ModView) != 0 {
		t.Fatal("expired mod still in the view")
	}
	if u.ATKBonus != 0 || u.DEFBonus != 0 {
		t.Fatal("a timed mod must not touch the stored bonus")
	}
}

func TestBoostOppTurnLastsThroughOpponentTurn(t *testing.T) {
	g := setup(t)
	boostWall(t, g, 0, 5, g.turn+1)
	mustApply(t, g, 0, "end_turn")
	if g.turn != 4 || g.effectiveDEF(0, 0) != 7 {
		t.Fatalf("opponent turn: turn %d def %d", g.turn, g.effectiveDEF(0, 0))
	}
	mustApply(t, g, 1, "end_turn")
	if g.turn != 5 || g.effectiveDEF(0, 0) != 2 {
		t.Fatalf("after: turn %d def %d", g.turn, g.effectiveDEF(0, 0))
	}
}

func TestModsLostOnLeave(t *testing.T) {
	g := setup(t)
	boostWall(t, g, 3, 3, g.turn+1)
	g.fields[0][0].DEFBonus = 2
	g.destroy(0, 0)
	if g.fields[0][0] != nil {
		t.Fatal("unit still there")
	}
	// The slot is refilled through the engine's own placement path.
	g.placeEffectUnit(0, 0, StanceAttack, Card{ID: "new", Name: "New", ATK: 1, DEF: 1}, "", 0)
	if g.effectiveATK(0, 0) != 1 || g.effectiveDEF(0, 0) != 1 || len(g.View(0).Me.Field[0].ModView) != 0 || g.fields[0][0].DEFBonus != 0 {
		t.Fatalf("the mod followed the slot: atk %d def %d", g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
}

// A Bất tử save is no leave: the same *Unit stays, so its DEF bonus and active mods stay.
func TestUndyingSaveKeepsDEFBonusAndMods(t *testing.T) {
	g := defGame(t)
	wall := g.fields[1][1]
	wall.Card.Undying = 1
	wall.DEFBonus = 1
	wall.Mods = []StatMod{{ATK: 1, UntilTurn: g.turn + 1}}
	mustApply(t, g, 0, "attack:0:1") // 8 ATK against DEF 7 would destroy it
	if g.fields[1][1] != wall || wall.UndyingUsed != 1 {
		t.Fatalf("no Bất tử save: wall %v", g.fields[1][1])
	}
	if wall.DEFBonus != 1 || len(wall.Mods) != 1 || g.effectiveATK(1, 1) != 1 {
		t.Fatalf("save lost the gains: bonus %d mods %v", wall.DEFBonus, wall.Mods)
	}
}

func TestTrapTargetDEFIgnoredWithRedirect(t *testing.T) {
	g, f := redirectGame(t, 0, 2)
	f.targetDEF = 3
	g.fields[1][2].Card.DEF = 5
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	// Gawain keeps DEF 5 (no +3): 8 against 5 destroys it (with +3 it would tie and stay), and a
	// won Defense battle deals no HP damage (RUL-026).
	if g.hp[1] != 30 || g.fields[1][2] != nil {
		t.Fatalf("hp %v gawain %v", g.hp, g.fields[1][2])
	}
}

func TestTrapTargetDEFIgnoredWithCancel(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.targetDEF, f.cancel = 3, true
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	if g.hp[0] != 30 || g.hp[1] != 30 || g.fields[1][1] == nil || !g.fields[0][0].Attacked {
		t.Fatalf("a cancelled attack must fight nothing: hp %v", g.hp)
	}
}

func TestDEFViewMatchesBattleUnderCap(t *testing.T) {
	g := defGame(t)
	u := g.fields[1][1]
	u.Card.DEF, u.DEFBonus = 90, 5
	u.Mods = []StatMod{{DEF: 9, UntilTurn: g.turn}}
	v := g.View(0).Opponent.Field[1]
	if got := v.Card.DEF + v.DEFBonus + v.DEFAura; got != g.effectiveDEF(1, 1) || got != MaxDEF {
		t.Fatalf("view def %d, battle %d", got, g.effectiveDEF(1, 1))
	}
	u.Card.ATK, u.ATKBonus = 90, 4
	u.Mods = []StatMod{{ATK: 9, UntilTurn: g.turn}}
	v = g.View(0).Opponent.Field[1]
	if got := v.Card.ATK + v.ATKBonus + v.ATKAura; got != g.effectiveATK(1, 1) || got != MaxATK {
		t.Fatalf("view atk %d, battle %d", got, g.effectiveATK(1, 1))
	}
}

func TestSetStanceDefenseNoStanceChangedFlag(t *testing.T) {
	g := setup(t)
	g.setField(0, &Unit{Card: Card{ID: "own", Name: "Own", ATK: 2, DEF: 2}, Stance: StanceAttack, SummonedTurn: 1})
	if err := castAPI(g, hookChoice, TriggerCast).SetStanceDefense(0); err != nil {
		t.Fatal(err)
	}
	u := g.fields[0][0]
	e := g.log[len(g.log)-1]
	if u.Stance != StanceDefense || u.StanceChanged {
		t.Fatalf("stance %s changed %v", u.Stance, u.StanceChanged)
	}
	if e.Type != EvChangeStance || e.Detail != "effect" || e.Slot == nil || *e.Slot != 0 || e.Card == nil || e.Card.ID != "own" {
		t.Fatalf("event %+v", e)
	}
	if !hasActionID(g, 0, "stance:0") && !hasPrefixID(g, 0, "stance") && !hasPrefixID(g, 0, "change") {
		t.Fatal("the owner may still switch stance this turn")
	}
}

func TestSetStanceAlreadyDefenseNoEvent(t *testing.T) {
	g := setup(t)
	g.setField(0, &Unit{Card: Card{ID: "own", Name: "Own"}, Stance: StanceDefense, SummonedTurn: 1})
	n := len(g.log)
	if err := castAPI(g, hookChoice, TriggerCast).SetStanceDefense(0); err != nil {
		t.Fatal(err)
	}
	if len(g.log) != n {
		t.Fatalf("event emitted: %+v", g.log[n:])
	}
}

func TestBoostRefused(t *testing.T) {
	g := setup(t)
	g.setField(1, &Unit{Card: Card{ID: "opp", Name: "Opp", ATK: 1, DEF: 1}, Stance: StanceAttack, SummonedTurn: 1})
	api := castAPI(g, hookChoice, TriggerCast)
	n := len(g.log)
	for name, err := range map[string]error{
		"empty slot":    api.Boost(0, 1, 0, g.turn),
		"opponent slot": api.Boost(1, 1, 0, g.turn),
		"out of range":  api.Boost(9, 1, 0, g.turn),
		"stance empty":  api.SetStanceDefense(0),
	} {
		if !errors.Is(err, ErrBadBoost) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	g.setField(0, unit(2, 2, StanceAttack, 1))
	for name, err := range map[string]error{
		"zero":        api.Boost(0, 0, 0, g.turn),
		"too big":     api.Boost(0, 10, 0, g.turn),
		"negative":    api.Boost(0, -1, 3, g.turn),
		"past turn":   api.Boost(0, 1, 0, g.turn-1),
		"wrong hook":  castAPI(g, hookActivate, TriggerCast).Boost(0, 1, 0, g.turn),
		"wrong trig":  castAPI(g, hookChoice, TriggerTurnEnd).Boost(0, 1, 0, g.turn), // per_turn is allowed since EFX-062
		"stance hook": castAPI(g, hookChoice, TriggerPerTurn).SetStanceDefense(0),
	} {
		if !errors.Is(err, ErrBadBoost) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if len(g.log) != n || len(g.fields[0][0].Mods) != 0 {
		t.Fatal("a refused call changed the game")
	}
	g.over = true
	if err := api.Boost(0, 1, 0, g.turn); err != nil || len(g.fields[0][0].Mods) != 0 {
		t.Fatalf("after game over: %v mods %v", err, g.fields[0][0].Mods)
	}
	if err := api.SetStanceDefense(0); err != nil || g.fields[0][0].Stance != StanceAttack {
		t.Fatalf("stance after game over: %v", err)
	}
}

func TestTrapTargetDEFThisBattleOnly(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.targetDEF = 3
	apply(t, g, 0, "attack:0:1")
	apply(t, g, 1, "choose:trap:0")
	wall := g.fields[1][1]
	// 8 ATK against DEF 6+3: the striker takes 1, the wall stands.
	if wall == nil || g.hp[0] != 29 || g.hp[1] != 30 {
		t.Fatalf("wall %v hp %v", wall, g.hp)
	}
	if wall.DEFBonus != 0 || len(wall.Mods) != 0 || g.effectiveDEF(1, 1) != 6 {
		t.Fatal("the trap's DEF was stored")
	}
}

func TestTrapTargetDEFIgnoredOnDirect(t *testing.T) {
	g, f := trapGame(t, true, 0)
	f.targetDEF = 3
	g.fields[1][1] = nil
	apply(t, g, 0, "attack:0:direct")
	apply(t, g, 1, "choose:trap:0")
	if g.hp[1] != 22 {
		t.Fatalf("direct damage: hp %d, want 22", g.hp[1])
	}
}

func TestFieldUnitEquipped(t *testing.T) {
	g := setup(t)
	g.setField(0, unit(2, 2, StanceAttack, 1), unit(2, 2, StanceAttack, 1))
	g.spells[0][0] = &SpellSlot{Card: swordCard(), EquipTo: 1}
	fu := castAPI(g, hookChoice, TriggerCast).OwnField()
	if len(fu) != 2 || fu[0].Equipped || !fu[1].Equipped {
		t.Fatalf("%+v", fu)
	}
}

// A boost reports only what the 99 cap let through, and nothing for a stat that gained 0.
func TestBoostEmitsOnlyAmountGainedUnderCap(t *testing.T) {
	g := setup(t)
	g.setField(0, &Unit{Card: Card{ID: "own", Name: "Own", ATK: 98, DEF: 99}, Stance: StanceAttack, SummonedTurn: 1})
	if err := castAPI(g, hookChoice, TriggerCast).Boost(0, 5, 4, g.turn); err != nil {
		t.Fatal(err)
	}
	var buffs []Event
	for _, e := range g.log {
		if e.Type == EvBuff {
			buffs = append(buffs, e)
		}
	}
	if len(buffs) != 1 || buffs[0].Detail != "atk" || buffs[0].Amount != 1 {
		t.Fatalf("buff events %+v, want one atk event of 1", buffs)
	}
}
