package match

import "github.com/vukyn/card-fight/internal/engine"

// maxFollowUp bounds the plays one follow-up makes; a turn needs far fewer to settle.
const maxFollowUp = 64

// followUpLocked makes the plays the match owes the seats after any play, under the same lock:
// first a chain window that offers its decider (either seat) only skip is answered at once
// (autoSkipLocked, with or without a time limit), then, while the agent's turn is expired, one
// timeout play (catchUpStepLocked), repeated until neither applies. The plays it returns must be
// finished once m.mu is released.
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

// skipOnlyWindow reports whether d is a chain window (RUL-030) or a third-summon window (EFX-078)
// whose only option is skip.
func skipOnlyWindow(d *engine.Decision) bool {
	return d != nil && (d.Window == engine.ChainWindow || d.Window == engine.ThirdSummonWindow) && len(d.Options) == 1 && d.Options[0].ID == "skip"
}

// autoSkipLocked plays choose:skip for the seat whose open decision is a chain or third-summon
// window whose only option is skip, the agent's and the human's alike, so neither is woken or shown a dialog for
// it: every play that may open one runs followUpLocked under the same lock, and a waiter or a WS
// state message only looks once it is released. The window still opens and is logged publicly.
// A window with any other option is the seat's to answer. ok is false when nothing was played.
func (m *Match) autoSkipLocked() (played, bool) {
	if m.closed {
		return played{}, false
	}
	if _, over := m.g.Winner(); over {
		return played{}, false
	}
	for _, p := range []engine.PlayerID{m.Agent, m.Human} {
		d := m.g.View(p).Decision
		if d == nil || d.Decider != p || !skipOnlyWindow(d) {
			continue
		}
		r, err := m.playLocked(p, "choose:skip", "")
		if err != nil {
			m.logger.Error("chain auto-skip: apply", "match", m.ID, "seat", int(p), "err", err)
			return played{}, false
		}
		r.autoSkip = true
		return r, true
	}
	return played{}, false
}
