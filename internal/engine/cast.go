package engine

import "fmt"

// CastGate is implemented by an Effects that can keep an instant spell's cast off the legal
// actions. The engine type-asserts it; without it every castable spell may be cast.
type CastGate interface {
	// CanCast reports whether the owner may cast the spell now; the spell is still in the hand.
	// It must not change the game.
	CanCast(api EffectAPI, owner PlayerID, card Card) bool
}

// castActions lists the instant spells p may cast, in hand order: only with effects on and no
// decision open or queued, for a spell with a loaded effect whose CastGate (if any) is open.
// A cast does not use the turn's summon.
func (g *Game) castActions(p PlayerID) []Action {
	if g.effects == nil || len(g.offers) > 0 || g.decision != nil {
		return nil
	}
	var acts []Action
	for h, c := range g.hands[p] {
		if !c.IsSpell() || c.Spell != SpellInstant || !g.effects.Handles(c.ID) || !g.castGateOpen(p, c) {
			continue
		}
		a := newAction(fmt.Sprintf("cast:%d", h), ActCast)
		a.HandIdx = h
		acts = append(acts, a)
	}
	return acts
}

// castGateOpen asks the Effects' CastGate, if any, whether p may cast c now.
func (g *Game) castGateOpen(p PlayerID, c Card) bool {
	gate, ok := g.effects.(CastGate)
	if !ok {
		return true
	}
	return gate.CanCast(effectAPI{g: g, hook: hookCastGate, owner: p, card: c, slot: -1, trigger: TriggerCast}, p, c)
}

// cast resolves an instant spell: it leaves the hand, emits cast then effect, runs OnCast and
// then reaches the graveyard (no destroy, no discard event).
func (g *Game) cast(p PlayerID, act *Action) {
	c := g.hands[p][act.HandIdx]
	g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
	g.emit(Event{Player: p, Type: EvCast, Card: &c, Detail: c.Spell})
	g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerCast})
	g.effects.OnCast(effectAPI{g: g, hook: hookCast, owner: p, card: c, slot: -1, trigger: TriggerCast}, p, c)
	g.toGraveyard(p, c)
}
