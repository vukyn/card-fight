// Package match coordinates one game between two seats (a human and an agent).
package match

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
)

// Entry is one engine event plus the reason the acting seat gave for it. Reason is masked for
// the human (AGT-010); raw keeps the agent's reason as written, for the agent's own seat only
// (AGT-012). It is unexported, so it never reaches JSON: not the WS, not log.jsonl.
type Entry struct {
	engine.Event
	Reason string `json:"reason,omitempty"`
	raw    string
	forced []engine.Card // cards a set: reason masks despite a public copy, while still face down (AGT-013)
	// sealed marks an opening answer given while the other seat is still deciding (RUL-027): only
	// the seat that played it reads its reason until the step resolves. held keeps the human-facing
	// reason of a sealed agent answer, whose Reason stays empty until then.
	sealed bool
	held   string
}

// seatReason is the reason p reads for e: the agent reads its own reasons as written, and a sealed
// opening answer's reason reaches only the seat that gave it.
func (m *Match) seatReason(p engine.PlayerID, e Entry) string {
	if e.sealed && e.Player != p {
		return ""
	}
	if p == m.Agent && e.raw != "" {
		return e.raw
	}
	return e.Reason
}

// seatEntries returns copies of es as p reads their reasons.
func (m *Match) seatEntries(p engine.PlayerID, es []Entry) []Entry {
	out := make([]Entry, len(es))
	for i, e := range es {
		out[i] = Entry{Event: e.Event, Reason: m.seatReason(p, e)}
	}
	return out
}

// StripPrintingEntries returns copies of es with every card's Printing cleared;
// everything that reaches the agent goes through it.
func StripPrintingEntries(es []Entry) []Entry {
	evts := make([]engine.Event, len(es))
	for i, e := range es {
		evts[i] = e.Event
	}
	stripped := engine.StripPrintingEvents(evts)
	out := make([]Entry, len(es))
	for i := range es {
		out[i] = Entry{Event: stripped[i], Reason: es[i].Reason}
	}
	return out
}

// TurnInfo is what a seat gets back from WaitForTurn.
type TurnInfo struct {
	View      engine.PlayerView
	Legal     []engine.Action
	NewEvents []Entry // filtered for the seat, since that seat's previous WaitForTurn
	Status    string  // "your_turn" | "still_waiting" | "game_over"
	// Decision is the open decision when this seat is its decider, else nil. The view
	// carries every open decision, since a decision is public unless Private: then the
	// non-decider sees no options.
	Decision *engine.Decision
}

// ChatLine is one line of the banter chat between the human and the chat Claude.
// Chat is kept apart from the game log: it never enters entries, History, View or
// log.jsonl, so the playing agent cannot read it through any MCP tool.
type ChatLine struct {
	From string `json:"from"` // "me" (the human) | "claude" (the chat Claude)
	Text string `json:"text"`
	Turn int    `json:"turn"` // engine turn when the line was added
	Seq  int    `json:"seq"`  // 1-based position in the match's chat
}

// Update is a broadcast message. Entries are unfiltered; consumers filter per seat.
type Update struct {
	Kind    string          `json:"kind"` // "entries" | "entry_patch" | "agent" | "agent_patch" | "agent_status" | "chat" | "chat_status"
	Entries []Entry         `json:"entries,omitempty"`
	Agent   json.RawMessage `json:"agent,omitempty"`
	Index   int             `json:"index,omitempty"`       // kind "agent_patch": the item's position among agent items
	Chat    *ChatLine       `json:"chat,omitempty"`        // kind "chat"
	Status  *ChatStatus     `json:"chat_status,omitempty"` // kind "chat_status"
}

// ChatStatus tells the UI whether the player may send a chat line now: chat is on, no
// chat call is in flight (busy) and the chat Claude has replies left this turn.
type ChatStatus struct {
	On   bool `json:"on"`
	Busy bool `json:"busy"`
	Left int  `json:"left"` // replies the chat Claude can still make this turn
}

// subBuffer is each subscriber's channel capacity. A subscriber that falls this far
// behind is closed and removed; it can call Subscribe again to resync from the backlog.
const subBuffer = 256

type Match struct {
	ID           string
	Human, Agent engine.PlayerID
	RunDir       string

	mu       sync.Mutex
	g        *engine.Game
	entries  []Entry
	cursor   [2]int // per-seat index into entries for NewEvents
	updates  []Update
	subs     map[int]chan Update
	nextSub  int
	file     *os.File
	changed  chan struct{} // closed and replaced on every state change
	onOver   []func()
	overDone bool // game-over callbacks already fired
	closed   bool // Close ran: plays and chat are refused
	lessons  bool // submit_lessons saved this match's lessons (AGT-005)
	// lessonScopes holds the lesson files submit_lessons already wrote in this match (AGT-025).
	lessonScopes map[string]bool

	agentCount int         // agent panel items published so far
	agentItems []agentItem // published items that still hide a name (AGT-013) or are sealed (RUL-027)
	sealed     []int       // indexes in entries of the sealed opening answers (RUL-027)

	namesVI map[string]string // id -> Vietnamese name, masked like the English one (SetNamesVI)
	scopes  LessonScopes      // which lesson files this match reads and writes (AGT-019)

	startDeck []DeckLine // the agent's deck as the match started (AGT-022); fixed after New

	mcpToken string // per-match secret the agent sends on /mcp/{id}; never logged

	chat      []ChatLine
	chatFile  *os.File
	chatState ChatStatus
	onEntries []func([]Entry)

	// The human's trap window timer. trapKey is the index in entries of the open event of the
	// window it belongs to, so a timer that fires after its window closed finds a different key
	// (or none) and does nothing. Tests replace afterFunc and now with fakes.
	afterFunc    func(time.Duration, func()) stopper
	now          func() time.Time
	logger       *slog.Logger // reports errors of the timer's own plays, which have no caller
	trapTimer    stopper
	trapKey      int
	trapDeadline time.Time

	// The agent's time limit (AGT-006, agent_timeout.go); agentLimit <= 0 arms nothing.
	agentLimit     time.Duration
	agentTurnTimer stopper
	agentTurnKey   int // the agent turn the turn clock was armed for; noTurn when none
	agentExpired   int // the agent turn whose clock ran out; noTurn when none
	agentDecTimer  stopper
	agentDecKey    int
}

// stopper is the part of *time.Timer the trap window timer needs.
type stopper interface{ Stop() bool }

// DecisionTimeout is how long the human seat may leave any open decision (a trap response window,
// an effect's choice) before the match answers it on their behalf (EFX-040): Bỏ qua when offered,
// else the first option. The agent seat has its own, optional limit (SetAgentTurnTimeout).
const DecisionTimeout = 45 * time.Second

// TrapWindowTimeout is DecisionTimeout, under the name the trap window shipped with (RUL-012).
const TrapWindowTimeout = DecisionTimeout

// trapTimeoutReason is the reason stamped on the skip the match plays when the window times out.
const trapTimeoutReason = "timeout"

// DecisionDeadline is when the open decision of p is answered for it, or the zero time when p
// has no timed decision open.
func (m *Match) DecisionDeadline(p engine.PlayerID) time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p != m.Human || m.trapTimer == nil {
		return time.Time{}
	}
	return m.trapDeadline
}

// humanTrapWindowLocked reports whether a decision decided by the human is open (a trap response
// window or, since EFX-040, any effect's decision), or the human still owes its opening answer
// (RUL-027).
func (m *Match) humanTrapWindowLocked() bool {
	if _, over := m.g.Winner(); over || m.closed {
		return false
	}
	v := m.g.View(m.Human)
	if v.Opening != nil {
		return !v.Opening.Decided
	}
	return v.Decision != nil && v.Decision.Decider == m.Human
}

// openingLocked reports whether the opening redraw step is under way (RUL-027).
func (m *Match) openingLocked() bool {
	return m.g.Phase() == engine.PhaseSetup && m.g.View(m.Human).Opening != nil
}

// openingKeep is the opening answer a timeout plays (RUL-027).
const openingKeep = "keep"

// timeoutAnswer is the option a timed-out decision takes (EFX-040, owner decision 2026-11-28):
// skip when it is offered, else the first option; "" when there is none.
func timeoutAnswer(opts []engine.ChoiceOption) string {
	if slices.ContainsFunc(opts, func(o engine.ChoiceOption) bool { return o.ID == "skip" }) {
		return "skip"
	}
	if len(opts) == 0 {
		return ""
	}
	return opts[0].ID
}

// disarmTrapLocked stops the trap window timer, if any.
func (m *Match) disarmTrapLocked() {
	if m.trapTimer != nil {
		m.trapTimer.Stop()
	}
	m.trapTimer = nil
	m.trapDeadline = time.Time{}
}

// syncTrapTimerLocked runs after every state change, once es (the new entries) are appended:
// it arms a timer when es opened a human trap window, keeps the running one while its window
// stays open, and disarms it otherwise (answered, game over, closed).
func (m *Match) syncTrapTimerLocked(es []Entry) {
	if !m.humanTrapWindowLocked() {
		m.disarmTrapLocked()
		return
	}
	base := len(m.entries) - len(es)
	open := -1
	for i, e := range es {
		if e.Type == engine.EvDecision && e.Detail == "open" && e.Player == m.Human {
			open = base + i
		}
	}
	if open < 0 && m.trapTimer != nil {
		return // the same window is still open
	}
	if open < 0 {
		open = base // a window open without its event in es: key it to this change
	}
	m.disarmTrapLocked()
	key := open
	m.trapKey = key
	m.trapDeadline = m.now().Add(DecisionTimeout)
	m.trapTimer = m.afterFunc(DecisionTimeout, func() { m.trapTimeout(key) })
}

// trapTimeout answers the human's open decision keyed key (a trap window or an effect's choice), if it is
// still open: skip when offered, else the first option (EFX-040), through
// the same path as any play. It waits for the match lock like any other caller.
func (m *Match) trapTimeout(key int) {
	m.mu.Lock()
	if m.trapTimer == nil || m.trapKey != key || !m.humanTrapWindowLocked() {
		m.mu.Unlock()
		return
	}
	action := openingKeep // the opening answer (RUL-027)
	if d := m.g.View(m.Human).Decision; d != nil {
		id := timeoutAnswer(d.Options)
		if id == "" {
			m.mu.Unlock()
			return
		}
		action = "choose:" + id
	}
	r, err := m.playLocked(m.Human, action, trapTimeoutReason)
	var rs []played
	if err == nil {
		rs = m.followUpLocked()
	}
	m.mu.Unlock()
	if err != nil {
		m.logger.Error("decision timeout: apply answer", "match", m.ID, "seat", int(m.Human), "answer", action, "err", err)
		return
	}
	if _, err := r.finish(); err != nil {
		m.logger.Error("decision timeout: answer recorded with an error", "match", m.ID, "seat", int(m.Human), "err", err)
	}
	m.finishAll(rs)
}

// New wraps g, creates runDir and opens runDir/log.jsonl. Setup events already in
// the engine log become the first entries.
func New(id string, g *engine.Game, human engine.PlayerID, runDir string) (*Match, error) {
	if err := os.MkdirAll(runDir, 0o750); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(runDir, "log.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	cf, err := os.OpenFile(filepath.Join(runDir, "chat.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		f.Close()
		return nil, err
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		f.Close()
		cf.Close()
		return nil, err
	}
	m := &Match{
		ID: id, Human: human, Agent: 1 - human, RunDir: runDir, mcpToken: hex.EncodeToString(raw[:]),
		g: g, file: f, chatFile: cf, subs: map[int]chan Update{}, changed: make(chan struct{}),
		chatState: ChatStatus{On: true},
		afterFunc: func(d time.Duration, f func()) stopper { return time.AfterFunc(d, f) }, now: time.Now, logger: slog.Default(),
	}
	m.startDeck = startDeckOf(g, m.Agent)
	for _, e := range g.Log() {
		m.entries = append(m.entries, Entry{Event: e})
	}
	if err := m.writeLocked(m.entries); err != nil {
		f.Close()
		cf.Close()
		return nil, err
	}
	m.updates = append(m.updates, Update{Kind: "entries", Entries: append([]Entry(nil), m.entries...)})
	return m, nil
}

// MCPToken is the match's MCP secret (64 hex chars, crypto/rand), written into the
// agent's .mcp.json as a bearer token. Never log it.
func (m *Match) MCPToken() string { return m.mcpToken }

// CheckMCPToken reports whether got is exactly this match's MCP token, in constant time.
func (m *Match) CheckMCPToken(got string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(m.mcpToken)) == 1
}

// beforeWaitSelect is a test hook run between WaitForTurn's state check and its select.
var beforeWaitSelect func()

// ErrClosed is returned by Play and AddChat once the match is closed.
var ErrClosed = errors.New("match: closed")

// Close closes the log and chat files and refuses further plays and chat.
// Closing twice is a no-op.
func (m *Match) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	m.closed = true
	m.disarmTrapLocked()
	m.disarmAgentLocked()
	return errors.Join(m.file.Close(), m.chatFile.Close())
}

func (m *Match) writeLocked(es []Entry) error {
	for _, e := range es {
		if e.sealed && e.held != "" {
			e.Reason = e.held // log.jsonl is server-side: it keeps a sealed answer's reason (RUL-027)
		}
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if _, err := m.file.Write(append(b, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// broadcastLocked records u in the backlog and sends it to subscribers without blocking.
func (m *Match) broadcastLocked(u Update) {
	m.updates = append(m.updates, u)
	for id, ch := range m.subs {
		select {
		case ch <- u:
		default:
			close(ch) // slow subscriber: drop it
			delete(m.subs, id)
		}
	}
}

func (m *Match) notifyLocked() {
	close(m.changed)
	m.changed = make(chan struct{})
}

// Play applies actionID for p, logs the resulting entries and wakes waiters. reason is
// stamped only on the first entry (the action's own event), not on follow-on events
// of the same apply such as the next player's turn_start/draw. If the log write fails the action is still applied; entries and the error are both returned.
func (m *Match) Play(p engine.PlayerID, actionID, reason string) ([]Entry, error) {
	m.mu.Lock()
	r, err := m.playLocked(p, actionID, reason)
	var rs []played
	if err == nil {
		rs = m.followUpLocked()
	}
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	es, err := r.finishWithSkips(&rs)
	m.finishAll(rs)
	return m.seatEntries(p, es), err
}

// PlayGuarded is Play with guard run under the match lock, on p's view and legal actions at the
// moment of the apply, so nothing can change in between (AGT-012: the agent's card guard). A
// non-nil error from guard refuses the play: it is returned as is and nothing is recorded.
func (m *Match) PlayGuarded(p engine.PlayerID, actionID, reason string, guard func(engine.PlayerView, []engine.Action) error) ([]Entry, error) {
	m.mu.Lock()
	if err := guard(m.g.View(p), m.g.LegalActions(p)); err != nil {
		m.mu.Unlock()
		return nil, err
	}
	r, err := m.playLocked(p, actionID, reason)
	var rs []played
	if err == nil {
		rs = m.followUpLocked()
	}
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	es, err := r.finishWithSkips(&rs)
	m.finishAll(rs)
	return m.seatEntries(p, es), err
}

// played is what a successful apply leaves to do once the match lock is released.
type played struct {
	es       []Entry
	werr     error
	entryCbs []func([]Entry)
	overCbs  []func()
	// autoSkip marks the match's own answer to a skip-only chain window (autoSkipLocked).
	autoSkip bool
}

// playLocked applies actionID for p and records the result: entries, log.jsonl, broadcast,
// waiters and the trap window timer. The callbacks it returns must run after m.mu is released.
func (m *Match) playLocked(p engine.PlayerID, actionID, reason string) (played, error) {
	if m.closed {
		return played{}, ErrClosed
	}
	evts, err := m.g.Apply(p, actionID)
	if err != nil {
		return played{}, err
	}
	es := make([]Entry, len(evts))
	for i, e := range evts {
		es[i] = Entry{Event: e}
	}
	if len(es) > 0 {
		// Masked against the state after the action (AGT-010): the card just played is public
		// by now, a card just set face down is not, and stays masked even when a copy of it is
		// public (review I2).
		var set []engine.Card
		for _, e := range evts {
			if e.Type == engine.EvSet && e.Player == m.Agent && e.Card != nil {
				set = append(set, *e.Card)
			}
		}
		es[0].Reason = m.maskLocked(reason, set...)
		if es[0].Reason != reason {
			es[0].raw = reason
			es[0].forced = set
		}
		// An opening answer given while the other seat still decides is sealed (RUL-027): the other
		// seat learns only that an answer was made until the step resolves.
		if slices.ContainsFunc(evts, func(e engine.Event) bool { return e.Type == engine.EvOpeningChoice }) && m.openingLocked() {
			es[0].sealed = true
			if p == m.Agent {
				if es[0].raw == "" {
					es[0].raw = reason
				}
				es[0].held, es[0].Reason = es[0].Reason, ""
			}
			m.sealed = append(m.sealed, len(m.entries))
		}
	}
	m.entries = append(m.entries, es...)
	r := played{es: es, werr: m.writeLocked(es)}
	m.broadcastLocked(Update{Kind: "entries", Entries: append([]Entry(nil), es...)})
	m.unsealLocked()
	m.remaskLocked()
	m.notifyLocked()
	m.syncTrapTimerLocked(es)
	m.syncAgentTimerLocked(es)
	if _, over := m.g.Winner(); over && !m.overDone {
		m.overDone = true
		r.overCbs = m.onOver
	}
	r.entryCbs = slices.Clone(m.onEntries)
	return r, nil
}

// unsealLocked opens the sealed opening answers once the opening step has resolved (RUL-027): the
// agent's reason goes out to the human as an entry_patch, and the backlog is patched like a re-mask.
func (m *Match) unsealLocked() {
	if len(m.sealed) == 0 || m.openingLocked() {
		return
	}
	for _, i := range m.sealed {
		e := &m.entries[i]
		e.sealed = false
		if e.held == "" {
			continue
		}
		e.Reason, e.held = e.held, ""
		m.patchBacklogEntryLocked(e.Seq, e.Reason)
		m.broadcastLocked(Update{Kind: "entry_patch", Entries: []Entry{{Event: e.Event, Reason: e.Reason}}})
	}
	m.sealed = nil
}

// finishWithSkips finishes r and then the auto-skips that directly follow it in *rs, which it
// removes, and returns their entries joined: the skip-only windows r opened are part of what it
// did (RUL-030). The first error wins.
func (r played) finishWithSkips(rs *[]played) ([]Entry, error) {
	es, err := r.finish()
	for len(*rs) > 0 && (*rs)[0].autoSkip {
		more, ferr := (*rs)[0].finish()
		es = append(es, more...)
		if err == nil {
			err = ferr
		}
		*rs = (*rs)[1:]
	}
	return es, err
}

// finish runs the callbacks of a play, without the match lock, and returns its result.
func (r played) finish() ([]Entry, error) {
	for _, fn := range r.entryCbs {
		fn(append([]Entry(nil), r.es...))
	}
	for _, fn := range r.overCbs {
		fn()
	}
	if r.werr != nil {
		return r.es, fmt.Errorf("log write: %w", r.werr)
	}
	return r.es, nil
}

func (m *Match) filterLocked(es []Entry, p engine.PlayerID) []Entry {
	evts := make([]engine.Event, len(es))
	for i, e := range es {
		evts[i] = e.Event
	}
	vs := engine.ViewEvents(evts, p)
	out := make([]Entry, len(es))
	for i := range es {
		out[i] = Entry{Event: vs[i], Reason: m.seatReason(p, es[i])}
	}
	return out
}

func (m *Match) infoLocked(p engine.PlayerID, status string) TurnInfo {
	ti := TurnInfo{
		View:      m.g.View(p),
		Legal:     m.g.LegalActions(p),
		NewEvents: m.filterLocked(m.entries[m.cursor[p]:], p),
		Status:    status,
	}
	if d := ti.View.Decision; d != nil && d.Decider == p {
		ti.Decision = d
	}
	m.cursor[p] = len(m.entries)
	return ti
}

// WaitForTurn blocks until p must act (its turn, or a decision it must answer), the game
// ends, maxWait elapses or ctx is done.
func (m *Match) WaitForTurn(ctx context.Context, p engine.PlayerID, maxWait time.Duration) (TurnInfo, error) {
	timer := time.NewTimer(maxWait)
	defer timer.Stop()
	timedOut := false
	m.mu.Lock()
	for {
		if _, over := m.g.Winner(); over {
			ti := m.infoLocked(p, "game_over")
			m.mu.Unlock()
			return ti, nil
		}
		// CanAct, not Current: a seat that must answer a decision acts during the
		// opponent's turn, and the turn player waits until it does. In the opening step
		// (RUL-027) both undecided seats may act at once.
		if m.g.CanAct(p) {
			ti := m.infoLocked(p, "your_turn")
			m.mu.Unlock()
			return ti, nil
		}
		// Checked after the state: when a change and the timeout land together, select may
		// take the timer, and the loop above must still see the change first.
		if timedOut {
			ti := m.infoLocked(p, "still_waiting")
			m.mu.Unlock()
			return ti, nil
		}
		ch := m.changed
		m.mu.Unlock()
		if beforeWaitSelect != nil {
			beforeWaitSelect()
		}
		select {
		case <-ch:
			m.mu.Lock()
		case <-timer.C:
			timedOut = true
			m.mu.Lock()
		case <-ctx.Done():
			return TurnInfo{}, ctx.Err()
		}
	}
}

// History returns entries from turn sinceTurn onward, filtered for p.
func (m *Match) History(p engine.PlayerID, sinceTurn int) []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	var sel []Entry
	for _, e := range m.entries {
		if e.Turn >= sinceTurn {
			sel = append(sel, e)
		}
	}
	return m.filterLocked(sel, p)
}

// MarkLessonsSaved records that submit_lessons saved this match's lessons (AGT-005): a post-game
// review that ends without it can be restarted.
func (m *Match) MarkLessonsSaved() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lessons = true
}

// LessonsSaved reports whether submit_lessons saved this match's lessons.
func (m *Match) LessonsSaved() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lessons
}

// MarkLessonScopeSaved records that submit_lessons wrote one lesson file (a scope stem) in this
// match (AGT-025): its line numbers no longer match the review prompt, so it takes no more edits.
func (m *Match) MarkLessonScopeSaved(scope string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lessonScopes == nil {
		m.lessonScopes = map[string]bool{}
	}
	m.lessonScopes[scope] = true
}

// LessonScopeSaved reports whether submit_lessons already wrote that lesson file in this match.
func (m *Match) LessonScopeSaved(scope string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lessonScopes[scope]
}

// MaxHP is the game's HP cap (Ruleset.StartHP); it never changes during a match.
func (m *Match) MaxHP() int { return m.g.MaxHP() }

// Rules is the game's Ruleset; it never changes during a match, so it needs no lock.
func (m *Match) Rules() engine.Ruleset { return m.g.Rules() }

// View returns p's view and legal actions.
func (m *Match) View(p engine.PlayerID) (engine.PlayerView, []engine.Action) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.g.View(p), m.g.LegalActions(p)
}

// Subscribe returns a live channel plus every Update broadcast so far. The channel is
// closed on cancel, or by the match if the subscriber falls subBuffer updates behind.
func (m *Match) Subscribe() (<-chan Update, func(), []Update) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ch := make(chan Update, subBuffer)
	id := m.nextSub
	m.nextSub++
	m.subs[id] = ch
	backlog := append([]Update(nil), m.updates...)
	cancel := func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if c, ok := m.subs[id]; ok {
			close(c)
			delete(m.subs, id)
		}
	}
	return ch, cancel, backlog
}

// PublishAgent broadcasts an agent update (kind "agent" or "agent_status").
func (m *Match) PublishAgent(kind string, payload any) {
	b, err := json.Marshal(payload)
	if err != nil {
		b, _ = json.Marshal(map[string]string{"error": err.Error()})
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if kind == "agent" {
		m.agentCount++ // keeps agent_patch indexes aligned with the UI's item list
	}
	m.broadcastLocked(Update{Kind: kind, Agent: b})
}

// agentItem is one published agent panel item that still hides a name: upd is its index in
// m.updates, index its position among agent items, render rebuilds it from a mask (AGT-013).
type agentItem struct {
	upd    int
	index  int
	render func(mask func(string) string) any
	forced []engine.Card // the card a set: tool_use sets, masked despite a public copy (AGT-014)
	sealed bool          // published during the opening step: shown as openingSealItem until it resolves (RUL-027)
}

// OpeningSealText is the text the human's agent panel shows for an item the agent published during
// the opening step (RUL-027): its thinking and its play name its redraw or keep, which the human may
// learn only once both have answered. The item is patched (agent_patch) when the step resolves.
const OpeningSealText = "[Claude đang chọn ở bước mở màn]"

// openingSealItem is the panel item shown in place of a sealed one (kind text, as the agent stream's).
var openingSealItem = marshalItem(map[string]string{"kind": "text", "text": OpeningSealText})

// SetCard names the card a set: tool_use sets face down (AGT-014): its id (the play's card guard)
// or, with no id, its index in the agent's hand. Hand < 0 and no id names nothing.
type SetCard struct {
	ID   string
	Hand int
}

// resolveSetLocked returns the agent's hidden card a SetCard names: by id, a hand or face-down card
// with that id; else the hand card at Hand. An id or index that names nothing gives nil.
func (m *Match) resolveSetLocked(s SetCard) []engine.Card {
	hidden, _ := hiddenAndPublic(m.g.View(m.Agent))
	if s.ID != "" {
		for _, c := range hidden {
			if c.ID == s.ID {
				return []engine.Card{c}
			}
		}
		return nil
	}
	if hand := m.g.View(m.Agent).Me.Hand; s.Hand >= 0 && s.Hand < len(hand) {
		return []engine.Card{hand[s.Hand]}
	}
	return nil
}

// PublishAgentMasked broadcasts an agent panel item (kind "agent") built by render with the agent's
// hidden cards masked against the state now. An item that hides a name is re-rendered after every
// play and patched as "agent_patch" once a hidden name in it is public, or the game is over (AGT-013).
// render runs under the match lock and must not call back into the match.
// set, for the item of a set: tool_use, names the card being set, which stays masked even where a
// copy of its name is public (AGT-014; as a set: reason, review I2 of AGT-010).
func (m *Match) PublishAgentMasked(render func(mask func(string) string) any, set ...SetCard) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var forced []engine.Card
	for _, s := range set {
		forced = append(forced, m.resolveSetLocked(s)...)
	}
	if m.openingLocked() {
		m.agentItems = append(m.agentItems, agentItem{upd: len(m.updates), index: m.agentCount, render: render, forced: forced, sealed: true})
		m.agentCount++
		m.broadcastLocked(Update{Kind: "agent", Agent: openingSealItem})
		return
	}
	mask := m.currentMaskLocked()
	b := marshalItem(render(func(s string) string { return mask(s, forced) }))
	if bytes.Contains(b, []byte(HiddenMark)) {
		m.agentItems = append(m.agentItems, agentItem{upd: len(m.updates), index: m.agentCount, render: render, forced: forced})
	}
	m.agentCount++
	m.broadcastLocked(Update{Kind: "agent", Agent: b})
}

func marshalItem(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		b, _ = json.Marshal(map[string]string{"error": err.Error()})
	}
	return b
}

// OnGameOver registers fn to run once, outside the lock, after the game ends.
// If the game is already over, fn runs immediately.
func (m *Match) OnGameOver(fn func()) {
	m.mu.Lock()
	if _, over := m.g.Winner(); over && m.overDone {
		m.mu.Unlock()
		fn()
		return
	}
	m.onOver = append(m.onOver, fn)
	m.mu.Unlock()
}

// OnEntries registers fn to run, outside the lock, after every successful Play with the
// (unfiltered) entries it produced. fn must not block: it runs on the player's call.
func (m *Match) OnEntries(fn func([]Entry)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onEntries = append(m.onEntries, fn)
}

// Turn returns the current engine turn number.
func (m *Match) Turn() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.g.Turn()
}

// AddChat appends a chat line, writes it to chat.jsonl and broadcasts it (kind "chat").
// The line is kept and broadcast even if the file write fails; the error is returned.
func (m *Match) AddChat(from, text string) (ChatLine, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ChatLine{}, ErrClosed
	}
	line := ChatLine{From: from, Text: text, Turn: m.g.Turn(), Seq: len(m.chat) + 1}
	m.chat = append(m.chat, line)
	var werr error
	if b, err := json.Marshal(line); err != nil {
		werr = err
	} else if _, err := m.chatFile.Write(append(b, '\n')); err != nil {
		werr = fmt.Errorf("chat log write: %w", err)
	}
	l := line
	m.broadcastLocked(Update{Kind: "chat", Chat: &l})
	return line, werr
}

// Chat returns a copy of the chat so far.
func (m *Match) Chat() []ChatLine {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]ChatLine(nil), m.chat...)
}

// ChatEnabled reports whether the chat Claude may be called for this match (default on).
func (m *Match) ChatEnabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.chatState.On
}

// ChatStatus returns the current chat status.
func (m *Match) ChatStatus() ChatStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.chatState
}

// SetChatEnabled switches the chat Claude on or off and broadcasts the status.
func (m *Match) SetChatEnabled(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chatState.On = on
	m.publishChatStatusLocked()
}

// SetChatActivity records whether a chat call is in flight and how many replies are left
// this turn; the status is broadcast only when it changes.
func (m *Match) SetChatActivity(busy bool, left int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.chatState.Busy == busy && m.chatState.Left == left {
		return
	}
	m.chatState.Busy, m.chatState.Left = busy, left
	m.publishChatStatusLocked()
}

func (m *Match) publishChatStatusLocked() {
	st := m.chatState
	m.broadcastLocked(Update{Kind: "chat_status", Status: &st})
}
