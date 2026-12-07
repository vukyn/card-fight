package engine

import "slices"

// hasSD reports whether the unit is on p's field, carries the self-destruct condition and is not
// negated (EFX-080: a negated unit has no Tự huỷ).
func (g *Game) hasSD(p PlayerID, u *Unit, cond string) bool {
	return u != nil && slices.Contains(u.Card.SelfDestruct, cond) && !g.unitNegated(p, u)
}

// selfDestructAll fixes one snapshot of the owners' monsters that carry cond (owners in the
// given order, slot 0 first within a field), then destroys them in that order. Nothing is
// re-checked: an effect run by one of them neither saves nor adds another. Game over stops
// the rest. The destroys run as steps at the front of pending, each one's effects resolving at
// a checkpoint before the next.
func (g *Game) selfDestructAll(cond string, owners ...PlayerID) {
	if g.over {
		return
	}
	type hit struct {
		owner PlayerID
		slot  int
		unit  *Unit
	}
	var hits []hit
	for _, p := range owners {
		for s, u := range g.fields[p] {
			if g.hasSD(p, u, cond) {
				hits = append(hits, hit{p, s, u})
			}
		}
	}
	// Each destroy is a step followed by a checkpoint, so its effects resolve before the next
	// destroy, as they did inline.
	steps := make([]step, 0, 2*len(hits))
	for _, h := range hits {
		steps = append(steps, func(g *Game) {
			if g.over || g.fields[h.owner][h.slot] != h.unit { // already left the field
				return
			}
			g.selfDestruct(h.owner, h.slot, cond)
		}, stepCheckpoint)
	}
	g.then(steps...)
}

// selfDestruct emits the reason, then destroys the monster like any other destroy
// (Bị phá, then the graveyard and Xuống mộ). Its owner loses no HP.
func (g *Game) selfDestruct(owner PlayerID, slot int, cond string) {
	c := g.fields[owner][slot].Card
	g.emit(Event{Player: owner, Type: EvSelfDestruct, Card: &c, Detail: cond})
	g.destroy(owner, slot)
}

// afterAttack destroys an after_attack attacker once its attack has resolved, if that same
// unit is still in its slot and the game is not over.
func (g *Game) afterAttack(p PlayerID, ai int, atkUnit *Unit) {
	if g.over || g.fields[p][ai] != atkUnit || !g.hasSD(p, atkUnit, SDAfterAttack) {
		return
	}
	g.selfDestruct(p, ai, SDAfterAttack)
}

// checkHandEmpty runs the hand_empty check once: every monster with that condition whose
// owner's hand is empty right now, the current player's field first.
func (g *Game) checkHandEmpty() {
	g.handEmptyChecks++
	var owners []PlayerID
	for _, p := range []PlayerID{g.current, other(g.current)} {
		if len(g.hands[p]) == 0 {
			owners = append(owners, p)
		}
	}
	g.selfDestructAll(SDHandEmpty, owners...)
}
