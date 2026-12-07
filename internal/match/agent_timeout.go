package match

import (
	"slices"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
)

// The agent's time limit (AGT-006). Off when agentLimit <= 0: nothing is ever armed.
//
// Two clocks, each keyed so a timer that fires late finds a different key and does nothing:
//   - the turn clock starts with each agent turn (and with the agent's order choice after it won
//     the coin toss, turn 0, and when the opening begins for an undecided agent, RUL-027) and
//     never resets on actions; it is keyed by the turn number (openingClock for the opening step). On expiry the turn is
//     marked expired and caught up (see catchUpLocked).
//   - the decision clock starts when an agent decision opens outside the agent's turn; it is
//     keyed, like the human timer, by the index in entries of that decision's open event.

// maxCatchUp bounds the plays one catch-up makes; a turn needs far fewer to end.
const maxCatchUp = 64

// noTurn marks an agent clock key or expired turn as unset (turn 0 is the coin toss).
const noTurn = -1

// SetAgentTurnTimeout sets the agent's per-turn time limit; d <= 0 means unlimited. It is meant
// to be called once, before play, and arms the clock at once when the agent is already to act.
func (m *Match) SetAgentTurnTimeout(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disarmAgentLocked()
	m.agentExpired = noTurn
	m.agentLimit = max(d, 0)
	m.syncAgentTimerLocked(nil)
}

// AgentTurnTimeout is the limit set by SetAgentTurnTimeout; 0 means unlimited.
func (m *Match) AgentTurnTimeout() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.agentLimit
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
	m.agentTurnKey = noTurn
}

func (m *Match) stopAgentDecisionLocked() {
	if m.agentDecTimer != nil {
		m.agentDecTimer.Stop()
	}
	m.agentDecTimer = nil
	m.agentDecKey = noTurn
}

// openingClock keys the agent's opening clock (RUL-027): the step runs at turn 1 in the setup
// phase, so it needs a key of its own, and turn 1 then arms a fresh clock at its real start.
const openingClock = -2

// agentClockLocked returns the key of the agent's turn clock and whether a timed agent turn is
// under way: the coin toss (turn 0) while the agent must choose the order, the opening step while
// the agent has not answered (both seats answer at once, so CanAct, not Actor), else the agent's
// own turns.
func (m *Match) agentClockLocked() (int, bool) {
	if m.g.Phase() == engine.PhaseSetup {
		if m.openingLocked() {
			return openingClock, m.g.CanAct(m.Agent)
		}
		return m.g.Turn(), m.g.CanAct(m.Agent)
	}
	return m.g.Turn(), m.g.Current() == m.Agent
}

// agentTurnLocked reports whether a timed agent turn is under way (agentClockLocked).
func (m *Match) agentTurnLocked() bool {
	_, ok := m.agentClockLocked()
	return ok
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
	turn, mine := m.agentClockLocked()
	if !mine {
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
	if key, mine := m.agentClockLocked(); m.agentTurnTimer == nil || m.agentTurnKey != turn || m.closed || !mine || key != turn {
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
	// The timer stays set (fired) until the decision closes, so a sync while it is still open
	// does not arm it again.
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
// its open decision gets timeoutAnswer, else keep in the opening step, else end_turn when legal,
// else the first legal discard (End phase) or order choice (coin toss). It stops when the turn changes, the game ends, the human must act or nothing
// can be played. Before each of those plays, and with or without a time limit, a chain window
// that offers the agent only skip is answered at once (autoSkipLocked). The plays it returns must
// be finished once m.mu is released.
func (m *Match) catchUpLocked() []played {
	var rs []played
	for range maxCatchUp {
		if r, ok := m.autoSkipLocked(); ok {
			rs = append(rs, r)
			continue
		}
		key, mine := m.agentClockLocked()
		if m.agentLimit <= 0 || m.closed || m.agentExpired == noTurn || m.agentExpired != key || !mine || !m.g.CanAct(m.Agent) {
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

// autoSkipLocked plays choose:skip for the agent when its open decision is a chain window
// (RUL-030) whose only option is skip, so the agent is never woken for it: every play that may
// open one runs catchUpLocked under the same lock, and a waiter only looks once it is released.
// A window with any other option is the agent's to answer. ok is false when nothing was played.
func (m *Match) autoSkipLocked() (played, bool) {
	if m.closed {
		return played{}, false
	}
	if _, over := m.g.Winner(); over {
		return played{}, false
	}
	d := m.agentDecisionLocked()
	if d == nil || d.Window != engine.ChainWindow || len(d.Options) != 1 || d.Options[0].ID != "skip" {
		return played{}, false
	}
	r, err := m.playLocked(m.Agent, "choose:skip", "")
	if err != nil {
		m.logger.Error("chain auto-skip: apply", "match", m.ID, "seat", int(m.Agent), "err", err)
		return played{}, false
	}
	r.autoSkip = true
	return r, true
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
	if slices.ContainsFunc(legal, func(a engine.Action) bool { return a.ID == openingKeep }) {
		return openingKeep // the opening step (RUL-027): keep, never the first listed (redraw)
	}
	for _, t := range []engine.ActionType{engine.ActEndTurn, engine.ActDiscard, engine.ActOrder} {
		for _, a := range legal {
			if a.Type == t {
				return a.ID
			}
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
