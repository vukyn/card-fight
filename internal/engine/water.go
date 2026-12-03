package engine

import (
	"errors"
	"fmt"
)

// MaxWater is the top of the Mực nước scale (RUL-020): one integer 0..MaxWater shared by both
// players, public, 0 at the start.
const MaxWater = 5

// ErrBadWater is returned by RaiseWater and LowerWater for an amount the rules do not allow.
var ErrBadWater = errors.New("bad water level change")

// WaterLevel is the current Mực nước.
func (g *Game) WaterLevel() int { return g.water }

// raiseWater lifts the water by n (clamped to MaxWater) on behalf of source, owned by owner. A rise
// that changes nothing (already at the top) does nothing and emits nothing. After the rise one
// rule step recalls every monster whose effective DEF is below the new level.
func (g *Game) raiseWater(n int, source Card, owner PlayerID) {
	if g.over {
		return
	}
	// Any raise call counts for the recede rule, a clamped one at the top included.
	g.waterRaised = true
	level := min(g.water+n, MaxWater)
	if level == g.water {
		return
	}
	g.water = level
	g.emit(Event{Player: owner, Type: EvWater, Card: &source, Amount: level, Detail: "raise"})
	g.waterRecalls()
}

// lowerWater drops the water by n (clamped to 0). A drop that changes nothing emits nothing; lowering
// never moves a card.
func (g *Game) lowerWater(n int, source Card, owner PlayerID) {
	if g.over {
		return
	}
	level := max(g.water-n, 0)
	if level == g.water {
		return
	}
	g.water = level
	g.emit(Event{Player: owner, Type: EvWater, Card: &source, Amount: level, Detail: "lower"})
}

// waterRecede is the End-phase step that lowers the water by 1 when no effect raised it this turn
// (owner decision 2026-12-01: the water recedes on its own). It emits `water` with detail "recede"
// and no card; like any lowering it moves nothing. Game over stops it.
func (g *Game) waterRecede() {
	if g.over || g.waterRaised || g.water == 0 {
		return
	}
	g.water--
	g.emit(Event{Player: g.current, Type: EvWater, Amount: g.water, Detail: "recede"})
}

// waterRecalls is the rule that follows a rise: every unit on both fields whose effective DEF is
// lower than the level goes back to its owner's hand (Thu hồi), except a card with WaterImmune.
// The units are picked once, at the final level: the current player's side first, then the
// opponent's, each in slot order. A unit that left meanwhile is skipped, and the rule stops at game over.
func (g *Game) waterRecalls() {
	type target struct {
		player PlayerID
		slot   int
		unit   *Unit
	}
	var targets []target
	for _, p := range []PlayerID{g.current, other(g.current)} {
		for slot, u := range g.fields[p] {
			if u == nil || g.effectiveWaterImmune(p, slot) || g.effectiveDEF(p, slot) >= g.water {
				continue
			}
			targets = append(targets, target{p, slot, u})
		}
	}
	for _, t := range targets {
		if g.over {
			return
		}
		if g.fields[t.player][t.slot] != t.unit {
			continue
		}
		g.recall(t.player, t.slot, RecallHand)
	}
}

func (a effectAPI) waterReadOnly() bool {
	switch a.hook {
	case hookOptions, hookField, hookGate, hookAttack, hookCastGate, hookTrap, hookTrapGate, hookHeal, hookCost:
		return true
	}
	return false
}

// Water is ctx.water_level: public, read-only, every hook.
func (a effectAPI) Water() int { return a.g.water }

// RaiseWater is ctx.raise_water: n in 1..MaxWater; returns the new level. In a read-only hook it
// changes nothing (the Lua layer raises there); after game over it changes nothing.
func (a effectAPI) RaiseWater(n int) (int, error) {
	if n < 1 || n > MaxWater {
		return a.g.water, fmt.Errorf("%w: n must be 1..%d", ErrBadWater, MaxWater)
	}
	if !a.waterReadOnly() {
		a.g.raiseWater(n, a.card, a.owner)
	}
	return a.g.water, nil
}

// LowerWater is ctx.lower_water: the mirror of RaiseWater; lowering recalls nothing.
func (a effectAPI) LowerWater(n int) (int, error) {
	if n < 1 || n > MaxWater {
		return a.g.water, fmt.Errorf("%w: n must be 1..%d", ErrBadWater, MaxWater)
	}
	if !a.waterReadOnly() {
		a.g.lowerWater(n, a.card, a.owner)
	}
	return a.g.water, nil
}
