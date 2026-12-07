package engine

import (
	"fmt"
	"strconv"
	"strings"
)

// pendingBattleDestroy is a battle paused while the destroyed monster's owner answers an
// ally_battle_destroyed trap window (EFX-064): the owner, the monster that destroyed it (slot and
// unit) and what the traps were shown. The battle itself is done (damage dealt, the destroyed card
// in the graveyard); its queued triggers (Bị phá, Xuống mộ, Tiêu diệt) and the rest of the attack
// wait in g.triggers / g.pending until the answer and the trap's chain are done.
type pendingBattleDestroy struct {
	owner      PlayerID
	killerSlot int
	killer     *Unit
	info       BattleDestroyInfo
}

// sideOf describes card c, last seen in slot, as a trap reads it; a token never has a faction.
// Flying is the printed value on purpose: the unit has already left, so its equips are gone.
func sideOf(c Card, slot int) AttackSide {
	s := AttackSide{Slot: slot, ID: c.ID, Name: c.Name, Faction: c.Faction, Flying: c.Flying}
	if c.Token {
		s.Faction = ""
	}
	return s
}

// firableBattleDestroyTraps lists, in ascending zone order, the owner's set traps that may answer
// the battle destroy of one of its monsters: face down, set in an earlier turn, with a loaded
// ally_battle_destroyed effect whose gate is open. Nothing fires after game over or without
// BattleDestroyTrapEffects.
func (g *Game) firableBattleDestroyTraps(owner PlayerID, info BattleDestroyInfo) []int {
	te, ok := g.effects.(BattleDestroyTrapEffects)
	if !ok || g.over {
		return nil
	}
	var zones []int
	for z, s := range g.spells[owner] {
		if s == nil || !s.FaceDown || s.SetTurn == g.turn || !s.Card.HasTrigger(TriggerAllyBattleDestroyed) || !g.effects.Handles(s.Card.ID) {
			continue
		}
		api := effectAPI{g: g, hook: hookTrapGate, owner: owner, card: s.Card, slot: -1, trigger: TriggerAllyBattleDestroyed}
		if te.CanTriggerBattleDestroyed(api, owner, s.Card, info) {
			zones = append(zones, z)
		}
	}
	return zones
}

// openBattleDestroyWindow runs at the end of a battle's values step for the side whose monster the
// battle really destroyed (victim, last in slot, card c): when the monster that destroyed it (the
// killer, killerSlot) is still that unit in its slot, the game is not over and the victim's owner
// holds a firable trap, it opens a private decision for that owner (window "trap", as an attack's;
// no declare event). The battle's queued triggers then wait for the answer (answerBattleDestroyTrap).
// Either seat may get it, the attacker's own owner included in its own turn.
func (g *Game) openBattleDestroyWindow(victim PlayerID, slot int, c Card, killerSlot int, killer *Unit) {
	kp := other(victim)
	if g.over || g.decision != nil || g.fields[kp][killerSlot] != killer {
		return
	}
	info := BattleDestroyInfo{Destroyed: sideOf(c, slot), Killer: sideOf(killer.Card, killerSlot)}
	info.Killer.ATK = g.effectiveATK(kp, killerSlot)
	info.Killer.Flying = g.effectiveFlying(kp, killerSlot)
	zones := g.firableBattleDestroyTraps(victim, info)
	if len(zones) == 0 {
		return
	}
	opts := make([]ChoiceOption, 0, len(zones)+1)
	for _, z := range zones {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: g.spells[victim][z].Card.Name, LabelEN: g.spells[victim][z].Card.Name})
	}
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel, LabelEN: skipLabelEN})
	g.pendingBattleDestroy = &pendingBattleDestroy{owner: victim, killerSlot: killerSlot, killer: killer, info: info}
	g.decision = &Decision{Decider: victim, Card: blankTrap(), Trigger: TriggerAllyBattleDestroyed, Options: opts, Private: true, Window: trapWindow}
	blank := blankTrap()
	g.emit(Event{Player: victim, Type: EvDecision, Card: &blank, Detail: "open", Trigger: TriggerAllyBattleDestroyed})
}

// answerBattleDestroyTrap closes the open battle-destroy window with the owner's answer id
// ("trap:<zone>" or "skip"). A fired trap is revealed (it stays in its zone face up) and enters a
// chain as link 1 (RUL-018), which the other side may answer. When its link resolves it runs its
// hook, goes to the graveyard, then applies its result: with DestroyKiller, the killer, if it is
// still the same unit in its slot and the game is not over, is destroyed by effect. That happens
// while the chain resolves, so the killer's own triggers go ahead of the battle's queued ones
// (depth first). A negated trap only goes to the graveyard. Skip or not, the rest of the battle
// (its checkpoint, after_attack, Thu hồi) is still pending and goes on as before.
func (g *Game) answerBattleDestroyTrap(id string) {
	pb := g.pendingBattleDestroy
	g.pendingBattleDestroy = nil
	g.decision = nil
	zs, ok := strings.CutPrefix(id, "trap:")
	if !ok {
		return
	}
	owner := pb.owner
	z, _ := strconv.Atoi(zs)
	s := g.spells[owner][z]
	s.FaceDown = false
	c := s.Card
	g.emit(Event{Player: owner, Type: EvTrap, Card: &c, Zone: zs})
	g.startChain(&link{kind: linkTrap, controller: owner, card: c, trigger: TriggerAllyBattleDestroyed, slot: -1, zone: z,
		resolve: func(g *Game) {
			g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: TriggerAllyBattleDestroyed})
			var res BattleDestroyResult
			if te, ok := g.effects.(BattleDestroyTrapEffects); ok {
				res = te.OnTriggerBattleDestroyed(effectAPI{g: g, hook: hookTrap, owner: owner, card: c, slot: -1, trigger: TriggerAllyBattleDestroyed}, owner, c, pb.info)
			}
			g.spendFiredTrap(owner, z, s)
			kp := other(owner)
			if res.DestroyKiller && !g.over && g.fields[kp][pb.killerSlot] == pb.killer {
				g.destroyByEffect(kp, pb.killerSlot)
			}
			if res.Damage > 0 && res.Damage <= MaxEffectDamage && !g.over {
				g.damageFrom(kp, res.Damage, &c)
			}
		},
		onNegate: func(g *Game) { g.spendFiredTrap(owner, z, s) },
	})
}
