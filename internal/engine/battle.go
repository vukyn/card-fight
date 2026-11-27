package engine

import (
	"fmt"
	"slices"
)

// resolveAttack applies spec section 5 battle table. Indices were validated by LegalActions.
// A targeted defender destroys itself before the battle: no battle, no HP lost, and the
// attack still counts as made and resolved. An after_attack attacker still on the field
// destroys itself once the attack has resolved. Battles use effective ATK. An attacker
// that destroys the defender in battle and survives fires its Tiêu diệt effect after the
// defender's own effects and before the after_attack check. attackerMod (MinAttackMod..0, from a
// trap) lowers the attacker's effective ATK for this attack only, floored at 0.
func (g *Game) resolveAttack(p PlayerID, ai, ti int, direct bool, attackerMod int) {
	opp := other(p)
	atkUnit := g.fields[p][ai]
	if atkUnit.Attacked {
		atkUnit.ExtraAttacks-- // an attack after the first uses an extra one; legality checked it
	}
	atkUnit.Attacked = true
	atk := atkUnit.Card
	if direct {
		g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Detail: "direct", AttackerMod: attackerMod})
		g.damage(opp, max(g.effectiveATK(p, ai)+attackerMod, 0))
		g.afterAttack(p, ai, atkUnit)
		g.recall(p, ai, atkUnit)
		return
	}
	def := *g.fields[opp][ti]
	if g.hasSD(g.fields[opp][ti], SDTargeted) {
		g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Target: &def.Card})
		g.selfDestruct(opp, ti, SDTargeted)
		g.afterAttack(p, ai, atkUnit)
		return
	}
	// The Khi tấn công hook is read-only, so it runs before the attack event that carries its
	// modifier; its effect event follows that attack event.
	mod, fires := g.attackMod(p, ai, atkUnit)
	e := Event{Player: p, Type: EvAttack, Card: &atk, Target: &def.Card, AttackerMod: attackerMod}
	if mod != (AttackMod{}) {
		e.Mod = fmt.Sprintf("%d/%d", mod.TargetATK, mod.TargetDEF)
	}
	g.emit(e)
	if fires {
		g.emit(Event{Player: p, Type: EvEffect, Card: &atk, Detail: TriggerAttack})
	}
	// Both values are read before anything is destroyed, so each aura sees the field as it
	// stands at the battle. The modifier applies to this battle only; nothing is stored.
	defVal, defDefending := max(g.effectiveATK(opp, ti)+mod.TargetATK, 0), def.Stance == StanceDefense
	if defDefending {
		defVal = max(def.Card.DEF+mod.TargetDEF, 0)
	}
	diff := max(g.effectiveATK(p, ai)+attackerMod, 0) - defVal
	switch {
	case !defDefending && diff == 0:
		g.battleDestroy(opp, ti)
		g.battleDestroy(p, ai)
	case diff > 0:
		// HP damage is applied first; the destroyed monster's Bị phá / Xuống mộ run after it.
		g.damage(opp, diff)
		saved := g.battleDestroy(opp, ti)
		if !saved { // Tiêu diệt needs the defender really destroyed
			g.kill(p, ai, atkUnit)
		}
	case diff < 0:
		g.damage(p, -diff)
		if !defDefending {
			g.battleDestroy(p, ai)
		}
	}
	g.afterAttack(p, ai, atkUnit)
	g.recall(p, ai, atkUnit)
}

// recall returns a Thu hồi attacker to a random position of its owner's hand once its battle or direct
// attack has resolved, if that same unit is still in its slot and the game is not over. It is
// not a destroy: no Bị phá, no Xuống mộ; what the unit gained on the field is lost. A targeted
// self-destruct is no battle, so that branch never calls it.
func (g *Game) recall(p PlayerID, ai int, atkUnit *Unit) {
	if g.over || g.fields[p][ai] != atkUnit || !atkUnit.Card.Recall {
		return
	}
	c, slot := atkUnit.Card, ai
	g.leaveField(p, ai, func() {
		// The index is drawn after the slot empties and before the insert; the rest of the hand
		// keeps its order. Only the owner learns it (ViewEvents).
		handIdx := g.rng.IntN(len(g.hands[p]) + 1)
		g.hands[p] = slices.Insert(g.hands[p], handIdx, c)
		g.emit(Event{Player: p, Type: EvReturn, Card: &c, Slot: &slot, HandIdx: &handIdx})
	})
}

// attackMod runs the attacker's Khi tấn công hook when its card has an attack effect and the
// game is not over; fires reports whether it ran. A value outside MinAttackMod..0 counts as 0.
func (g *Game) attackMod(p PlayerID, ai int, atkUnit *Unit) (mod AttackMod, fires bool) {
	c := atkUnit.Card
	if g.effects == nil || g.over || c.Token || !c.HasTrigger(TriggerAttack) || !g.effects.Handles(c.ID) {
		return AttackMod{}, false
	}
	mod = g.effects.OnAttack(effectAPI{g: g, hook: hookAttack, owner: p, card: c, slot: ai, unit: atkUnit, trigger: TriggerAttack}, p, c)
	// Each field is clamped on its own here, a second guard behind the Lua side, which rejects
	// the whole result when any value is out of range.
	clamp := func(n int) int {
		if n < MinAttackMod || n > 0 {
			return 0
		}
		return n
	}
	return AttackMod{TargetATK: clamp(mod.TargetATK), TargetDEF: clamp(mod.TargetDEF)}, true
}

// battleDestroy destroys a unit the battle table destroys, unless its Bất tử still has a save
// this turn: then the unit stays, the save is counted and `protect` is emitted (no destroy,
// no Bị phá, no Xuống mộ). Only battle goes through here; every other destroy cannot be stopped.
// Once the battle's damage has ended the game, Bất tử no longer saves: the unit is destroyed.
func (g *Game) battleDestroy(owner PlayerID, idx int) (saved bool) {
	u := g.fields[owner][idx]
	if !g.over && g.effectiveUndying(owner, idx) > u.UndyingUsed {
		u.UndyingUsed++
		c, slot := u.Card, idx
		g.emit(Event{Player: owner, Type: EvProtect, Card: &c, Slot: &slot})
		return true
	}
	g.destroy(owner, idx)
	return false
}

// destroy empties a field slot (no other unit moves) and fires the card's Bị phá effect when
// its trigger is "destroyed"; the card then reaches the graveyard. A token vanishes
// instead: it never reaches the discard and never triggers an effect.
func (g *Game) destroy(owner PlayerID, idx int) {
	c := g.fields[owner][idx].Card
	g.leaveField(owner, idx, func() { g.emit(Event{Player: owner, Type: EvDestroy, Card: &c}) })
	if c.Token {
		return
	}
	if g.effects != nil && !g.over && c.HasTrigger("destroyed") && g.effects.Handles(c.ID) {
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: "destroyed"})
		g.effects.OnDestroyed(effectAPI{g: g, hook: hookDestroyed, owner: owner, card: c, trigger: "destroyed"}, owner, c)
	}
	g.toGraveyard(owner, c)
}

// kill fires the attacker's Tiêu diệt effect when its trigger is "kill", if that same unit
// is still in its slot and the game is not over.
func (g *Game) kill(p PlayerID, ai int, atkUnit *Unit) {
	c := atkUnit.Card
	if g.effects == nil || g.over || g.fields[p][ai] != atkUnit || !c.HasTrigger("kill") || !g.effects.Handles(c.ID) {
		return
	}
	g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: "kill"})
	g.effects.OnKill(effectAPI{g: g, hook: hookKill, owner: p, card: c, slot: ai, unit: atkUnit, trigger: "kill"}, p, c)
}

// toGraveyard puts a card into its owner's discard and fires its Xuống mộ effect when
// its trigger is "graveyard". Every route to the graveyard goes through here.
func (g *Game) toGraveyard(owner PlayerID, c Card) {
	g.discard[owner] = append(g.discard[owner], c)
	if g.effects != nil && !g.over && !c.Token && c.HasTrigger("graveyard") && g.effects.Handles(c.ID) {
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: "graveyard"})
		g.effects.OnGraveyard(effectAPI{g: g, hook: hookGraveyard, owner: owner, card: c, trigger: "graveyard"}, owner, c)
	}
}

func (g *Game) damage(victim PlayerID, amt int) {
	g.damageFrom(victim, amt, nil)
}

// damageFrom is damage with the card whose effect caused it; battle damage has none.
func (g *Game) damageFrom(victim PlayerID, amt int, source *Card) {
	g.hp[victim] -= amt
	if g.hp[victim] < 0 {
		g.hp[victim] = 0
	}
	g.emit(Event{Player: victim, Type: EvDamage, Amount: amt, Card: source})
	if g.hp[victim] <= 0 {
		g.gameOver(other(victim), "hp_zero")
	}
}
