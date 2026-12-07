package match

import "github.com/vukyn/card-fight/internal/engine"

// maxFollowUp bounds the plays one follow-up makes; a turn needs far fewer to settle.
const maxFollowUp = 64

// followUpLocked makes the plays the match owes the agent after any play, under the same lock:
// first a chain window that offers the agent only skip is answered at once (autoSkipLocked, with
// or without a time limit), then, while the agent's turn is expired, one timeout play
// (catchUpStepLocked), repeated until neither applies. The plays it returns must be finished once
// m.mu is released.
func (m *Match) followUpLocked() []played {
	var rs []played
	skips, timeouts := 0, 0
	for range maxFollowUp {
		if r, ok := m.autoSkipLocked(); ok {
			rs = append(rs, r)
			skips++
			continue
		}
		r, ok := m.catchUpStepLocked()
		if !ok {
			return rs
		}
		rs = append(rs, r)
		timeouts++
	}
	m.logger.Error("match: follow-up plays did not settle", "match", m.ID, "auto_skips", skips, "timeout_plays", timeouts)
	return rs
}

// autoSkipLocked plays choose:skip for the agent when its open decision is a chain window
// (RUL-030) whose only option is skip, so the agent is never woken for it: every play that may
// open one runs followUpLocked under the same lock, and a waiter only looks once it is released.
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
