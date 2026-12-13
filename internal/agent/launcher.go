package agent

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
	"github.com/vukyn/card-fight/internal/proctree"
)

// mcpToolTimeoutMS bounds one MCP tool call inside the CLI. wait_for_my_turn blocks at
// most ~45s, so 2 minutes leaves headroom without hanging forever on a dead server.
const mcpToolTimeoutMS = 120000

// stderrTailBytes is how much of the child's stderr is kept for agent_status.
const stderrTailBytes = 2048

// Status is the agent_status payload published to the UI.
type Status struct {
	State      string `json:"state"` // "running" | "stopped" | "done"
	ExitCode   int    `json:"exit_code"`
	StderrTail string `json:"stderr_tail,omitempty"`
}

// statusState: "done" only for a clean exit after the game ended; anything else
// (crash, kill, early exit) is "stopped" so the UI offers a restart.
func statusState(exitCode int, over bool) string {
	if exitCode == 0 && over {
		return "done"
	}
	return "stopped"
}

// run is the agent process state of one match.
type run struct {
	workdir   string
	sessionID string
	reviewing bool           // game over: review pending or running; blocks Start/Restart
	reviewEnd bool           // the post-game review has finished (or was skipped)
	stopped   bool           // Stop was called: no review, no restart
	cmd       *exec.Cmd      // nil when not running
	tree      *proctree.Tree // kills cmd and its descendants (AGT-004); set and cleared with cmd
	done      chan struct{}  // closed when the current process has been reaped
}

// Launcher spawns one claude CLI process per match. It implements server.AgentLauncher.
type Launcher struct {
	cfg Config

	mu     sync.Mutex
	runs   map[string]*run
	closed bool

	reviewWait time.Duration // how long the review waits for the play process to exit
}

func NewLauncher(cfg Config) *Launcher {
	if cfg.ClaudeBin == "" {
		cfg.ClaudeBin = "claude"
	}
	return &Launcher{cfg: cfg, runs: map[string]*run{}, reviewWait: 30 * time.Second}
}

func startPrompt(m *match.Match) string {
	return fmt.Sprintf("You are player %d. Call wait_for_my_turn and play until the game is over. Write in English.", m.Agent)
}

func resumePrompt(m *match.Match) string {
	return fmt.Sprintf("Your session was interrupted. You are still player %d. Call wait_for_my_turn and keep playing until the game is over. Write in English.", m.Agent)
}

// Start prepares the workdir and spawns the agent for a new match.
func (l *Launcher) Start(m *match.Match) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return errors.New("launcher closed")
	}
	if r := l.runs[m.ID]; r != nil && (r.cmd != nil || r.reviewing) {
		return errors.New("agent already running")
	}
	dir, err := PrepareWorkdir(l.cfg, m)
	if err != nil {
		return fmt.Errorf("prepare workdir: %w", err)
	}
	r := &run{workdir: dir}
	if err := l.spawnLocked(m, r, startPrompt(m), "", false); err != nil {
		return err
	}
	l.runs[m.ID] = r
	// The callback may run synchronously (game already over) while l.mu is held,
	// so it only starts a goroutine.
	m.OnGameOver(func() { go l.review(m) })
	return nil
}

// Restart resumes the agent's session (fresh start if no session id was captured).
// A still-running play process is killed and reaped first (ruling R14). After the
// game is over it re-runs a post-game review that ended without saving lessons (AGT-005).
func (l *Launcher) Restart(m *match.Match) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for {
		if l.closed {
			return errors.New("launcher closed")
		}
		if v, _ := m.View(m.Agent); v.Over {
			return l.restartReviewLocked(m)
		}
		r := l.runs[m.ID]
		if r != nil && r.stopped {
			return errors.New("agent was stopped")
		}
		if r == nil || r.cmd == nil {
			break
		}
		// Kill the running process and wait for pump to reap it (it takes l.mu).
		if r.cmd.Process != nil {
			r.tree.Kill()
		}
		done := r.done
		l.mu.Unlock()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			l.mu.Lock()
			return errors.New("agent process did not exit after kill")
		}
		l.mu.Lock() // re-check everything: state may have moved while unlocked
	}
	r := l.runs[m.ID]
	if r == nil {
		dir, err := PrepareWorkdir(l.cfg, m)
		if err != nil {
			return fmt.Errorf("prepare workdir: %w", err)
		}
		r = &run{workdir: dir}
		l.runs[m.ID] = r
		m.OnGameOver(func() { go l.review(m) })
	}
	if r.reviewing {
		return errors.New("post-game review is running")
	}
	prompt := startPrompt(m)
	if r.sessionID != "" {
		prompt = resumePrompt(m)
	}
	return l.spawnLocked(m, r, prompt, r.sessionID, false)
}

// restartReviewLocked resumes m's session with the review prompt after game over (AGT-005). It
// refuses while a process or the automatic review runs, after Stop, without a session id, and once
// submit_lessons has saved this match's lessons.
func (l *Launcher) restartReviewLocked(m *match.Match) error {
	r := l.runs[m.ID]
	switch {
	case r == nil:
		return errors.New("game is over")
	case r.stopped:
		return errors.New("agent was stopped")
	case r.cmd != nil || r.reviewing || !r.reviewEnd:
		// !reviewEnd: game over but the automatic review has not taken l.mu yet; spawning here
		// would make it wait for this process as the play process and spawn a second review.
		return errors.New("post-game review is running")
	case m.LessonsSaved():
		return errors.New("lessons already saved")
	case r.sessionID == "":
		return errors.New("no session to review")
	}
	r.reviewing = true
	if err := l.spawnLocked(m, r, l.reviewPrompt(m), r.sessionID, true); err != nil {
		r.reviewing = false
		return err
	}
	return nil
}

// Stop kills m's agent process (play or review), waits (bounded) for it to be reaped,
// and marks the run stopped so no review or restart follows (ruling R15). Stopping a
// match with no agent is not an error.
func (l *Launcher) Stop(m *match.Match) error {
	l.mu.Lock()
	r := l.runs[m.ID]
	if r == nil {
		l.mu.Unlock()
		return nil
	}
	r.stopped = true
	var done chan struct{}
	if r.cmd != nil {
		if r.cmd.Process != nil {
			r.tree.Kill()
		}
		done = r.done
	}
	l.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			return errors.New("agent process did not exit after kill")
		}
	}
	return nil
}

// Busy reports whether m's agent still has work in flight: a running process, or a
// finished game whose post-game review has not ended yet.
func (l *Launcher) Busy(m *match.Match) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	r := l.runs[m.ID]
	if r == nil {
		return false
	}
	if r.cmd != nil || r.reviewing {
		return true
	}
	if r.stopped || r.reviewEnd || l.closed {
		return false
	}
	v, _ := m.View(m.Agent)
	return v.Over
}

// Close kills every running agent process and waits (bounded) for them to be reaped.
// Start and Restart fail afterwards.
func (l *Launcher) Close() {
	l.mu.Lock()
	l.closed = true
	var waits []chan struct{}
	for _, r := range l.runs {
		if r.cmd != nil && r.cmd.Process != nil {
			r.tree.Kill()
			waits = append(waits, r.done)
		}
	}
	l.mu.Unlock()
	timeout := time.After(10 * time.Second)
	for _, w := range waits {
		select {
		case <-w:
		case <-timeout:
			return
		}
	}
}

// spawnLocked starts the CLI for r and a goroutine that streams its stdout. l.mu held.
func (l *Launcher) spawnLocked(m *match.Match, r *run, prompt, resume string, review bool) error {
	cmd := exec.Command(l.cfg.ClaudeBin, BuildArgs(l.cfg, prompt, resume)...)
	cmd.Dir = r.workdir
	cmd.Env = append(os.Environ(),
		"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1", // keep ~/.claude/CLAUDE.md out; rules come via --append-system-prompt-file
		"MCP_TOOL_TIMEOUT="+strconv.Itoa(mcpToolTimeoutMS),
	)
	// cmd.Stdin stays nil: the child reads from the null device (no 3s stdin wait).
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	tail := &tailBuffer{max: stderrTailBytes}
	cmd.Stderr = tail
	streamLog, err := os.OpenFile(filepath.Join(m.RunDir, "agent-stream.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	// After a kill, stop waiting on stdout a surviving grandchild may still hold (AGT-004).
	cmd.WaitDelay = 2 * time.Second
	tree, err := proctree.Start(cmd)
	if err != nil {
		streamLog.Close()
		return fmt.Errorf("start %s: %w", l.cfg.ClaudeBin, err)
	}
	r.cmd = cmd
	r.tree = tree
	r.done = make(chan struct{})
	m.PublishAgent("agent_status", Status{State: "running"})
	go l.pump(m, r, cmd, tree, stdout, streamLog, tail, review)
	return nil
}

// pump copies stdout lines to agent-stream.jsonl and the UI, then reaps the process
// and publishes the final agent_status.
func (l *Launcher) pump(m *match.Match, r *run, cmd *exec.Cmd, tree *proctree.Tree, stdout io.Reader, streamLog *os.File, tail *tailBuffer, review bool) {
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		streamLog.Write(append(append([]byte(nil), line...), '\n'))
		items, err := ParseLine(line)
		if err != nil {
			log.Printf("agent %s: unparsable stream line: %v", m.ID, err)
			continue
		}
		for _, it := range items {
			if it.SessionID != "" {
				l.mu.Lock()
				r.sessionID = it.SessionID
				l.mu.Unlock()
			}
			// The raw line is already in agent-stream.jsonl; the panel gets the agent's hidden
			// card names masked (AGT-010), re-masked once a name is public (AGT-013).
			// A set: play's card stays masked even where a copy is public (AGT-014).
			m.PublishAgentMasked(func(mask func(string) string) any { return maskItem(it, mask) }, setCardOf(it)...)
		}
	}
	if err := sc.Err(); err != nil {
		log.Printf("agent %s: reading stream: %v", m.ID, err)
		io.Copy(io.Discard, stdout) // keep draining so the child is not blocked on a full pipe
	}
	waitErr := cmd.Wait()
	tree.Close()
	streamLog.Close()
	code := 0
	if waitErr != nil {
		code = -1
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			code = ee.ExitCode()
		}
	}
	// Publish before releasing l.mu so a stale "stopped" cannot arrive after the
	// "running" of a Restart that slips in once r.cmd is nil. Lock order l.mu -> m.mu.
	l.mu.Lock()
	defer l.mu.Unlock()
	v, _ := m.View(m.Agent)
	r.cmd = nil
	r.tree = nil
	if review {
		r.reviewing = false
		r.reviewEnd = true
	}
	close(r.done)
	state, stderr := statusState(code, v.Over), tail.String()
	if review && !m.LessonsSaved() {
		// AGT-005: no lessons saved, so the panel offers Restart, which re-runs the review.
		state = "stopped"
		stderr += "review ended without submit_lessons: lessons not saved"
	}
	m.PublishAgent("agent_status", Status{State: state, ExitCode: code, StderrTail: stderr})
}

// reviewPrompt builds the post-game review prompt from the final view.
func (l *Launcher) reviewPrompt(m *match.Match) string {
	pv, _ := m.View(m.Agent)
	v := engine.StripPrinting(pv)
	outcome := "lost"
	if v.Winner != nil && *v.Winner == m.Agent {
		outcome = "won"
	}
	reason := "unknown"
	for _, e := range match.StripPrintingEntries(m.History(m.Agent, 0)) {
		if e.Type == engine.EvGameOver && e.Detail != "" {
			reason = e.Detail
		}
	}
	ls, _ := matchLessons(l.cfg.AgentDir, m.LessonScopes())
	var b strings.Builder
	fmt.Fprintf(&b, "The game is over, you %s (%s). Call get_history and draw lessons from it. Your lessons are kept in separate files; this game used the ones below, each line numbered. "+
		"Then call submit_lessons ONCE with one field per file: each field is a LIST OF LINE EDITS to that file, in English. "+
		"{op: add, text, line: insert after that line, 0 = at the end} adds a lesson; {op: replace, line, old, text} rewrites one line (to correct it, add this game's evidence or compress it); "+
		"{op: delete, line, old, why} removes a lesson that no longer holds, and why is required. old is the first words (3 or more) of that line exactly as shown, and a mismatch is refused: line is the number before |, not a lesson's own number (line 40 may read 35.). Every line you do not name stays word for word, so do NOT re-add or rewrite lessons that still hold. "+
		"Line numbers are the ones shown below, before any edit. "+
		"Put points about playing your own deck in `as_deck`, points about the opponent's faction in `vs_faction`, and rules, action syntax and habits that hold for every game in `general`. "+
		"`general` is no game diary: never add a line about one game, one deck or one faction there; fold a general point into the numbered lesson it belongs to. "+
		"In every file prefer extending a numbered lesson over a new per-game line, and when space runs short, merge per-game lines into lessons before deleting any lesson. "+
		"Leave a field empty to keep that file unchanged. Compress (replace with a shorter line) or delete only when a file would run over its cap; the reply to a call over the cap says by how many words. If a call is refused, nothing in it was saved: resend it fixed, with every field. Never drop a field to get the others saved.", outcome, reason)
	for _, s := range ls {
		text := match.NumberLessonLines(s.Text)
		if text == "" {
			text = "(none yet)"
		}
		fmt.Fprintf(&b, "\n\n`%s` (%s, %d of at most %d words):\n%s", s.Field, s.Heading, len(strings.Fields(s.Text)), s.Cap, text)
	}
	return b.String()
}

// review runs after the game ends: it waits for the play process to exit (killing it
// after reviewWait), then resumes the session with the review prompt.
func (l *Launcher) review(m *match.Match) {
	// The game log (AGT-020) records every finished match, reviewed or not.
	if err := (ScopedLessons{Dir: l.cfg.AgentDir}).AppendGame(m.ID, gameLine(m)); err != nil {
		log.Printf("agent: game log for %s: %v", m.ID, err)
	}
	l.mu.Lock()
	r := l.runs[m.ID]
	if l.closed || r == nil || r.stopped {
		if r != nil {
			r.reviewEnd = true
		}
		l.mu.Unlock()
		return
	}
	r.reviewing = true
	var done chan struct{}
	if r.cmd != nil {
		done = r.done
	}
	l.mu.Unlock()

	if done != nil {
		select {
		case <-done:
		case <-time.After(l.reviewWait):
			l.mu.Lock()
			if r.cmd != nil && r.cmd.Process != nil {
				r.tree.Kill()
			}
			l.mu.Unlock()
			<-done
		}
	}

	prompt := l.reviewPrompt(m)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || r.stopped {
		r.reviewing = false
		r.reviewEnd = true
		return
	}
	if r.sessionID == "" {
		r.reviewing = false
		r.reviewEnd = true
		m.PublishAgent("agent_status", Status{State: "done", StderrTail: "no session to review"})
		return
	}
	if err := l.spawnLocked(m, r, prompt, r.sessionID, true); err != nil {
		r.reviewing = false
		r.reviewEnd = true
		log.Printf("agent %s: review: %v", m.ID, err)
		m.PublishAgent("agent_status", Status{State: "stopped", ExitCode: -1, StderrTail: err.Error()})
	}
}

// tailBuffer keeps the last max bytes written to it.
type tailBuffer struct {
	mu  sync.Mutex
	max int
	b   []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = append([]byte(nil), t.b[len(t.b)-t.max:]...)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}

// gameLine is the match's line in the game log (AGT-020): "<id>: as <agent deck> vs <human deck>
// (<human faction>) - won|lost|draw, turn N, <reason>", from the agent seat's final view.
func gameLine(m *match.Match) string {
	v, _ := m.View(m.Agent)
	outcome := "draw"
	if v.Winner != nil {
		outcome = "lost"
		if *v.Winner == m.Agent {
			outcome = "won"
		}
	}
	reason := "unknown"
	for _, e := range m.History(m.Agent, 0) {
		if e.Type == engine.EvGameOver && e.Detail != "" {
			reason = e.Detail
		}
	}
	sc := m.LessonScopes()
	orUnknown := func(s string) string {
		if s == "" {
			return "unknown"
		}
		return s
	}
	return fmt.Sprintf("%s: as %s vs %s (%s) - %s, turn %d, %s", m.ID, orUnknown(sc.AsDeck), orUnknown(sc.VsDeck),
		match.FactionLabel(orUnknown(sc.VsFaction)), outcome, v.Turn, strings.NewReplacer("\r", " ", "\n", " ").Replace(reason))
}
