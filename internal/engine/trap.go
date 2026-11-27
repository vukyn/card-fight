package engine

import (
	"fmt"
	"strconv"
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
