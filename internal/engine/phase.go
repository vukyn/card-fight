package engine

import "slices"

type Phase string

const (
	// PhaseSetup is the pre-game phase (turn 0): only the coin-toss winner acts, choosing
	// order:first or order:second; no hand is dealt yet.
	PhaseSetup  Phase = "setup"
	PhaseDraw   Phase = "draw"
	PhaseMain1  Phase = "main1"
	PhaseBattle Phase = "battle"
	PhaseMain2  Phase = "main2"
	PhaseEnd    Phase = "end"
)

func (g *Game) Phase() Phase { return g.phase }

// enterPhase is the single phase-transition point: it closes the current phase, passes the
// turn when moving from End to Draw, opens next and runs its automatic part.
func (g *Game) enterPhase(next Phase) {
	if g.phase != "" {
		g.emit(Event{Player: g.current, Type: EvPhaseEnd, Detail: string(g.phase)})
	}
	if g.phase == PhaseEnd && next == PhaseDraw {
		g.current = other(g.current)
		g.turn++
		g.emit(Event{Player: g.current, Type: EvTurnStart})
	}
	g.phase = next
	g.emit(Event{Player: g.current, Type: EvPhaseStart, Detail: string(next)})
	switch next {
	case PhaseDraw:
		g.drawPhase()
	case PhaseEnd:
		// End-of-turn self-destructs come first: the turn player's own_turn_end monsters,
		// then the opponent's opponent_turn_end ones. endPhase then waits for any decision
		// their effects offered before the discard and the turn pass. Two snapshots are equivalent
		// only while no effect can add a self-destructing monster between them: tokens carry no
		// conditions, and summon_card (EFX-006) runs only in on_choice, which cannot run between
		// the two calls. A card summon_card places while the End phase waits for a decision
		// (resumeEnd) skips this End's checks; no shipped summon target has a self_destruct
		// condition. A Lua destroy, or a summon target with own_turn_end / opponent_turn_end,
		// must revisit this.
		g.selfDestructAll(SDOwnTurnEnd, g.current)
		g.selfDestructAll(SDOpponentTurnEnd, other(g.current))
		g.turnEnd()
		// Continuous spells pay their upkeep and tick after the Cuối lượt effects, before the
		// discard (RUL-015); this runs once, on entering End, not on resumeEnd.
		g.continuousUpkeep(g.current)
		g.endPhase()
	}
}

// turnEnd fires the Cuối lượt effect of each of the current player's field monsters with
// trigger turn_end, in slot order, after the End-phase self-destructs. A unit an earlier hook
// removed is skipped. Game over stops it.
func (g *Game) turnEnd() {
	if g.effects == nil {
		return
	}
	p := g.current
	units := slices.Clone(g.fields[p])
	for slot, u := range units {
		if g.over {
			return
		}
		if u == nil || g.fields[p][slot] != u || u.Card.Token || !u.Card.HasTrigger(TriggerTurnEnd) || !g.effects.Handles(u.Card.ID) {
			continue
		}
		c := u.Card
		g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerTurnEnd})
		g.effects.OnTurnEnd(effectAPI{g: g, hook: hookTurnEnd, owner: p, card: c, slot: slot, unit: u, trigger: TriggerTurnEnd}, p, c)
	}
}

// turnStart fires the Đầu lượt effect (EFX-050) of each of the current player's field monsters
// with trigger turn_start, in slot order, after the draw and before Main 1. Tokens never fire, a
// unit an earlier hook removed is skipped, and game over stops it. Nothing runs, and no effect
// event is logged, unless Effects implements TurnStartEffects.
func (g *Game) turnStart() {
	ts, ok := g.effects.(TurnStartEffects)
	if !ok {
		return
	}
	p := g.current
	units := slices.Clone(g.fields[p])
	for slot, u := range units {
		if g.over {
			return
		}
		if u == nil || g.fields[p][slot] != u || u.Card.Token || !u.Card.HasTrigger(TriggerTurnStart) || !g.effects.Handles(u.Card.ID) {
			continue
		}
		c := u.Card
		g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerTurnStart})
		ts.OnTurnStart(effectAPI{g: g, hook: hookTurnStart, owner: p, card: c, slot: slot, unit: u, trigger: TriggerTurnStart}, p, c)
	}
}

// drawPhase resets per-turn flags, draws one card and moves to main1; an empty deck loses.
func (g *Game) drawPhase() {
	g.summoned = false
	g.noBattle = false
	g.graveUsed[g.current] = nil
	g.envUsed[g.current] = false
	for _, u := range g.fields[g.current] {
		if u != nil {
			u.Attacked = false
			u.StanceChanged = false
			u.Activated = false
			u.ExtraAttacks = 0
		}
	}
	// Bất tử saves reset at every turn start for both seats: a unit gets its saves back in each
	// player's turn.
	for _, f := range g.fields {
		for _, u := range f {
			if u != nil {
				u.UndyingUsed = 0
			}
		}
	}
	if g.turn != 1 || g.rules.FirstPlayerDrawsTurn1 {
		if !g.draw(g.current) {
			g.gameOver(other(g.current), "deck_out")
			return
		}
	}
	g.turnStart()
	if g.over {
		return
	}
	g.enterPhase(PhaseMain1)
}

// endPhase pauses while a decision is open or queued, then waits for discards while the
// hand is over the limit, then finishes the turn. Game over stops it.
func (g *Game) endPhase() {
	if g.over || g.decision != nil || len(g.offers) > 0 || g.mustDiscard() {
		return
	}
	g.enterPhase(PhaseDraw)
}

// resumeEnd continues a paused End phase once no decision is open or queued: it reruns
// endPhase and opens whatever that offered, until the phase moves on or waits again.
// Game over stops it.
func (g *Game) resumeEnd() {
	for g.phase == PhaseEnd && g.decision == nil && len(g.offers) == 0 && !g.over {
		turn := g.turn
		g.endPhase()
		g.openNextDecision()
		if g.turn == turn && g.decision == nil && len(g.offers) == 0 {
			return // still in End, waiting for a discard
		}
	}
}

// mustDiscard reports whether the current player holds more cards than the hand limit; 0 means no limit.
func (g *Game) mustDiscard() bool {
	return g.rules.MaxHand > 0 && len(g.hands[g.current]) > g.rules.MaxHand
}
