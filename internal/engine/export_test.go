package engine

import "testing"

// setup returns a default game forced to turn 3, player 0 to act, empty hands and fields.
func setup(t *testing.T) *Game {
	t.Helper()
	g := newDefault(t, 1)
	g.forceState(0, 3)
	return g
}

// forceState resets table state: current player, turn, empty hands/discard, every field slot empty, full HP, no flags, main1.
func (g *Game) forceState(cur PlayerID, turn int) {
	g.current = cur
	g.turn = turn
	g.phase = PhaseMain1
	g.summoned = false
	g.graveUsed = [2]map[int]bool{}
	g.over = false
	g.offers = nil
	g.decision = nil
	g.pendingAttack = nil
	g.wardDestroy, g.wardDamage = [2]int{}, [2]int{}
	g.edict = [2]edictFlag{}
	g.handTrapUsed = [2]bool{}
	g.specialSummons, g.deckLock, g.summonDraw = [2]int{}, [2]int{}, [2]summonDraw{}
	g.summons, g.thirdSummonDue, g.thirdSummonDone = [2]int{}, false, false
	g.follows = nil
	for p := 0; p < 2; p++ {
		g.hands[p] = nil
		g.fields[p] = make([]*Unit, g.rules.MaxField)
		g.spells[p] = make([]*SpellSlot, g.rules.SpellSlots)
		g.envs[p] = nil
		g.discard[p] = nil
		g.hp[p] = g.rules.StartHP
	}
}

// forcePhase sets the current phase without emitting events or running automatic steps.
func (g *Game) forcePhase(ph Phase) { g.phase = ph }

func hasPrefixID(g *Game, p PlayerID, prefix string) bool {
	for _, a := range g.LegalActions(p) {
		if len(a.ID) >= len(prefix) && a.ID[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

func unit(atk, def int, st Stance, summonedTurn int) *Unit {
	return &Unit{Card: Card{ID: "u", Name: "U", ATK: atk, DEF: def}, Stance: st, SummonedTurn: summonedTurn}
}

// setField empties every slot of p's field, then places units in slots 0, 1, ... in order.
func (g *Game) setField(p PlayerID, units ...*Unit) {
	g.fields[p] = make([]*Unit, g.rules.MaxField)
	copy(g.fields[p], units)
}

// occupied counts the non-empty slots of p's field.
func occupied(g *Game, p PlayerID) int {
	n := 0
	for _, u := range g.fields[p] {
		if u != nil {
			n++
		}
	}
	return n
}

// resolveQueued resolves what an engine call made outside Apply raised, as the checkpoint at the
// end of an action would (RUL-018: triggered effects are queued, never run inline).
func (g *Game) resolveQueued() {
	g.then(stepCheckpoint)
	g.advance()
}

// ForceGameOverForTest ends the game with winner, as a real game over would.
func (g *Game) ForceGameOverForTest(winner PlayerID) { g.gameOver(winner, "test") }

// QueueOfferForTest queues a decision for owner about c, as an effect's Offer would.
func (g *Game) QueueOfferForTest(owner PlayerID, c Card) {
	g.offers = append(g.offers, offer{owner: owner, card: c})
}

// QueueStepOfferForTest queues a decision at a given step and trigger, as an effect's Offer
// would, then opens the next one if none is open.
func (g *Game) QueueStepOfferForTest(owner PlayerID, c Card, trigger, step string, private bool) {
	g.offers = append(g.offers, offer{owner: owner, card: c, trigger: trigger, step: step, private: private})
	g.openNextDecision()
}
