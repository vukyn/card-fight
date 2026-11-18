package engine

import "fmt"

type ActionType string

const (
	ActSummon       ActionType = "summon"
	ActChangeStance ActionType = "change_stance"
	ActAttack       ActionType = "attack"
	ActEndBattle    ActionType = "end_battle"
	ActEndTurn      ActionType = "end_turn"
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
}

func newAction(id string, t ActionType) Action {
	return Action{ID: id, Type: t, HandIdx: -1, FieldIdx: -1, AttackerIdx: -1, TargetIdx: -1}
}

func other(p PlayerID) PlayerID { return 1 - p }

// LegalActions lists every legal action for p in stable order; nil if not p's turn or game over.
func (g *Game) LegalActions(p PlayerID) []Action {
	if g.over || p != g.current {
		return nil
	}
	var acts []Action
	if !g.summoned && len(g.fields[p]) < g.rules.MaxField {
		for h := range g.hands[p] {
			for _, st := range []Stance{StanceAttack, StanceDefense} {
				a := newAction(fmt.Sprintf("summon:%d:%s", h, st), ActSummon)
				a.HandIdx, a.Stance = h, st
				acts = append(acts, a)
			}
		}
	}
	for i, u := range g.fields[p] {
		if u.StanceChanged || u.SummonedTurn == g.turn {
			continue
		}
		a := newAction(fmt.Sprintf("stance:%d", i), ActChangeStance)
		a.FieldIdx = i
		acts = append(acts, a)
	}
	if g.turn > 1 && !g.battleLocked {
		opp := g.fields[other(p)]
		for i, u := range g.fields[p] {
			if u.Stance != StanceAttack || u.Attacked || (!g.rules.SummonedCanAttack && u.SummonedTurn >= g.turn) {
				continue
			}
			if len(opp) == 0 {
				a := newAction(fmt.Sprintf("attack:%d:direct", i), ActAttack)
				a.AttackerIdx, a.Direct = i, true
				acts = append(acts, a)
				continue
			}
			for j := range opp {
				a := newAction(fmt.Sprintf("attack:%d:%d", i, j), ActAttack)
				a.AttackerIdx, a.TargetIdx = i, j
				acts = append(acts, a)
			}
		}
	}
	if !g.battleLocked {
		acts = append(acts, newAction("end_battle", ActEndBattle))
	}
	acts = append(acts, newAction("end_turn", ActEndTurn))
	return acts
}

// Apply executes the action with the given ID if currently legal. State and log are untouched on error.
func (g *Game) Apply(p PlayerID, actionID string) ([]Event, error) {
	if g.over {
		return nil, ErrGameOver
	}
	if p != g.current {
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
		g.fields[p] = append(g.fields[p], Unit{Card: c, Stance: act.Stance, SummonedTurn: g.turn})
		g.summoned = true
		g.emit(Event{Player: p, Type: EvSummon, Card: &c, Detail: string(act.Stance)})
	case ActChangeStance:
		u := &g.fields[p][act.FieldIdx]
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
	case ActEndBattle:
		g.battleLocked = true
		g.emit(Event{Player: p, Type: EvEndBattle})
	case ActEndTurn:
		g.endTurn(p)
	}
	return append([]Event(nil), g.log[start:]...), nil
}

func (g *Game) endTurn(p PlayerID) {
	g.battleLocked = true
	g.emit(Event{Player: p, Type: EvEndTurn})
	g.current = other(p)
	g.turn++
	g.battleLocked = false
	g.summoned = false
	for i := range g.fields[g.current] {
		g.fields[g.current][i].Attacked = false
		g.fields[g.current][i].StanceChanged = false
	}
	g.emit(Event{Player: g.current, Type: EvTurnStart})
	if !g.draw(g.current) {
		g.gameOver(p, "deck_out")
	}
}

func (g *Game) gameOver(winner PlayerID, detail string) {
	g.over = true
	g.winner = winner
	g.emit(Event{Player: winner, Type: EvGameOver, Detail: detail})
}
