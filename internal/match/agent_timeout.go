package match

import (
	"time"

	"github.com/vukyn/card-fight/internal/engine"
)

// The agent's time limit (AGT-006). Off when agentLimit <= 0: nothing is ever armed.
//
// Two clocks, each keyed so a timer that fires late finds a different key and does nothing:
//   - the turn clock starts with each agent turn and never resets on actions; it is keyed by the
//     turn number. On expiry the turn is marked expired and caught up (see catchUpLocked).
//   - the decision clock starts when an agent decision opens outside the agent's turn; it is
//     keyed, like the human timer, by the index in entries of that decision's open event.

// maxCatchUp bounds the plays one catch-up makes; a turn needs far fewer to end.
const maxCatchUp = 64

// SetAgentTurnTimeout sets the agent's per-turn time limit; d <= 0 means unlimited. It is meant
// to be called once, before play, and arms the clock at once when the agent is already to act.
func (m *Match) SetAgentTurnTimeout(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disarmAgentLocked()
	m.agentLimit = max(d, 0)
	m.syncAgentTimerLocked(nil)
}

// disarmAgentLocked stops both agent clocks.
func (m *Match) disarmAgentLocked() {
	m.stopAgentTurnLocked()
	m.stopAgentDecisionLocked()
}

func (m *Match) stopAgentTurnLocked() {
	if m.agentTurnTimer != nil {
		m.agentTurnTimer.Stop()
	}
	m.agentTurnTimer = nil
	m.agentTurnKey = 0
}

func (m *Match) stopAgentDecisionLocked() {
	if m.agentDecTimer != nil {
		m.agentDecTimer.Stop()
	}
	m.agentDecTimer = nil
}

// agentTurnLocked reports whether a real turn (not the opening coin toss) of the agent is under way.
func (m *Match) agentTurnLocked() bool {
	return m.g.Current() == m.Agent && m.g.Turn() >= 1
}

// agentDecisionLocked returns the open decision the agent must answer, or nil.
func (m *Match) agentDecisionLocked() *engine.Decision {
	d := m.g.View(m.Agent).Decision
	if d == nil || d.Decider != m.Agent {
		return nil
	}
	return d
}

// syncAgentTimerLocked runs after every state change, once es (the new entries) are appended. It
// arms the turn clock when an agent turn starts and the decision clock when an agent decision
// opens in the other seat's turn, and disarms each once its turn or decision is gone.
func (m *Match) syncAgentTimerLocked(es []Entry) {
	if m.agentLimit <= 0 {
		return
	}
	if _, over := m.g.Winner(); over || m.closed {
		m.disarmAgentLocked()
		return
	}
	turn := m.g.Turn()
	if !m.agentTurnLocked() {
		m.stopAgentTurnLocked()
	} else if m.agentTurnKey != turn {
		m.stopAgentTurnLocked()
		m.agentTurnKey = turn
		m.agentTurnTimer = m.afterFunc(m.agentLimit, func() { m.agentTurnTimeout(turn) })
	}

	if m.agentTurnLocked() || m.agentDecisionLocked() == nil {
		m.stopAgentDecisionLocked()
		return
	}
	base := len(m.entries) - len(es)
	open := -1
	for i, e := range es {
		if e.Type == engine.EvDecision && e.Detail == "open" && e.Player == m.Agent {
			open = base + i
		}
	}
	if open < 0 && m.agentDecTimer != nil {
		return // the same decision is still open
	}
	if open < 0 {
		open = base // a decision open without its event in es: key it to this change
	}
	m.stopAgentDecisionLocked()
	key := open
	m.agentDecKey = key
	m.agentDecTimer = m.afterFunc(m.agentLimit, func() { m.agentDecisionTimeout(key) })
}

// agentTurnTimeout runs when the clock of agent turn turn runs out: if that turn is still under
// way, it is marked expired and the match plays for the agent as far as it can now.
func (m *Match) agentTurnTimeout(turn int) {
	m.mu.Lock()
	if m.agentTurnTimer == nil || m.agentTurnKey != turn || m.closed || !m.agentTurnLocked() || m.g.Turn() != turn {
		m.mu.Unlock()
		return
	}
	if _, over := m.g.Winner(); over {
		m.mu.Unlock()
		return
	}
	m.agentTurnTimer = nil // fired; agentTurnKey stays so the turn is not re-armed
	m.agentExpired = turn
	rs := m.catchUpLocked()
	m.mu.Unlock()
	m.finishAll(rs)
}

// agentDecisionTimeout answers the agent's decision keyed key, if it is still open, through the
// same path as any play.
func (m *Match) agentDecisionTimeout(key int) {
	m.mu.Lock()
	if m.agentDecTimer == nil || m.agentDecKey != key || m.closed {
		m.mu.Unlock()
		return
	}
	if _, over := m.g.Winner(); over {
		m.mu.Unlock()
		return
	}
	d := m.agentDecisionLocked()
	if d == nil {
		m.mu.Unlock()
		return
	}
	m.agentDecTimer = nil
	var rs []played
	if id := timeoutAnswer(d.Options); id != "" {
		r, err := m.playLocked(m.Agent, "choose:"+id, trapTimeoutReason)
		if err != nil {
			m.logger.Error("agent timeout: apply answer", "match", m.ID, "seat", int(m.Agent), "answer", id, "err", err)
		} else {
			rs = append(rs, r)
			rs = append(rs, m.catchUpLocked()...)
		}
	}
	m.mu.Unlock()
	m.finishAll(rs)
}

// catchUpLocked plays for the agent while its current turn is expired and it is the one to act:
// its open decision gets timeoutAnswer, else end_turn when legal, else (an End-phase discard) the
// first legal action. It stops when the turn changes, the game ends, the human must act or nothing
// can be played. The plays it returns must be finished once m.mu is released.
func (m *Match) catchUpLocked() []played {
	var rs []played
	for range maxCatchUp {
		if m.closed || m.agentExpired == 0 || m.agentExpired != m.g.Turn() || !m.agentTurnLocked() || m.g.Actor() != m.Agent {
			return rs
		}
		if _, over := m.g.Winner(); over {
			return rs
		}
		id := m.agentTimeoutActionLocked()
		if id == "" {
			return rs
		}
		r, err := m.playLocked(m.Agent, id, trapTimeoutReason)
		if err != nil {
			m.logger.Error("agent timeout: apply", "match", m.ID, "seat", int(m.Agent), "action", id, "err", err)
			return rs
		}
		rs = append(rs, r)
	}
	m.logger.Error("agent timeout: catch-up did not end the turn", "match", m.ID, "plays", maxCatchUp)
	return rs
}

// agentTimeoutActionLocked is the action the match plays for the agent in an expired turn, or "".
func (m *Match) agentTimeoutActionLocked() string {
	if d := m.agentDecisionLocked(); d != nil {
		if id := timeoutAnswer(d.Options); id != "" {
			return "choose:" + id
		}
		return ""
	}
	legal := m.g.LegalActions(m.Agent)
	for _, a := range legal {
		if a.Type == engine.ActEndTurn {
			return a.ID
		}
	}
	for _, a := range legal {
		if a.Type == engine.ActDiscard {
			return a.ID
		}
	}
	return ""
}

// finishAll finishes plays made for a seat by a timer, which has no caller to return errors to.
func (m *Match) finishAll(rs []played) {
	for _, r := range rs {
		if _, err := r.finish(); err != nil {
			m.logger.Error("timeout play recorded with an error", "match", m.ID, "err", err)
		}
	}
}
