package engine

import (
	"errors"
	"slices"
	"testing"
)

// EFX-080: a negated monster has its effects and keywords off while it stands on the field. Two
// sources: a continuous spell with negate_monsters (Silencing Seal) negates every monster on both
// fields while it stands; NegateOpponentMonsters (Royal Edict) negates every monster on the caster's
// opponent's field until the end of the turn, and that opponent takes no battle damage that turn.

// negFake handles every card, gives each on_field source the bonus configured for its id and
// records every monster hook it runs as "<hook>:<card id>".
type negFake struct {
	hookFake
	bonus map[string]FieldBonus
	ran   []string
}

func (f *negFake) rec(hook string, c Card) { f.ran = append(f.ran, hook+":"+c.ID) }

func (f *negFake) OnField(_ EffectAPI, _ PlayerID, c Card) FieldBonus { return f.bonus[c.ID] }
func (f *negFake) OnAttack(_ EffectAPI, _ PlayerID, c Card) AttackMod {
	f.rec(TriggerAttack, c)
	return AttackMod{}
}
func (f *negFake) OnKill(_ EffectAPI, _ PlayerID, c Card)        { f.rec("kill", c) }
func (f *negFake) OnTurnEnd(_ EffectAPI, _ PlayerID, c Card)     { f.rec(TriggerTurnEnd, c) }
func (f *negFake) OnTurnStart(_ EffectAPI, _ PlayerID, c Card)   { f.rec(TriggerTurnStart, c) }
func (f *negFake) OnHeal(_ EffectAPI, _ PlayerID, c Card, _ int) { f.rec(TriggerHeal, c) }
func (f *negFake) OnSummoned(_ EffectAPI, _ PlayerID, c Card)    { f.rec(TriggerSummoned, c) }
func (f *negFake) OnLeave(_ EffectAPI, _ PlayerID, c Card)       { f.rec(TriggerLeave, c) }
func (f *negFake) OnDestroyed(_ EffectAPI, _ PlayerID, c Card)   { f.rec("destroyed", c) }
func (f *negFake) OnGraveyard(_ EffectAPI, _ PlayerID, c Card)   { f.rec("graveyard", c) }
func (f *negFake) OnActivate(_ EffectAPI, _ PlayerID, c Card, _ string) {
	f.rec(TriggerPerTurn, c)
}
func (f *negFake) OnControllerTurnStart(_ EffectAPI, _ PlayerID, c Card) {
	f.rec(TriggerControllerTurnStart, c)
}

// ranHook reports whether f ran hook for the card id.
func (f *negFake) ranHook(hook, id string) bool { return slices.Contains(f.ran, hook+":"+id) }

// negUnit is an attack-stance unit summoned on turn 1 whose card lists the given triggers.
func negUnit(id string, atk, def int, triggers ...string) *Unit {
	var effs []Effect
	for _, tr := range triggers {
		effs = append(effs, Effect{Trigger: tr})
	}
	return &Unit{Card: Card{ID: id, Name: id, ATK: atk, DEF: def, Effects: effs}, Stance: StanceAttack, SummonedTurn: 1}
}

// silencingSeal is Silencing Seal's data: 4 HP to cast, 3 turns, every monster negated.
func silencingSeal() Card {
	return Card{
		ID: "silencing_seal", Name: "Silencing Seal", Type: CardTypeSpell, Spell: SpellContinuous,
		Text:       "Tồn tại 3 lượt.",
		Continuous: ContinuousStats{Turns: 3, CastHP: 4, NegateMonsters: true},
	}
}

// putSeal stands a resolved Silencing Seal in p's zone z.
func putSeal(g *Game, p PlayerID, z int) {
	g.spells[p][z] = &SpellSlot{Card: silencingSeal(), EquipTo: -1, TurnsLeft: 3}
}

func royalEdict() Card {
	return Card{ID: "royal_edict", Name: "Royal Edict", Type: CardTypeSpell, Spell: SpellInstant, Effects: []Effect{{Trigger: TriggerCast}}}
}

// castEdict runs Royal Edict's on_cast call for p.
func castEdict(t *testing.T, g *Game, p PlayerID) {
	t.Helper()
	api := effectAPI{g: g, hook: hookCast, owner: p, card: royalEdict(), slot: -1, trigger: TriggerCast}
	if err := api.NegateOpponentMonsters(); err != nil {
		t.Fatalf("NegateOpponentMonsters: %v", err)
	}
}

// negGame is setup with f installed.
func negGame(t *testing.T, f *negFake) *Game {
	t.Helper()
	g := setup(t)
	if f == nil {
		f = &negFake{}
	}
	g.effects = f
	return g
}

func TestSealTurnsOffOnFieldAurasOnBothSides(t *testing.T) {
	grant := AuraGrant{To: AuraTarget{Presence: Presence{Name: "B"}}, ATK: 1, Undying: 1}
	f := &negFake{bonus: map[string]FieldBonus{"src": {Self: 2, Others: 1, SelfDEF: 3, Grants: []AuraGrant{grant}}}}
	g := negGame(t, f)
	for _, p := range []PlayerID{0, 1} {
		g.setField(p, negUnit("src", 1, 1, TriggerOnField), negUnit("B", 2, 2))
	}
	for _, p := range []PlayerID{0, 1} {
		if g.atkAura(p, 0) != 2 || g.atkAura(p, 1) != 2 || g.defAura(p, 0) != 3 || g.effectiveUndying(p, 1) != 1 {
			t.Fatalf("seat %d before the seal: aura %d %d def %d undying %d", p, g.atkAura(p, 0), g.atkAura(p, 1), g.defAura(p, 0), g.effectiveUndying(p, 1))
		}
	}
	putSeal(g, 1, 0)
	for _, p := range []PlayerID{0, 1} {
		if g.atkAura(p, 0) != 0 || g.atkAura(p, 1) != 0 || g.defAura(p, 0) != 0 || g.effectiveUndying(p, 1) != 0 {
			t.Fatalf("seat %d under the seal: aura %d %d def %d undying %d, want all 0", p, g.atkAura(p, 0), g.atkAura(p, 1), g.defAura(p, 0), g.effectiveUndying(p, 1))
		}
		if g.effectiveATK(p, 0) != 1 || g.effectiveDEF(p, 0) != 1 {
			t.Fatalf("seat %d: printed stats %d/%d, want 1/1", p, g.effectiveATK(p, 0), g.effectiveDEF(p, 0))
		}
	}
}

func TestSealKeepsPrintedStatsBonusesAndEquips(t *testing.T) {
	g := negGame(t, nil)
	u := negUnit("a", 3, 2)
	u.ATKBonus, u.DEFBonus = 1, 1
	u.Card.Undying, u.Card.Taunt, u.Card.Flying, u.Card.WaterImmune = 2, true, true, true
	g.setField(0, u)
	g.spells[0][1] = &SpellSlot{Card: Card{ID: "eq", Name: "Eq", Type: CardTypeSpell, Spell: SpellEquip,
		Equip: EquipStats{ATK: 2, DEF: 1, Undying: 1, Taunt: true, Flying: true, WaterImmune: true}}, EquipTo: 0}
	putSeal(g, 0, 0)
	if !g.negated(0, 0) {
		t.Fatal("unit not negated under the seal")
	}
	if g.effectiveATK(0, 0) != 6 || g.effectiveDEF(0, 0) != 4 {
		t.Fatalf("ATK %d DEF %d, want 6 / 4 (printed + bonus + equip)", g.effectiveATK(0, 0), g.effectiveDEF(0, 0))
	}
	if g.effectiveUndying(0, 0) != 1 || !g.effectiveTaunt(0, 0) || !g.effectiveFlying(0, 0) || !g.effectiveWaterImmune(0, 0) {
		t.Fatalf("equip grants lost: undying %d taunt %v flying %v water %v", g.effectiveUndying(0, 0), g.effectiveTaunt(0, 0), g.effectiveFlying(0, 0), g.effectiveWaterImmune(0, 0))
	}
	v := g.View(1).Opponent.Field[0]
	if !v.Negated || v.UndyingBonus != 1 || !v.TauntGranted || !v.FlyingGranted || !v.WaterImmuneGranted {
		t.Fatalf("view %+v: want negated, undying_bonus 1 and every keyword shown as granted", v)
	}
}

func TestSealTurnsOffPrintedKeywords(t *testing.T) {
	g := negGame(t, nil)
	u := negUnit("a", 3, 2)
	u.Card.Undying, u.Card.Taunt, u.Card.Flying, u.Card.WaterImmune, u.Card.ExposesSets = 2, true, true, true, true
	g.setField(0, u)
	putSeal(g, 1, 0)
	if g.effectiveUndying(0, 0) != 0 || g.effectiveTaunt(0, 0) || g.effectiveFlying(0, 0) || g.effectiveWaterImmune(0, 0) || g.exposed(0) {
		t.Fatalf("printed keywords still on: undying %d taunt %v flying %v water %v exposed %v", g.effectiveUndying(0, 0), g.effectiveTaunt(0, 0), g.effectiveFlying(0, 0), g.effectiveWaterImmune(0, 0), g.exposed(0))
	}
	v := g.View(0).Me.Field[0]
	if !v.Negated || v.UndyingBonus != 0 || v.TauntGranted || v.FlyingGranted || v.WaterImmuneGranted {
		t.Fatalf("view %+v", v)
	}
}

func TestSealTauntAndFlyingNoLongerShapeAttacks(t *testing.T) {
	g := negGame(t, nil)
	g.forcePhase(PhaseBattle)
	atk := negUnit("flyer", 5, 1)
	atk.Card.Flying = true
	taunt := negUnit("taunt", 1, 1)
	taunt.Card.Taunt = true
	g.setField(0, atk)
	g.setField(1, taunt, negUnit("plain", 1, 1))
	if got := legalIDs(g, 0); slices.Contains(got, "attack:0:1") || slices.Contains(got, "attack:0:direct") {
		t.Fatalf("before the seal %v: taunt must force the target and stop Bay", got)
	}
	putSeal(g, 0, 0)
	got := legalIDs(g, 0)
	if !slices.Contains(got, "attack:0:0") || !slices.Contains(got, "attack:0:1") || slices.Contains(got, "attack:0:direct") {
		t.Fatalf("under the seal %v: want both targets and no direct attack", got)
	}
}

func TestSealLiftsAtOnceWhenItLeaves(t *testing.T) {
	g := negGame(t, nil)
	taunt := negUnit("taunt", 1, 1)
	taunt.Card.Taunt = true
	g.setField(1, taunt)
	putSeal(g, 0, 2)
	if g.effectiveTaunt(1, 0) {
		t.Fatal("taunt on under the seal")
	}
	g.destroySpellZone(0, 2)
	if !g.effectiveTaunt(1, 0) || g.negated(1, 0) {
		t.Fatal("taunt still off after the seal left")
	}
}

func TestPendingOrFaceDownSealNegatesNothing(t *testing.T) {
	g := negGame(t, nil)
	g.setField(1, negUnit("a", 1, 1))
	g.spells[0][0] = &SpellSlot{Card: silencingSeal(), EquipTo: -1, Pending: true}
	if g.negated(1, 0) {
		t.Fatal("a Pending seal negates")
	}
	g.spells[0][0] = &SpellSlot{Card: silencingSeal(), EquipTo: -1, FaceDown: true}
	if g.negated(1, 0) {
		t.Fatal("a face-down seal negates")
	}
}

func TestSealUndyingDoesNotSave(t *testing.T) {
	g := negGame(t, nil)
	g.forcePhase(PhaseBattle)
	def := negUnit("phoenix", 1, 1)
	def.Card.Undying = 2
	g.setField(0, negUnit("a", 9, 1))
	g.setField(1, def)
	putSeal(g, 0, 0)
	evs := mustApply(t, g, 0, "attack:0:0")
	if g.fields[1][0] != nil || len(eventsOf(evs, EvProtect)) != 0 {
		t.Fatalf("Bất tử saved a negated unit: %v", typesOf(evs))
	}
}

func TestSealRecallAndSelfDestructAfterAttackOff(t *testing.T) {
	g := negGame(t, nil)
	g.forcePhase(PhaseBattle)
	recall := negUnit("assassin", 5, 1)
	recall.Card.Recall = true
	sd := negUnit("bomber", 3, 1)
	sd.Card.SelfDestruct = []string{SDAfterAttack}
	g.setField(0, recall, sd)
	putSeal(g, 1, 0)
	mustApply(t, g, 0, "attack:0:direct")
	mustApply(t, g, 0, "attack:1:direct")
	if g.fields[0][0] != recall || g.fields[0][1] != sd {
		t.Fatalf("field %v: Thu hồi or Tự huỷ ran on a negated unit", fieldIDs(g, 0))
	}
	if g.hp[1] != g.rules.StartHP-8 {
		t.Fatalf("hp %d, want both attacks' damage", g.hp[1])
	}
}

func TestSealTargetedSelfDestructOff(t *testing.T) {
	g := negGame(t, nil)
	g.forcePhase(PhaseBattle)
	def := negUnit("trick", 1, 1)
	def.Card.SelfDestruct = []string{SDTargeted}
	g.setField(0, negUnit("a", 5, 1))
	g.setField(1, def)
	putSeal(g, 0, 0)
	evs := mustApply(t, g, 0, "attack:0:0")
	if len(eventsOf(evs, EvSelfDestruct)) != 0 || g.hp[1] != g.rules.StartHP-4 {
		t.Fatalf("events %v hp %d: want a plain battle", typesOf(evs), g.hp[1])
	}
}

func TestSealHandEmptySelfDestructOff(t *testing.T) {
	g := negGame(t, nil)
	sd := negUnit("lonely", 1, 1)
	sd.Card.SelfDestruct = []string{SDHandEmpty}
	g.setField(0, sd)
	putSeal(g, 0, 0)
	g.checkHandEmpty()
	g.advance()
	if g.fields[0][0] != sd {
		t.Fatal("hand_empty self-destroyed a negated unit")
	}
}

func TestSealAttackNeedsNoLongerBlocks(t *testing.T) {
	g := negGame(t, nil)
	g.forcePhase(PhaseBattle)
	u := negUnit("needy", 3, 1)
	u.Card.AttackNeeds = &Presence{Name: "Friend"}
	g.setField(0, u)
	if slices.Contains(legalIDs(g, 0), "attack:0:direct") {
		t.Fatal("attack_needs not blocking before the seal")
	}
	putSeal(g, 0, 0)
	if !slices.Contains(legalIDs(g, 0), "attack:0:direct") || g.attackAsleep(0, 0) {
		t.Fatal("a negated attack_needs still blocks")
	}
}

func TestSealPerTurnNotListed(t *testing.T) {
	g := negGame(t, nil)
	g.setField(0, negUnit("queen", 1, 1, TriggerPerTurn))
	if !slices.Contains(legalIDs(g, 0), "activate:field:0") {
		t.Fatal("activation not listed before the seal")
	}
	putSeal(g, 1, 0)
	if slices.Contains(legalIDs(g, 0), "activate:field:0") {
		t.Fatal("a negated monster's Mỗi lượt is listed")
	}
}

func TestSealBattleTriggersNotRaised(t *testing.T) {
	f := &negFake{}
	g := negGame(t, f)
	g.forcePhase(PhaseBattle)
	g.setField(0, negUnit("killer", 9, 1, TriggerAttack, "kill"))
	g.setField(1, negUnit("victim", 1, 1))
	putSeal(g, 0, 0)
	mustApply(t, g, 0, "attack:0:0")
	if f.ranHook(TriggerAttack, "killer") || f.ranHook("kill", "killer") {
		t.Fatalf("ran %v: Khi tấn công / Tiêu diệt of a negated attacker", f.ran)
	}
}

func TestSealTurnTriggersNotRaised(t *testing.T) {
	f := &negFake{}
	g := negGame(t, f)
	g.setField(0, negUnit("ender", 1, 1, TriggerTurnEnd))
	g.setField(1, negUnit("starter", 1, 1, TriggerTurnStart, TriggerControllerTurnStart))
	putSeal(g, 0, 0)
	mustApply(t, g, 0, "end_turn")
	if len(f.ran) != 0 {
		t.Fatalf("ran %v, want no Cuối lượt / Đầu lượt of a negated monster", f.ran)
	}
}

func TestSealHealAndSummonedTriggersNotRaised(t *testing.T) {
	f := &negFake{}
	g := negGame(t, f)
	g.setField(0, negUnit("sovereign", 1, 1, TriggerHeal))
	g.hp[0] = 20
	putSeal(g, 1, 0)
	if got := healAPI(g, 0).Heal(2); got != 2 {
		t.Fatalf("heal %d, want 2", got)
	}
	g.resolveQueued()
	g.hands[0] = []Card{negUnit("baby", 1, 1, TriggerSummoned).Card}
	mustApply(t, g, 0, "summon:0:1:attack")
	if len(f.ran) != 0 {
		t.Fatalf("ran %v, want no Khi hồi máu / Khi được Triệu hồi thường", f.ran)
	}
}

func TestNegatedMonsterLeaveEffectsStillRun(t *testing.T) {
	f := &negFake{}
	g := negGame(t, f)
	g.forcePhase(PhaseBattle)
	g.setField(0, negUnit("a", 9, 1))
	g.setField(1, negUnit("dying", 1, 1, "destroyed", "graveyard", TriggerLeave))
	putSeal(g, 0, 0)
	mustApply(t, g, 0, "attack:0:0")
	for _, hook := range []string{"destroyed", "graveyard", TriggerLeave} {
		if !f.ranHook(hook, "dying") {
			t.Fatalf("ran %v, want %s of the destroyed negated monster", f.ran, hook)
		}
	}
}

func TestRoyalEdictNegatesOnlyTheOpponentIncludingLaterArrivals(t *testing.T) {
	g := negGame(t, nil)
	taunt := negUnit("taunt", 1, 1)
	taunt.Card.Taunt = true
	mine := negUnit("mine", 1, 1)
	mine.Card.Taunt = true
	g.setField(0, mine)
	g.setField(1, taunt)
	start := len(g.log)
	castEdict(t, g, 0)
	evs := eventsOf(g.log[start:], EvNegateMonsters)
	if len(evs) != 1 || evs[0].Player != 0 || evs[0].Card == nil || evs[0].Card.ID != "royal_edict" {
		t.Fatalf("events %+v, want one negate_monsters by seat 0 naming the spell", g.log[start:])
	}
	if !g.negated(1, 0) || g.effectiveTaunt(1, 0) || g.negated(0, 0) || !g.effectiveTaunt(0, 0) {
		t.Fatal("the edict must negate the opponent's monsters only")
	}
	g.fields[1][2] = negUnit("late", 1, 1)
	if !g.negated(1, 2) {
		t.Fatal("a monster arriving after the cast is not negated")
	}
	v := g.View(1)
	if !v.Me.Field[2].Negated || !v.Me.NoBattleDamage || v.Opponent.NoBattleDamage || v.Opponent.Field[0].Negated {
		t.Fatalf("views: me %+v opp %+v", v.Me, v.Opponent)
	}
	g.turn++
	if g.negated(1, 0) || g.View(1).Me.NoBattleDamage {
		t.Fatal("the edict lasts past its turn")
	}
}

func TestRoyalEdictBlocksOnlyBattleDamageToTheOpponent(t *testing.T) {
	g := negGame(t, nil)
	g.forcePhase(PhaseBattle)
	weak := negUnit("weak", 1, 1)
	g.setField(0, negUnit("a", 5, 1), negUnit("b", 5, 1), weak)
	g.setField(1, negUnit("small", 2, 1), negUnit("big", 4, 1))
	castEdict(t, g, 0)
	start := len(g.log)
	// Battle excess: 5 against 2 would deal 3.
	mustApply(t, g, 0, "attack:0:0")
	if g.hp[1] != g.rules.StartHP || g.fields[1][0] != nil {
		t.Fatalf("hp %d, field %v: want the unit destroyed and no damage", g.hp[1], fieldIDs(g, 1))
	}
	wards := eventsOf(g.log[start:], EvWard)
	if len(wards) != 1 || wards[0].Player != 1 || wards[0].Amount != 3 || wards[0].Detail != wardDetailBattle || wards[0].Card == nil || wards[0].Card.ID != "royal_edict" {
		t.Fatalf("ward events %+v, want one battle ward of 3 naming the edict", wards)
	}
	if len(eventsOf(g.log[start:], EvDamage)) != 0 {
		t.Fatal("a damage event for prevented battle damage")
	}
	// The caster's own battle damage still applies: 1 against 4 costs 3.
	mustApply(t, g, 0, "attack:2:1")
	if g.hp[0] != g.rules.StartHP-3 {
		t.Fatalf("caster hp %d, want 3 lost", g.hp[0])
	}
	// Effect damage still hits the opponent.
	api := effectAPI{g: g, hook: hookCast, owner: 0, card: royalEdict(), slot: -1, trigger: TriggerCast}
	if got := api.Damage(2); got != 2 || g.hp[1] != g.rules.StartHP-2 {
		t.Fatalf("effect damage %d, hp %d", got, g.hp[1])
	}
	// A direct attack deals nothing.
	g.fields[1][1] = nil
	mustApply(t, g, 0, "attack:1:direct")
	if g.hp[1] != g.rules.StartHP-2 {
		t.Fatalf("hp %d after a direct attack under the edict", g.hp[1])
	}
	// Next turn: normal again.
	g.turn++
	g.damage(1, 4)
	if g.hp[1] != g.rules.StartHP-6 {
		t.Fatalf("hp %d next turn, want the damage dealt", g.hp[1])
	}
}

func TestNegateOpponentMonstersGuards(t *testing.T) {
	g := negGame(t, nil)
	g.setField(1, negUnit("a", 1, 1))
	api := effectAPI{g: g, hook: hookActivate, owner: 0, card: royalEdict(), slot: -1, trigger: TriggerPerTurn}
	if err := api.NegateOpponentMonsters(); !errors.Is(err, ErrBadNegate) || g.negated(1, 0) {
		t.Fatalf("outside on_cast: err %v, negated %v", err, g.negated(1, 0))
	}
	g.ForceGameOverForTest(0)
	api.hook = hookCast
	if err := api.NegateOpponentMonsters(); !errors.Is(err, ErrBadNegate) {
		t.Fatalf("after game over: err %v", err)
	}
}

func TestSealCastPaysHPAndNeedsMore(t *testing.T) {
	g := negGame(t, nil)
	g.hands[0] = []Card{silencingSeal()}
	start := len(g.log)
	mustApply(t, g, 0, "cast:0")
	if g.hp[0] != g.rules.StartHP-4 {
		t.Fatalf("hp %d, want 4 paid", g.hp[0])
	}
	costs := eventsOf(g.log[start:], EvCost)
	if len(costs) != 1 || costs[0].Amount != 4 || costs[0].Detail != "hp" || costs[0].Card == nil || costs[0].Card.ID != "silencing_seal" {
		t.Fatalf("cost events %+v", costs)
	}
	if s := g.spells[0][0]; s == nil || s.Pending || s.TurnsLeft != 3 {
		t.Fatalf("zone %+v, want the seal standing with 3 turns", s)
	}
	g.hands[0] = []Card{silencingSeal()}
	g.hp[0] = 4
	if slices.Contains(legalIDs(g, 0), "cast:0") {
		t.Fatal("cast listed at 4 HP")
	}
	g.hp[0] = 5
	if !slices.Contains(legalIDs(g, 0), "cast:0") {
		t.Fatal("cast not listed at 5 HP")
	}
}

func TestSealDeflectOff(t *testing.T) {
	g := deflectGame(t)
	putSeal(g, 0, 0)
	mustApply(t, g, 0, "attack:0:0")
	if g.decision != nil || g.fields[1][0] != nil {
		t.Fatalf("decision %+v, field %v: a negated Deflect must not open", g.decision, fieldIDs(g, 1))
	}
}

func TestSealHatchOff(t *testing.T) {
	g := negGame(t, nil)
	egg := &Unit{Card: Card{ID: "egg_token", Name: "Egg", DEF: 1, Token: true, Hatch: &Hatch{At: 1, Count: 1, Into: Card{ID: "chick_token", Name: "Chick", ATK: 1, DEF: 1}}}, Stance: StanceDefense}
	g.setField(0, egg)
	putSeal(g, 1, 0)
	g.hatchUnits(0)
	if g.fields[0][0] != egg || egg.Counters["egg"] != 0 || len(g.offers) != 0 {
		t.Fatalf("a negated egg hatched or gained a counter: %+v", egg)
	}
}
