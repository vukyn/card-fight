package engine

import (
	"fmt"
	"strconv"
)

// spendAttack uses up one attack of u: its first, or one extra attack when it already attacked
// (legality checked it had one). A resolved attack and a cancelled one (EFX-034) both spend it.
func spendAttack(u *Unit) {
	if u.Attacked {
		u.ExtraAttacks--
	}
	u.Attacked = true
}

// resolveAttack applies spec section 5 battle table. Indices were validated by LegalActions.
// A targeted defender destroys itself before the battle: no battle, no HP lost, and the
// attack still counts as made and resolved. An after_attack attacker still on the field
// destroys itself once the attack has resolved. Battles use effective ATK. An attacker
// that destroys the defender in battle and survives fires its Tiêu diệt effect after the
// defender's own effects and before the after_attack check. attackerMod (MinAttackMod..0, from a
// trap) lowers the attacker's effective ATK for this attack only, floored at 0.
// The rest of the attack runs as steps (RUL-018): the Khi tấn công trigger resolves at a
// checkpoint before the values are read; the battle's destroys and Tiêu diệt are queued and
// resolve at the checkpoint before after_attack; Thu hồi comes last.
func (g *Game) resolveAttack(p PlayerID, ai, ti int, direct bool, attackerMod, trapTargetDEF int) {
	opp := other(p)
	atkUnit := g.fields[p][ai]
	spendAttack(atkUnit)
	atk := atkUnit.Card
	afterAttack := func(g *Game) { g.afterAttack(p, ai, atkUnit) }
	recall := func(g *Game) { g.recallAfterAttack(p, ai, atkUnit) }
	if direct {
		g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Detail: "direct", AttackerMod: attackerMod})
		g.damage(opp, max(g.effectiveATK(p, ai)+attackerMod, 0))
		g.then(stepCheckpoint, afterAttack, stepCheckpoint, recall)
		return
	}
	defUnit := g.fields[opp][ti]
	if g.hasSD(opp, defUnit, SDTargeted) {
		def := defUnit.Card
		g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Target: &def})
		g.selfDestruct(opp, ti, SDTargeted)
		g.then(stepCheckpoint, afterAttack, stepCheckpoint)
		return
	}
	b := &battle{p: p, ai: ai, ti: ti, atk: atkUnit, def: defUnit, attackerMod: attackerMod, trapTargetDEF: trapTargetDEF}
	def := defUnit.Card
	g.emit(Event{Player: p, Type: EvAttack, Card: &atk, Target: &def, AttackerMod: attackerMod})
	// Khi tấn công is a link: its modifier is stored on the battle when it resolves (OC4).
	g.raiseAttack(b)
	g.then(stepCheckpoint, b.values, stepCheckpoint, afterAttack, stepCheckpoint, recall)
}

// battle is a battle between two units, carried across the steps of its attack.
type battle struct {
	p           PlayerID
	ai, ti      int
	atk, def    *Unit
	attackerMod int
	// trapTargetDEF is the fired trap's DEF bonus for the attacked monster, this battle only (EFX-059).
	trapTargetDEF int
	mod           AttackMod // the attacker's Khi tấn công modifier, set when that link resolves
}

// values reads both values, deals the damage and destroys what the battle table destroys; the
// destroyed cards' effects and the attacker's Tiêu diệt are raised for the next checkpoint.
// Nothing happens when the game is over or either unit left its slot meanwhile.
func (b *battle) values(g *Game) {
	p, opp := b.p, other(b.p)
	if g.over || g.fields[p][b.ai] != b.atk || g.fields[opp][b.ti] != b.def {
		return
	}
	mod := b.mod
	// Both values are read before anything is destroyed, so each aura sees the field as it
	// stands at the battle. The modifier applies to this battle only; nothing is stored.
	defVal, defDefending := max(g.effectiveATK(opp, b.ti)+mod.TargetATK, 0), b.def.Stance == StanceDefense
	if defDefending {
		defVal = max(g.effectiveDEF(opp, b.ti)+mod.TargetDEF+b.trapTargetDEF, 0)
	}
	diff := max(g.effectiveATK(p, b.ai)+b.attackerMod, 0) - defVal
	switch {
	case !defDefending && diff == 0:
		// Both leave the field before either's effects run (OC3); the defender's resolve first.
		// A tie where both leave opens no battle-destroy window: no killer survives (EFX-064). When
		// Bất tử saved one side, the other side's owner gets it (the guard checks the killer).
		defSaved := g.battleDestroy(opp, b.ti)
		if !g.battleDestroy(p, b.ai) {
			g.openBattleDestroyWindow(p, b.ai, b.atk.Card, b.ti, b.def)
		}
		if !defSaved {
			g.openBattleDestroyWindow(opp, b.ti, b.def.Card, b.ai, b.atk)
		}
	case diff > 0:
		// HP damage is applied first; the destroyed monster's Bị phá / Xuống mộ run after it.
		// A battle won against a Defense monster deals no HP damage (RUL-026).
		if !defDefending {
			g.damage(opp, diff)
		}
		saved := g.battleDestroy(opp, b.ti)
		if !saved { // Tiêu diệt needs the defender really destroyed
			g.kill(p, b.ai, b.atk)
			// The window comes after the destroy and before the queued triggers drain (EFX-064).
			g.openBattleDestroyWindow(opp, b.ti, b.def.Card, b.ai, b.atk)
		}
	case diff < 0:
		g.damage(p, -diff)
		if !defDefending && !g.battleDestroy(p, b.ai) {
			g.openBattleDestroyWindow(p, b.ai, b.atk.Card, b.ti, b.def)
		}
	}
}

// recallAfterAttack returns a Thu hồi attacker to a random position of its owner's hand once its battle or direct
// attack has resolved, if that same unit is still in its slot and the game is not over. It is
// not a destroy: no Bị phá, no Xuống mộ; what the unit gained on the field is lost. A targeted
// self-destruct is no battle, so that branch never calls it.
func (g *Game) recallAfterAttack(p PlayerID, ai int, atkUnit *Unit) {
	if g.over || g.fields[p][ai] != atkUnit || !atkUnit.Card.Recall || g.negated(p, ai) {
		return
	}
	g.returnToHand(p, ai)
}

// raiseAttack raises the attacker's Khi tấn công when its card has an attack effect and the
// game is not over. When it resolves (same unit in its slot, game not over) it runs the read-only
// hook, stores the modifier on the battle and emits the effect event carrying it (Ruling 5). A
// value outside MinAttackMod..0 counts as 0.
func (g *Game) raiseAttack(b *battle) {
	p, ai, atkUnit := b.p, b.ai, b.atk
	c := atkUnit.Card
	if g.effects == nil || g.over || c.Token || !c.HasTrigger(TriggerAttack) || !g.effects.Handles(c.ID) || g.negated(p, ai) {
		return
	}
	g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerAttack, slot: ai, unit: atkUnit, zone: -1, resolve: func(g *Game) {
		if g.over || g.fields[p][ai] != atkUnit {
			return
		}
		mod := g.effects.OnAttack(effectAPI{g: g, hook: hookAttack, owner: p, card: c, slot: ai, unit: atkUnit, trigger: TriggerAttack}, p, c)
		// Each field is clamped on its own here, a second guard behind the Lua side, which rejects
		// the whole result when any value is out of range.
		clamp := func(n int) int {
			if n < MinAttackMod || n > 0 {
				return 0
			}
			return n
		}
		b.mod = AttackMod{TargetATK: clamp(mod.TargetATK), TargetDEF: clamp(mod.TargetDEF)}
		e := Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerAttack}
		if b.mod != (AttackMod{}) {
			e.Mod = fmt.Sprintf("%d/%d", b.mod.TargetATK, b.mod.TargetDEF)
		}
		g.emit(e)
	}})
}

// battleDestroy destroys a unit the battle table destroys, unless its side has a turn-wide
// destroy ward (EFX-055: the unit stays, `ward` with detail "turn", no Bất tử save spent) or its
// Bất tử still has a save this turn (the unit stays, the save is counted and `protect` is
// emitted). A kept unit is no destroy: no destroy event, no Bị phá, no Xuống mộ, no Tiêu diệt and
// no battle-destroy window. Only battle goes through here; besides the destroy ward and an
// equip's immunity (destroyByEffect), no other destroy can be stopped. Once the battle's damage
// has ended the game, neither saves: the unit is destroyed.
func (g *Game) battleDestroy(owner PlayerID, idx int) (saved bool) {
	u := g.fields[owner][idx]
	if !g.over && g.destroyWarded(owner) {
		g.keepWarded(owner, idx)
		return true
	}
	if !g.over && g.effectiveUndying(owner, idx) > u.UndyingUsed {
		u.UndyingUsed++
		c, slot := u.Card, idx
		g.emit(Event{Player: owner, Type: EvProtect, Card: &c, Slot: &slot})
		return true
	}
	g.destroy(owner, idx)
	return false
}

// destroy empties a field slot (no other unit moves): the slot empties with the destroy event,
// the unit's equips detach and leave (each raising its Khi quái được gắn bị phá, zone order), and
// the card reaches the graveyard at once (OC5). Its Bị phá, then its Xuống mộ, are raised after
// the equips', so they resolve at the next checkpoint with the card already in the graveyard. A
// token vanishes instead: it never reaches the discard and never triggers an effect.
func (g *Game) destroy(owner PlayerID, idx int) {
	c := g.fields[owner][idx].Card
	// The field's side counts the destroy for its continuous spells' Khi quái của bạn bị phá, raised
	// after the card's own Bị phá / Xuống mộ (EFX-069).
	home := g.homeOf(owner, g.fields[owner][idx]) // a foreign unit goes to its owner's graveyard (RUL-021)
	faction := c.Faction
	if c.Token || c.Created {
		faction = "" // a token or created card reports no faction, so it never matches a real copy
	}
	defer g.raiseAllyDestroyed(owner, AttackSide{Slot: idx, Owner: int(home), ID: c.ID, Name: c.Name, Faction: faction})
	u := g.leaveField(owner, idx, func() { g.emit(Event{Player: owner, Type: EvDestroy, Card: &c, Foreign: home != owner}) }, func(eo PlayerID, z int, equip Card) { g.fireEquipDestroyed(eo, z, equip) })
	g.announceMaterialDestroy(owner, idx, u)
	if c.Token || c.Created {
		g.materialToGraveyard(owner, u.Material)
		return // a token or a created card (EFX-065) vanishes
	}
	g.discard[home] = append(g.discard[home], c)
	if g.effects != nil && !g.over && c.HasTrigger("destroyed") && g.effects.Handles(c.ID) {
		g.raise(&link{kind: linkTrigger, controller: home, card: c, trigger: "destroyed", slot: idx, zone: -1, resolve: func(g *Game) {
			if g.over {
				return
			}
			g.emit(Event{Player: home, Type: EvEffect, Card: &c, Detail: "destroyed"})
			g.effects.OnDestroyed(effectAPI{g: g, hook: hookDestroyed, owner: home, card: c, trigger: "destroyed"}, home, c)
		}})
	}
	g.raiseGraveyard(home, c)
	g.materialToGraveyard(owner, u.Material) // the material's own Xuống mộ comes after the top's (RUL-022)
}

// kill raises the attacker's Tiêu diệt effect when its trigger is "kill", then the Tiêu diệt of
// every attached equip that lists it (CRD-022, Nine-Spur Rooster); each resolves only if that same
// unit is still in its slot and the game is not over.
func (g *Game) kill(p PlayerID, ai int, atkUnit *Unit) {
	if g.effects == nil || g.over {
		return
	}
	defer g.equipKills(p, ai, atkUnit)
	c := atkUnit.Card
	// A negated killer runs no Tiêu diệt of its own; its equips' still fire (EFX-080).
	if !c.HasTrigger("kill") || !g.effects.Handles(c.ID) || g.negated(p, ai) {
		return
	}
	g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: "kill", slot: ai, unit: atkUnit, zone: -1, resolve: func(g *Game) {
		if g.over || g.fields[p][ai] != atkUnit {
			return
		}
		g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: "kill"})
		g.effects.OnKill(effectAPI{g: g, hook: hookKill, owner: p, card: c, slot: ai, unit: atkUnit, trigger: "kill"}, p, c)
	}})
}

// equipKills raises the Tiêu diệt of each equip attached to the killer (CRD-022), in
// attachedEquips order, for the equip's owner: an effect event with the equip's zone, then on_kill
// with no source unit and ctx.equipped() naming the killer. It resolves only while the killer is
// still in its slot and the equip is still in its zone, attached to it.
func (g *Game) equipKills(p PlayerID, ai int, atkUnit *Unit) {
	if g.over || g.fields[p][ai] != atkUnit {
		return
	}
	for _, r := range g.attachedEquips(p, ai) {
		c, owner, z, slot := r.slot.Card, r.owner, r.zone, r.slot
		if !c.HasTrigger("kill") || !g.effects.Handles(c.ID) {
			continue
		}
		g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: "kill", slot: -1, zone: z, resolve: func(g *Game) {
			if g.over || g.fields[p][ai] != atkUnit || g.spells[owner][z] != slot || slot.EquipTo != ai {
				return
			}
			g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Zone: strconv.Itoa(z), Detail: "kill"})
			g.effects.OnKill(effectAPI{g: g, hook: hookKill, owner: owner, card: c, slot: -1, trigger: "kill", equip: &equipSource{owner: p, slot: ai, unit: atkUnit}}, owner, c)
		}})
	}
}

// toGraveyard puts a card into its owner's discard and raises its Xuống mộ effect when its
// trigger is "graveyard". Every route to the graveyard goes through here (destroy appends and
// raises itself, to raise Bị phá in between).
func (g *Game) toGraveyard(owner PlayerID, c Card) {
	if c.Created {
		return // a created card (EFX-065) vanishes instead: no discard, no Xuống mộ
	}
	g.discard[owner] = append(g.discard[owner], c)
	g.raiseGraveyard(owner, c)
}

// raiseGraveyard raises c's Xuống mộ when it has one; it resolves unless the game is over.
func (g *Game) raiseGraveyard(owner PlayerID, c Card) {
	if g.effects == nil || g.over || c.Token || !c.HasTrigger("graveyard") || !g.effects.Handles(c.ID) {
		return
	}
	g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: "graveyard", slot: -1, zone: -1, resolve: func(g *Game) {
		if g.over {
			return
		}
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: "graveyard"})
		g.effects.OnGraveyard(effectAPI{g: g, hook: hookGraveyard, owner: owner, card: c, trigger: "graveyard"}, owner, c)
	}})
}

// damage is battle damage: every caller is a battle or a direct attack. While a Royal Edict covers
// the victim's side (EFX-080) a positive amount is prevented: no HP change, a ward event with detail
// "battle", Amount the prevented damage and the spell as Card.
func (g *Game) damage(victim PlayerID, amt int) {
	if amt > 0 && g.noBattleDamage(victim) {
		c := g.edict[victim].card
		g.emit(Event{Player: victim, Type: EvWard, Amount: amt, Detail: wardDetailBattle, Card: &c})
		return
	}
	g.damageFrom(victim, amt, nil)
}

// damageFrom is damage with the card whose effect caused it; battle damage has none. Battle and
// effect damage both come here, HP costs never do. While the victim has a turn-wide damage ward
// (EFX-055) a positive amount is prevented: no HP change, no damage event, no hp_zero; `ward` with
// detail "damage" and Amount = the prevented damage is emitted instead. Effect damage that landed
// is followed by the opponent's effect-damage bonuses (EFX-089), unless it ended the game. It
// returns the HP the victim lost in total, the bonuses included (0 when the base was warded).
func (g *Game) damageFrom(victim PlayerID, amt int, source *Card) int {
	before := g.hp[victim]
	if g.takeDamage(victim, amt, source) > 0 && source != nil && !g.over {
		g.effectDamageBonus(victim)
	}
	return before - g.hp[victim]
}

// takeDamage applies one damage event: the ward check, the HP loss, the damage event and hp_zero.
// It returns the HP removed (0 when warded).
func (g *Game) takeDamage(victim PlayerID, amt int, source *Card) int {
	if amt > 0 && g.damageWarded(victim) {
		g.emit(Event{Player: victim, Type: EvWard, Amount: amt, Detail: wardDetailDamage})
		return 0
	}
	before := g.hp[victim]
	g.hp[victim] -= amt
	if g.hp[victim] < 0 {
		g.hp[victim] = 0
	}
	g.emit(Event{Player: victim, Type: EvDamage, Amount: amt, Card: source})
	if g.hp[victim] <= 0 {
		g.gameOver(other(victim), "hp_zero")
	}
	return before - g.hp[victim]
}
