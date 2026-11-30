package engine

import "fmt"

// CastGate is implemented by an Effects that can keep an instant spell's cast off the legal
// actions. The engine type-asserts it; without it every castable spell may be cast.
type CastGate interface {
	// CanCast reports whether the owner may cast the spell now; the spell is still in the hand.
	// It must not change the game.
	CanCast(api EffectAPI, owner PlayerID, card Card) bool
}

// castActions lists the spells p may cast, in hand order, while no decision is open or queued.
// An instant spell needs effects on, a loaded effect and an open CastGate (if any); an equip or
// environment spell runs no script (see fieldCastActions). A cast does not use the turn's summon.
func (g *Game) castActions(p PlayerID) []Action {
	if len(g.offers) > 0 || g.decision != nil {
		return nil
	}
	var acts []Action
	for h, c := range g.hands[p] {
		if !c.IsSpell() {
			continue
		}
		if c.Spell != SpellInstant {
			acts = append(acts, g.fieldCastActions(p, h, c)...)
			continue
		}
		if g.effects == nil || !g.effects.Handles(c.ID) || !g.castGateOpen(p, c) {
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

// cast starts a spell's cast (RUL-018): it leaves the hand; an equip, continuous or environment
// spell is cast through castField. An instant emits cast and enters a chain as link 1; when the
// link resolves it emits effect, runs OnCast and then reaches the graveyard (no destroy, no
// discard event). A negated instant reaches the graveyard without running.
func (g *Game) cast(p PlayerID, act *Action) {
	c := g.hands[p][act.HandIdx]
	g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
	if c.Spell != SpellInstant {
		g.castField(p, act, c)
		return
	}
	g.emit(Event{Player: p, Type: EvCast, Card: &c, Detail: c.Spell})
	if !g.payCost(p, c, -1, nil, TriggerCast, nil, nil) {
		g.toGraveyard(p, c) // no link: the spell is spent and goes to the graveyard
		return
	}
	g.startChain(&link{kind: linkCast, controller: p, card: c, trigger: TriggerCast, slot: -1, zone: -1,
		resolve: func(g *Game) {
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerCast})
			g.effects.OnCast(effectAPI{g: g, hook: hookCast, owner: p, card: c, slot: -1, trigger: TriggerCast}, p, c)
			g.toGraveyard(p, c)
		},
		onNegate: func(g *Game) { g.toGraveyard(p, c) },
	})
}
