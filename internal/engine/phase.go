package engine

type Phase string

const (
	PhaseDraw   Phase = "draw"
	PhaseMain1  Phase = "main1"
	PhaseBattle Phase = "battle"
	PhaseMain2  Phase = "main2"
	PhaseEnd    Phase = "end"
)

func (g *Game) Phase() Phase { return g.phase }

// enterPhase closes the current phase, opens next and runs its automatic part.
func (g *Game) enterPhase(next Phase) {
	if g.phase != "" {
		g.emit(Event{Player: g.current, Type: EvPhaseEnd, Detail: string(g.phase)})
	}
	g.phase = next
	g.emit(Event{Player: g.current, Type: EvPhaseStart, Detail: string(next)})
	switch next {
	case PhaseDraw:
		g.drawPhase()
	case PhaseEnd:
		g.endPhase()
	}
}

// drawPhase resets per-turn flags, draws one card and moves to main1; an empty deck loses.
func (g *Game) drawPhase() {
	g.summoned = false
	for i := range g.fields[g.current] {
		g.fields[g.current][i].Attacked = false
		g.fields[g.current][i].StanceChanged = false
	}
	if g.turn != 1 || g.rules.FirstPlayerDrawsTurn1 {
		if !g.draw(g.current) {
			g.gameOver(other(g.current), "deck_out")
			return
		}
	}
	g.enterPhase(PhaseMain1)
}

// endPhase waits for discards while the hand is over the limit, then finishes the turn.
func (g *Game) endPhase() {
	if g.mustDiscard() {
		return
	}
	g.passTurn()
}

// mustDiscard reports whether the current player holds more cards than the hand limit; 0 means no limit.
func (g *Game) mustDiscard() bool {
	return g.rules.MaxHand > 0 && len(g.hands[g.current]) > g.rules.MaxHand
}

// passTurn closes the end phase and hands the turn to the other player.
func (g *Game) passTurn() {
	g.emit(Event{Player: g.current, Type: EvPhaseEnd, Detail: string(PhaseEnd)})
	g.phase = ""
	g.current = other(g.current)
	g.turn++
	g.emit(Event{Player: g.current, Type: EvTurnStart})
	g.enterPhase(PhaseDraw)
}
