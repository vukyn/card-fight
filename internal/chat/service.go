package chat

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

// Limits (AGT-008).
const (
	// MaxPlayerChars caps a player line, counted in characters after trimming.
	MaxPlayerChars = 200
	// DefaultPerTurn is how many replies the chat Claude may make per engine turn,
	// event comments included.
	DefaultPerTurn = 3
	// DefaultTimeout bounds one chat call.
	DefaultTimeout = 30 * time.Second
	// maxReplyChars caps a chat Claude line shown to the player.
	maxReplyChars = 280
	// bigHit is the damage that counts as a notable event.
	bigHit = 5
)

// Errors returned by Say. The WS handler turns them into {"type":"error"}.
var (
	ErrEmpty         = errors.New("chat: empty message")
	ErrTooLong       = fmt.Errorf("chat: message longer than %d characters", MaxPlayerChars)
	ErrChatOff       = errors.New("chat: the chat Claude is switched off")
	ErrBusy          = errors.New("chat: the chat Claude is still answering")
	ErrNoRepliesLeft = errors.New("chat: no replies left this turn")
	ErrNotAttached   = errors.New("chat: match has no chat")
)

// Options configures a Service. Zero values take the defaults above.
type Options struct {
	Runner  Runner
	Timeout time.Duration
	PerTurn int
}

// state is one match's chat bookkeeping. A single call slot: while busy, player sends
// are refused and event comments skipped, so calls never overlap and nothing queues.
type state struct {
	dir      string
	busy     bool
	turn     int // engine turn that used counts against
	used     int
	autoTurn int // last turn with an event comment (0 = none)
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

// Service answers player chat and comments on notable events for attached matches.
// Lock order: Service.mu before the match's own lock (Service calls into match while
// holding mu; match calls OnEntries callbacks without its lock).
type Service struct {
	opts Options

	mu      sync.Mutex
	matches map[*match.Match]*state
	closed  bool
}

func NewService(o Options) *Service {
	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}
	if o.PerTurn <= 0 {
		o.PerTurn = DefaultPerTurn
	}
	return &Service{opts: o, matches: map[*match.Match]*state{}}
}

// Attach starts chat for m: prepares runs/<match>/chat, publishes the initial status and
// listens for notable events.
func (s *Service) Attach(m *match.Match) {
	dir, err := PrepareDir(m)
	if err != nil {
		log.Printf("chat %s: prepare dir: %v", m.ID, err) // calls are then skipped silently
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	if s.closed || s.matches[m] != nil {
		s.mu.Unlock()
		cancel()
		return
	}
	st := &state{dir: dir, turn: m.Turn(), ctx: ctx, cancel: cancel}
	s.matches[m] = st
	s.publishLocked(m, st)
	s.mu.Unlock()
	m.OnEntries(func(es []match.Entry) { s.notable(m, es) })
}

// Detach stops chat for m and waits for its call (bounded by the call timeout).
func (s *Service) Detach(m *match.Match) {
	s.mu.Lock()
	st := s.matches[m]
	delete(s.matches, m)
	s.mu.Unlock()
	if st != nil {
		st.cancel()
		st.wg.Wait()
	}
}

// Close detaches every match; later Attach calls do nothing.
func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	ms := make([]*match.Match, 0, len(s.matches))
	for m := range s.matches {
		ms = append(ms, m)
	}
	s.mu.Unlock()
	for _, m := range ms {
		s.Detach(m)
	}
}

// syncTurnLocked resets the per-turn allowance when the engine turn has moved on.
func (s *Service) syncTurnLocked(m *match.Match, st *state) {
	if t := m.Turn(); t != st.turn {
		st.turn, st.used = t, 0
	}
}

func (s *Service) publishLocked(m *match.Match, st *state) {
	m.SetChatActivity(st.busy, max(s.opts.PerTurn-st.used, 0))
}

// Say validates and records a player line, then starts the chat Claude's reply. It is
// refused, and nothing is recorded, when chat is off, a call is in flight or no replies
// are left this turn. It never blocks on the call.
func (s *Service) Say(m *match.Match, text string) (match.ChatLine, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return match.ChatLine{}, ErrEmpty
	}
	if utf8.RuneCountInString(text) > MaxPlayerChars {
		return match.ChatLine{}, ErrTooLong
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.matches[m]
	if st == nil {
		return match.ChatLine{}, ErrNotAttached
	}
	s.syncTurnLocked(m, st)
	switch {
	case !m.ChatEnabled():
		return match.ChatLine{}, ErrChatOff
	case st.busy:
		return match.ChatLine{}, ErrBusy
	case st.used >= s.opts.PerTurn:
		return match.ChatLine{}, ErrNoRepliesLeft
	}
	line, err := m.AddChat("me", text)
	if err != nil {
		log.Printf("chat %s: %v", m.ID, err) // the line is still kept and broadcast
	}
	s.startLocked(m, st, Trigger{Player: text, Seq: line.Seq})
	return line, nil
}

// notable is the OnEntries hook: after a destroyed unit, a big hit or the end of the
// game it starts one event comment per turn, if chat is on, idle and not capped.
func (s *Service) notable(m *match.Match, es []match.Entry) {
	desc := notableEvent(m, es)
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.matches[m]
	if st == nil {
		return
	}
	s.syncTurnLocked(m, st)
	if desc == "" || !m.ChatEnabled() || st.busy || st.used >= s.opts.PerTurn || st.autoTurn == st.turn {
		s.publishLocked(m, st) // a turn change still updates "left"
		return
	}
	st.autoTurn = st.turn
	s.startLocked(m, st, Trigger{Event: desc, Turn: st.turn})
}

// atTurn is " ở lượt N", or nothing for an event without a turn.
func atTurn(turn int) string {
	if turn <= 0 {
		return ""
	}
	return fmt.Sprintf(" ở lượt %d", turn)
}

// notableEvent picks the most notable thing in es: game over, then a destroyed unit,
// then a hit of at least bigHit. Only public facts are used. A destroy names the card,
// its owner in the chat Claude's own person and the turn (AGT-021), so the comment is about
// that event and not an older one among the recent lines.
func notableEvent(m *match.Match, es []match.Entry) string {
	var destroy, hit string
	for _, e := range es {
		switch {
		case e.Type == engine.EvGameOver:
			return "ván đấu vừa kết thúc"
		case e.Type == engine.EvDestroy && destroy == "" && (e.Card == nil || !e.Card.IsSpell()):
			owner := e.Player
			if e.Foreign {
				owner = 1 - e.Player // a foreign unit goes home to its owner (RUL-021)
			}
			name := "một quái"
			if e.Card != nil {
				name = "quái " + neutralise(e.Card.Name)
			}
			destroy = fmt.Sprintf("%s của %s bị phá%s", name, ownerOf(m, owner), atTurn(e.Turn))
		case e.Type == engine.EvDamage && e.Amount >= bigHit && hit == "":
			hit = fmt.Sprintf("%s mất %d HP%s", ownerOf(m, e.Player), e.Amount, atTurn(e.Turn))
		}
	}
	if destroy != "" {
		return destroy
	}
	return hit
}

// startLocked takes the call slot, uses one reply of this turn's allowance and runs the
// call in the background.
func (s *Service) startLocked(m *match.Match, st *state, t Trigger) {
	st.busy = true
	st.used++
	s.publishLocked(m, st)
	st.wg.Add(1)
	go s.run(m, st, t)
}

func (s *Service) run(m *match.Match, st *state, t Trigger) {
	defer st.wg.Done()
	reply, err := s.call(m, st, t)
	if err != nil {
		log.Printf("chat %s: %v", m.ID, err) // silent for the player
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// AGT-021: an event comment that lands after the turn moved on would read as news about
	// the new turn; drop it. A reply to the player is still shown.
	if reply != "" && t.Event != "" && t.Turn != 0 && m.Turn() != t.Turn {
		log.Printf("chat %s: dropped a late comment on turn %d (now turn %d)", m.ID, t.Turn, m.Turn())
		reply = ""
	}
	if reply != "" && st.ctx.Err() == nil && m.ChatEnabled() {
		if _, err := m.AddChat("claude", reply); err != nil {
			log.Printf("chat %s: %v", m.ID, err)
		}
	}
	st.busy = false
	if s.matches[m] == st {
		s.syncTurnLocked(m, st)
		s.publishLocked(m, st)
	}
}

func (s *Service) call(m *match.Match, st *state, t Trigger) (string, error) {
	if s.opts.Runner == nil {
		return "", errNoRunner
	}
	// Without its prepared dir the call would run in the process cwd; skip it instead.
	if st.dir == "" {
		return "", errNoDir
	}
	prompt := BuildPrompt(m, t)
	ctx, cancel := context.WithTimeout(st.ctx, s.opts.Timeout)
	defer cancel()
	out, err := s.opts.Runner.Reply(ctx, st.dir, prompt)
	if err != nil {
		return "", err
	}
	return cleanReply(out), nil
}

// cleanReply keeps one line of text; "-" (or nothing) means stay silent.
func cleanReply(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.Trim(s, `"“”`)
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "—" {
		return ""
	}
	return truncateRunes(s, maxReplyChars)
}

// pending reports whether m has a call in flight (1) or not (0). Tests use it.
func (s *Service) pending(m *match.Match) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st := s.matches[m]; st != nil && st.busy {
		return 1
	}
	return 0
}
