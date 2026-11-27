package engine

import (
	"fmt"
	"strconv"
	"strings"
)

// blankTrap is what the other seat sees in place of a face-down card: a trap with nothing else.
func blankTrap() Card { return Card{Type: CardTypeTrap} }

// setActions lists the traps p may set face down, in hand order: only while no decision is open
// or queued and a Phép/Bẫy zone is free. The caller restricts it to the owner's Main phases.
func (g *Game) setActions(p PlayerID) []Action {
	if len(g.offers) > 0 || g.decision != nil || g.freeSpellSlot(p) < 0 {
		return nil
	}
	var acts []Action
	for h, c := range g.hands[p] {
		if !c.IsTrap() {
			continue
		}
		a := newAction(fmt.Sprintf("set:%d", h), ActSet)
		a.HandIdx = h
		acts = append(acts, a)
	}
	return acts
}

// setTrap moves a hand trap face down into p's lowest free Phép/Bẫy zone and emits set.
func (g *Game) setTrap(p PlayerID, handIdx int) {
	c := g.hands[p][handIdx]
	g.hands[p] = append(g.hands[p][:handIdx:handIdx], g.hands[p][handIdx+1:]...)
	z := g.freeSpellSlot(p)
	g.spells[p][z] = &SpellSlot{Card: c, EquipTo: -1, FaceDown: true, SetTurn: g.turn}
	g.emit(Event{Player: p, Type: EvSet, Card: &c, Zone: strconv.Itoa(z)})
}

// pendingAttack is a declared attack paused while the defender answers a trap window: the
// attack action's arguments, the units it named and what the traps were shown.
type pendingAttack struct {
	player   PlayerID
	ai, ti   int
	direct   bool
	atk, def *Unit
	info     AttackInfo
}

// trapWindow is the Window of a decision that answers a declared attack.
const trapWindow = "trap"

// skipLabel is the label of the option that declines a response window.
const skipLabel = "Bỏ qua"

// attackSide describes p's unit in slot for a trap; a token never has a faction.
func (g *Game) attackSide(p PlayerID, slot int) AttackSide {
	c := g.fields[p][slot].Card
	s := AttackSide{Slot: slot, ID: c.ID, Name: c.Name, Faction: c.Faction}
	if c.Token {
		s.Faction = ""
	}
	return s
}

// firableTraps lists, in ascending zone order, the defender's set traps that may answer this
// attack: face down, set in an earlier turn, with a loaded attacked effect whose gate is open.
// Nothing fires after game over or without TrapEffects.
func (g *Game) firableTraps(defender PlayerID, info AttackInfo) []int {
	te, ok := g.effects.(TrapEffects)
	if !ok || g.over {
		return nil
	}
	var zones []int
	for z, s := range g.spells[defender] {
		if s == nil || !s.FaceDown || s.SetTurn == g.turn || !s.Card.HasTrigger(TriggerAttacked) || !g.effects.Handles(s.Card.ID) {
			continue
		}
		api := effectAPI{g: g, hook: hookTrapGate, owner: defender, card: s.Card, slot: -1, trigger: TriggerAttacked}
		if te.CanTrigger(api, defender, s.Card, info) {
			zones = append(zones, z)
		}
	}
	return zones
}

// openTrapWindow pauses p's attack when the defender has a firable trap: it emits declare and
// opens a private decision for the defender, and reports whether it did. Nothing of the attack
// has happened yet; the answer resumes it (answerTrap).
func (g *Game) openTrapWindow(p PlayerID, ai, ti int, direct bool) bool {
	opp := other(p)
	info := AttackInfo{Attacker: g.attackSide(p, ai)}
	info.Attacker.ATK = g.effectiveATK(p, ai)
	pa := &pendingAttack{player: p, ai: ai, ti: ti, direct: direct, atk: g.fields[p][ai]}
	if !direct {
		t := g.attackSide(opp, ti)
		info.Target = &t
		pa.def = g.fields[opp][ti]
	}
	zones := g.firableTraps(opp, info)
	if len(zones) == 0 {
		return false
	}
	pa.info = info
	opts := make([]ChoiceOption, 0, len(zones)+1)
	for _, z := range zones {
		opts = append(opts, ChoiceOption{ID: fmt.Sprintf("trap:%d", z), Label: g.spells[opp][z].Card.Name})
	}
	opts = append(opts, ChoiceOption{ID: "skip", Label: skipLabel})

	atk, slot := pa.atk.Card, ai
	e := Event{Player: p, Type: EvDeclare, Card: &atk, Slot: &slot}
	if direct {
		e.Detail = "direct"
	} else {
		def, tslot := pa.def.Card, ti
		e.Target, e.TargetSlot = &def, &tslot
	}
	g.emit(e)
	g.pendingAttack = pa
	g.decision = &Decision{Decider: opp, Card: blankTrap(), Trigger: TriggerAttacked, Options: opts, Private: true, Window: trapWindow}
	blank := blankTrap()
	g.emit(Event{Player: opp, Type: EvDecision, Card: &blank, Detail: "open", Trigger: TriggerAttacked})
	return true
}

// answerTrap closes the open trap window with the defender's answer id ("trap:<zone>" or
// "skip") and resumes the paused attack. A fired trap is revealed, runs its hook and goes to
// the graveyard as an instant spell does (no destroy, no discard event). The attack then
// resolves with the trap's modifier only if the units it named are still in their slots and
// the game is not over; otherwise it is dropped and the attacker keeps its attack.
func (g *Game) answerTrap(id string) {
	pa := g.pendingAttack
	g.pendingAttack = nil
	g.decision = nil
	owner := other(pa.player)
	mod := 0
	if zs, ok := strings.CutPrefix(id, "trap:"); ok {
		z, _ := strconv.Atoi(zs)
		s := g.spells[owner][z]
		c := s.Card
		g.emit(Event{Player: owner, Type: EvTrap, Card: &c, Zone: zs})
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: TriggerAttacked})
		if te, ok := g.effects.(TrapEffects); ok {
			m := te.OnTrigger(effectAPI{g: g, hook: hookTrap, owner: owner, card: c, slot: -1, trigger: TriggerAttacked}, owner, c, pa.info)
			// A second guard behind the Lua side: below the floor clamps, above 0 counts as 0.
			mod = min(max(m.AttackerATK, MinAttackMod), 0)
		}
		g.spells[owner][z] = nil
		g.toGraveyard(owner, c)
	}
	opp := other(pa.player)
	if g.over || g.fields[pa.player][pa.ai] != pa.atk || (!pa.direct && g.fields[opp][pa.ti] != pa.def) {
		return
	}
	g.resolveAttack(pa.player, pa.ai, pa.ti, pa.direct, mod)
}
