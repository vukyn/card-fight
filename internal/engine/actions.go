package engine

import "fmt"

type ActionType string

const (
	ActSummon       ActionType = "summon"
	ActChangeStance ActionType = "change_stance"
	ActAttack       ActionType = "attack"
	ActToBattle     ActionType = "to_battle"
	ActEndBattle    ActionType = "end_battle"
	ActEndTurn      ActionType = "end_turn"
	ActDiscard      ActionType = "discard"
	ActChoose       ActionType = "choose" // answers the open decision; id "choose:<option id>"
)

// Action is one legal move. Unused index fields are -1.
type Action struct {
	ID          string     `json:"id"`
	Type        ActionType `json:"type"`
	HandIdx     int        `json:"hand_idx"`
	FieldIdx    int        `json:"field_idx"`
	AttackerIdx int        `json:"attacker_idx"`
	TargetIdx   int        `json:"target_idx"`
	Direct      bool       `json:"direct"`
	Stance      Stance     `json:"stance"`
	// Sacrifice is the field slots a summon gives up to pay its cost.
	Sacrifice []int `json:"sacrifice,omitempty"`
}

func newAction(id string, t ActionType) Action {
	return Action{ID: id, Type: t, HandIdx: -1, FieldIdx: -1, AttackerIdx: -1, TargetIdx: -1}
}

func other(p PlayerID) PlayerID { return 1 - p }

// LegalActions lists every legal action for p in stable order; nil if p is not the actor or
// the game is over. While a decision is open only its decider acts, and only to answer it.
func (g *Game) LegalActions(p PlayerID) []Action {
	if g.over || p != g.Actor() {
		return nil
	}
	if g.decision != nil {
		return g.choiceActions()
	}
	var acts []Action
	switch g.phase {
	case PhaseMain1, PhaseMain2:
		acts = append(acts, g.mainActions(p)...)
		if g.phase == PhaseMain1 && g.turn > 1 {
			acts = append(acts, newAction("to_battle", ActToBattle))
		}
	case PhaseBattle:
		acts = append(acts, g.attackActions(p)...)
		acts = append(acts, newAction("end_battle", ActEndBattle))
	case PhaseEnd:
		return g.discardActions(p)
	default:
		return nil
	}
	acts = append(acts, newAction("end_turn", ActEndTurn))
	return acts
}

// mainActions lists summons (one per hand card, empty slot and stance) and stance changes.
func (g *Game) mainActions(p PlayerID) []Action {
	var acts []Action
	if !g.summoned {
		free := g.freeSlots(p)
		for h := range g.hands[p] {
			for _, s := range free {
				for _, st := range []Stance{StanceAttack, StanceDefense} {
					a := newAction(fmt.Sprintf("summon:%d:%d:%s", h, s, st), ActSummon)
					a.HandIdx, a.FieldIdx, a.Stance = h, s, st
					acts = append(acts, a)
				}
			}
		}
	}
	for i, u := range g.fields[p] {
		if u == nil || u.StanceChanged || u.Attacked || u.SummonedTurn == g.turn {
			continue
		}
		a := newAction(fmt.Sprintf("stance:%d", i), ActChangeStance)
		a.FieldIdx = i
		acts = append(acts, a)
	}
	return acts
}

// discardActions lists one discard per hand card while the hand is over the limit; nil otherwise.
func (g *Game) discardActions(p PlayerID) []Action {
	if !g.mustDiscard() {
		return nil
	}
	acts := make([]Action, 0, len(g.hands[p]))
	for h := range g.hands[p] {
		a := newAction(fmt.Sprintf("discard:%d", h), ActDiscard)
		a.HandIdx = h
		acts = append(acts, a)
	}
	return acts
}

// attackActions lists every attack the current units can make.
func (g *Game) attackActions(p PlayerID) []Action {
	var acts []Action
	opp := g.fields[other(p)]
	direct := g.fieldEmpty(other(p))
	for i, u := range g.fields[p] {
		if u == nil || u.Stance != StanceAttack || u.Attacked || (!g.rules.SummonedCanAttack && u.SummonedTurn >= g.turn) {
			continue
		}
		if direct {
			a := newAction(fmt.Sprintf("attack:%d:direct", i), ActAttack)
			a.AttackerIdx, a.Direct = i, true
			acts = append(acts, a)
			continue
		}
		for j, target := range opp {
			if target == nil {
				continue
			}
			a := newAction(fmt.Sprintf("attack:%d:%d", i, j), ActAttack)
			a.AttackerIdx, a.TargetIdx = i, j
			acts = append(acts, a)
		}
	}
	return acts
}

// Apply executes the action with the given ID if currently legal for p (the actor), opens the
// next queued decision once it has resolved, resumes a paused End phase once no decision is
// left, and returns deep copies of the events it caused. State and log are untouched on error.
func (g *Game) Apply(p PlayerID, actionID string) ([]Event, error) {
	if g.over {
		return nil, ErrGameOver
	}
	if p != g.Actor() {
		return nil, ErrNotYourTurn
	}
	var act *Action
	for _, a := range g.LegalActions(p) {
		if a.ID == actionID {
			a := a
			act = &a
			break
		}
	}
	if act == nil {
		return nil, fmt.Errorf("%w: %q", ErrIllegalAction, actionID)
	}
	start := len(g.log)
	switch act.Type {
	case ActSummon:
		c := g.hands[p][act.HandIdx]
		g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
		g.fields[p][act.FieldIdx] = &Unit{Card: c, Stance: act.Stance, SummonedTurn: g.turn}
		g.summoned = true
		slot := act.FieldIdx
		g.emit(Event{Player: p, Type: EvSummon, Card: &c, Slot: &slot, Detail: string(act.Stance)})
	case ActChangeStance:
		u := g.fields[p][act.FieldIdx]
		if u.Stance == StanceAttack {
			u.Stance = StanceDefense
		} else {
			u.Stance = StanceAttack
		}
		u.StanceChanged = true
		c := u.Card
		g.emit(Event{Player: p, Type: EvChangeStance, Card: &c, Detail: string(u.Stance)})
	case ActAttack:
		g.resolveAttack(p, act.AttackerIdx, act.TargetIdx, act.Direct)
	case ActToBattle:
		g.emit(Event{Player: p, Type: EvToBattle})
		g.enterPhase(PhaseBattle)
	case ActEndBattle:
		g.emit(Event{Player: p, Type: EvEndBattle})
		g.enterPhase(PhaseMain2)
	case ActEndTurn:
		g.emit(Event{Player: p, Type: EvEndTurn})
		g.enterPhase(PhaseEnd)
	case ActDiscard:
		c := g.hands[p][act.HandIdx]
		g.hands[p] = append(g.hands[p][:act.HandIdx:act.HandIdx], g.hands[p][act.HandIdx+1:]...)
		g.emit(Event{Player: p, Type: EvDiscard, Card: &c})
		g.toGraveyard(p, c)
		g.endPhase()
	case ActChoose:
		g.answer(act.ID)
	}
	// The action has fully resolved (damage and game over included): open what effects offered.
	g.openNextDecision()
	// A paused End phase goes on once the last decision has closed.
	g.resumeEnd()
	out := make([]Event, 0, len(g.log)-start)
	for _, e := range g.log[start:] {
		out = append(out, cloneEvent(e))
	}
	return out, nil
}

func (g *Game) gameOver(winner PlayerID, detail string) {
	g.over = true
	g.winner = winner
	g.offers = nil
	g.decision = nil
	g.emit(Event{Player: winner, Type: EvGameOver, Detail: detail})
}
