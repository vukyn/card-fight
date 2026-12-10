package engine

type Phase string

const (
	// PhaseSetup is the pre-game phase: first only the coin-toss winner acts, choosing
	// order:first or order:second (turn 0, no hand dealt); then the hands are dealt at turn 1 and
	// both players decide redraw or keep (the opening, RUL-027) before the first draw phase.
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
		g.waterRaised = false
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
		cur := g.current
		g.then(
			func(g *Game) { g.selfDestructAll(SDOwnTurnEnd, cur) },
			func(g *Game) { g.selfDestructAll(SDOpponentTurnEnd, other(cur)) },
			(*Game).turnEnd,
			stepCheckpoint,
			// Continuous spells pay their upkeep and tick after the Cuối lượt effects, before the
			// discard (RUL-015); this runs once, on entering End, not on resumeEnd.
			func(g *Game) { g.continuousUpkeep(cur) },
			stepCheckpoint,
			// A larger_side lock environment dies when both sides hold the same number of
			// monsters, counted after every Cuối lượt link resolved (EFX-083). Queued offers/placements
			// and the third-summon window open in settle after this check, and a unit placed then does
			// not re-trigger it (resumeEnd re-runs only endPhase); no shipped card reaches this.
			(*Game).envLockCheck,
			// The water recedes after the upkeep when nothing raised it this turn (RUL-020).
			(*Game).waterRecede,
			(*Game).endPhase,
		)
	}
}

// turnEnd raises the Cuối lượt effect of each of the current player's field monsters with
// trigger turn_end, in slot order, after the End-phase self-destructs; they resolve at the next
// checkpoint. A unit an earlier hook removed is skipped. Game over stops it.
func (g *Game) turnEnd() {
	if g.effects == nil || g.over {
		return
	}
	p := g.current
	// The continuous spells' Cuối lượt run after the monsters' (EFX-062).
	defer g.raiseZoneHooks(p, TriggerTurnEnd)
	for slot, u := range g.fields[p] {
		if u == nil || u.Card.Token || !u.Card.HasTrigger(TriggerTurnEnd) || !g.effects.Handles(u.Card.ID) || g.negated(p, slot) {
			continue
		}
		c, s, u := u.Card, slot, u
		g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerTurnEnd, slot: s, unit: u, zone: -1, resolve: func(g *Game) {
			if g.over || g.fields[p][s] != u {
				return
			}
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerTurnEnd})
			g.effects.OnTurnEnd(effectAPI{g: g, hook: hookTurnEnd, owner: p, card: c, slot: s, unit: u, trigger: TriggerTurnEnd}, p, c)
		}})
	}
}

// turnStart raises the Đầu lượt effect (EFX-050) of each of the current player's field monsters
// with trigger turn_start, in slot order, after the draw and before Main 1; they resolve at the
// checkpoint before Main 1. Tokens never fire, a unit an earlier hook removed is skipped, and
// game over stops it. Then (EFX-071) the current player's environment with turn_start and the
// opponent's with opp_turn_start, in that order. Nothing runs, and no effect event is logged,
// unless Effects implements TurnStartEffects (OppTurnStartEffects for the last). Last (EFX-062),
// the current player's continuous spells with turn_start, in zone order (ZoneEffects).
func (g *Game) turnStart() {
	// The continuous spells' Đầu lượt run after the monsters' and the environments' (EFX-062); then the
	// opponent's continuous spells' Đầu lượt của đối thủ (EFX-084). Deferred calls run last-in first-out.
	defer g.raiseZoneHooks(other(g.current), TriggerOppTurnStart)
	defer g.raiseZoneHooks(g.current, TriggerTurnStart)
	if g.over || g.effects == nil {
		return
	}
	p := g.current
	g.hatchUnits(p)
	if g.over {
		return
	}
	ts, ok := g.effects.(TurnStartEffects)
	if ok {
		g.raiseTurnStartUnits(ts, p)
	}
	if cts, ok := g.effects.(ControllerTurnStartEffects); ok {
		g.raiseControllerTurnStart(cts, p)
	}
	if ok {
		g.raiseEnvTurnStart(p, TriggerTurnStart, ts.OnTurnStart)
	}
	if ots, ok := g.effects.(OppTurnStartEffects); ok {
		g.raiseEnvTurnStart(other(p), TriggerOppTurnStart, ots.OnOppTurnStart)
	}
}

// raiseEnvTurnStart raises owner's environment's trigger (turn_start or opp_turn_start, EFX-071)
// when it lists it. On resolve it is skipped once that zone no longer holds the same card or the
// game is over; else it emits effect (Zone env) and runs hook with no unit (slot -1).
func (g *Game) raiseEnvTurnStart(owner PlayerID, trigger string, hook func(EffectAPI, PlayerID, Card)) {
	env := g.envs[owner]
	if env == nil || !g.activatable(*env, trigger) {
		return
	}
	c := *env
	g.raise(&link{kind: linkTrigger, controller: owner, card: c, trigger: trigger, slot: -1, zone: -1, resolve: func(g *Game) {
		if g.over || g.envs[owner] != env {
			return
		}
		g.emit(Event{Player: owner, Type: EvEffect, Card: &c, Detail: trigger, Zone: ZoneEnv})
		hook(effectAPI{g: g, hook: hookTurnStart, owner: owner, card: c, slot: -1, trigger: trigger}, owner, c)
	}})
}

// raiseTurnStartUnits raises the Đầu lượt links of p's monsters, in slot order: first the ones on
// p's own field, then (RUL-021) the foreign ones p owns on the opponent's field. A foreign unit's
// link has no slot or unit of the owner's field (it is not there).
func (g *Game) raiseTurnStartUnits(ts TurnStartEffects, p PlayerID) {
	for _, fp := range []PlayerID{p, other(p)} {
		for slot, u := range g.fields[fp] {
			if u == nil || u.Card.Token || g.homeOf(fp, u) != p || !u.Card.HasTrigger(TriggerTurnStart) || !g.effects.Handles(u.Card.ID) || g.negated(fp, slot) {
				continue
			}
			c, s, u, fp := u.Card, slot, u, fp
			g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerTurnStart, slot: s, unit: u, zone: -1, resolve: func(g *Game) {
				if g.over || g.fields[fp][s] != u {
					return
				}
				g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerTurnStart})
				api := effectAPI{g: g, hook: hookTurnStart, owner: p, card: c, slot: s, unit: u, trigger: TriggerTurnStart}
				if fp != p {
					api.slot, api.unit = -1, nil
				}
				ts.OnTurnStart(api, p, c)
			}})
		}
	}
}

// raiseControllerTurnStart raises the Đầu lượt của người điều khiển links (EFX-077) of the units on
// p's field, in slot order, whoever owns them: the link's controller is p, the hook's owner the
// card's owner. A foreign unit's call has no slot or unit of its owner's field (it is not there).
func (g *Game) raiseControllerTurnStart(cts ControllerTurnStartEffects, p PlayerID) {
	for slot, u := range g.fields[p] {
		if u == nil || u.Card.Token || !u.Card.HasTrigger(TriggerControllerTurnStart) || !g.effects.Handles(u.Card.ID) || g.negated(p, slot) {
			continue
		}
		c, s, u := u.Card, slot, u
		owner := g.homeOf(p, u)
		g.raise(&link{kind: linkTrigger, controller: p, card: c, trigger: TriggerControllerTurnStart, slot: s, unit: u, zone: -1, resolve: func(g *Game) {
			if g.over || g.fields[p][s] != u {
				return
			}
			g.emit(Event{Player: p, Type: EvEffect, Card: &c, Detail: TriggerControllerTurnStart})
			ctrl := p
			api := effectAPI{g: g, hook: hookTurnStart, owner: owner, card: c, slot: s, unit: u, trigger: TriggerControllerTurnStart, controller: &ctrl}
			if owner != p {
				api.slot, api.unit = -1, nil
			}
			cts.OnControllerTurnStart(api, owner, c)
		}})
	}
}

// drawPhase resets per-turn flags, draws one card and moves to main1; an empty deck loses.
func (g *Game) drawPhase() {
	g.summoned = false
	g.noBattle = false
	g.handTrapUsed = [2]bool{}
	g.specialSummons = [2]int{}
	g.summons = [2]int{}
	g.thirdSummonDue, g.thirdSummonDone = false, false
	g.graveUsed[g.current] = nil
	g.envUsed[g.current] = false
	for _, s := range g.spells[g.current] {
		if s != nil {
			s.Activated = false
		}
	}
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
		if !g.drawOrLose(g.current) {
			return
		}
	}
	g.turnStart()
	// The Đầu lượt effects resolve (checkpoint) before Main 1 opens.
	g.then(stepCheckpoint, (*Game).enterMain1)
}

// enterMain1 opens Main 1 after the Draw phase, unless the game is over.
func (g *Game) enterMain1() {
	if g.over {
		return
	}
	g.enterPhase(PhaseMain1)
}

// endPhase pauses while a decision is open or queued, a triggered effect waits or the third-summon
// window is due (settle opens or clears it, then resumeEnd goes on), then waits
// for discards while the hand is over the limit, then finishes the turn. Game over stops it. It
// runs as a step of the End phase, so what is still pending then is the rest of the action,
// which today runs after the turn pass; resumeEnd waits for pending steps too.
func (g *Game) endPhase() {
	if g.over || g.decision != nil || len(g.offers) > 0 || len(g.triggers) > 0 || len(g.chain) > 0 || g.thirdSummonDue || len(g.follows) > 0 || g.mustDiscard() {
		return
	}
	g.enterPhase(PhaseDraw)
}

// resumeEnd continues a paused End phase once no decision is open or queued and nothing is
// pending, queued or chained: it reruns endPhase and reports whether the turn passed (settle
// then runs the new turn's steps and opens what they offered). Game over stops it.
func (g *Game) resumeEnd() bool {
	if g.phase != PhaseEnd || g.over || g.decision != nil || len(g.offers) > 0 || len(g.pending) > 0 || len(g.triggers) > 0 || len(g.chain) > 0 {
		return false
	}
	turn := g.turn
	g.endPhase()
	return g.turn != turn
}

// mustDiscard reports whether the current player holds more cards than the hand limit; 0 means no limit.
func (g *Game) mustDiscard() bool {
	return g.rules.MaxHand > 0 && len(g.hands[g.current]) > g.rules.MaxHand
}
