package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/match"
)

var fakeClaude string // path of the fakeclaude binary built in TestMain

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakeclaude")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakeClaude = filepath.Join(dir, "fakeclaude")
	if runtime.GOOS == "windows" {
		fakeClaude += ".exe"
	}
	out, err := exec.Command("go", "build", "-o", fakeClaude, "./testdata/fakeclaude").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build fakeclaude: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type agentStatus struct {
	State      string `json:"state"`
	ExitCode   int    `json:"exit_code"`
	StderrTail string `json:"stderr_tail"`
}

// collector gathers agent updates from a match subscription.
type collector struct {
	ch     <-chan match.Update
	items  []StreamItem
	states []agentStatus
}

func subscribe(t *testing.T, m *match.Match) *collector {
	ch, cancel, _ := m.Subscribe()
	t.Cleanup(cancel)
	return &collector{ch: ch}
}

// waitStopped consumes updates until the n-th non-running agent_status arrives.
func (c *collector) waitStopped(t *testing.T, n int) agentStatus {
	t.Helper()
	deadline := time.After(15 * time.Second)
	seen := 0
	for _, s := range c.states {
		if s.State != "running" {
			seen++
		}
	}
	for {
		select {
		case u, ok := <-c.ch:
			if !ok {
				t.Fatal("subscription closed")
			}
			switch u.Kind {
			case "agent":
				var it StreamItem
				json.Unmarshal(u.Agent, &it)
				c.items = append(c.items, it)
			case "agent_status":
				var s agentStatus
				if err := json.Unmarshal(u.Agent, &s); err != nil {
					t.Fatal(err)
				}
				c.states = append(c.states, s)
				if s.State != "running" {
					seen++
					if seen == n {
						return s
					}
				}
			}
		case <-deadline:
			t.Fatalf("timed out waiting for stop #%d; states=%+v", n, c.states)
		}
	}
}

// argsRun is one fakeclaude invocation as recorded in the args log.
type argsRun struct {
	Args       []string `json:"args"`
	Cwd        string   `json:"cwd"`
	DisableMDs string   `json:"disable_mds"`
}

func readArgsLog(t *testing.T, path string) []argsRun {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []argsRun
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r argsRun
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func newTestLauncher(t *testing.T) (*Launcher, string) {
	t.Helper()
	argsLog := filepath.Join(t.TempDir(), "args.jsonl")
	t.Setenv("FAKECLAUDE_ARGS", argsLog)
	l := NewLauncher(Config{ClaudeBin: fakeClaude, Model: "sonnet", Effort: "high", AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:1"})
	t.Cleanup(l.Close)
	return l, argsLog
}

// TestPumpMasksHiddenCardsKeepsRawLog (AGT-010): the agent's text naming a card in its hand
// reaches the panel masked, while agent-stream.jsonl keeps the raw line.
func TestPumpMasksHiddenCardsKeepsRawLog(t *testing.T) {
	m := newTestMatch(t, "m-mask")
	v, _ := m.View(m.Agent)
	name := v.Me.Hand[0].Name
	t.Setenv("FAKECLAUDE_TEXT", "giữ "+name+" cho sau")
	l, _ := newTestLauncher(t)
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	var got string
	for _, it := range c.items {
		if it.Kind == "text" {
			got = it.Text
		}
	}
	if got != "giữ "+match.HiddenMark+" cho sau" {
		t.Fatalf("panel text %q, want the hand card masked", got)
	}
	raw, err := os.ReadFile(filepath.Join(m.RunDir, "agent-stream.jsonl"))
	if err != nil || !strings.Contains(string(raw), name) {
		t.Fatalf("agent-stream.jsonl lost the raw text: %q, %v", raw, err)
	}
}

func TestLauncherReportsStop(t *testing.T) {
	t.Setenv("FAKECLAUDE_EXIT", "3")
	t.Setenv("FAKECLAUDE_SESSION", "sess-1")
	l, argsLog := newTestLauncher(t)
	m := newTestMatch(t, "m-stop")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	st := c.waitStopped(t, 1)
	if st.State != "stopped" || st.ExitCode != 3 {
		t.Fatalf("status = %+v", st)
	}
	if !strings.Contains(st.StderrTail, "fake stderr line") {
		t.Errorf("stderr_tail = %q", st.StderrTail)
	}
	if len(c.states) < 2 || c.states[0].State != "running" {
		t.Errorf("want running first: %+v", c.states)
	}
	var sawInit, sawText bool
	for _, it := range c.items {
		sawInit = sawInit || (it.Kind == "init" && it.SessionID == "sess-1")
		sawText = sawText || (it.Kind == "text" && it.Text == "xin chào")
	}
	if !sawInit || !sawText {
		t.Errorf("items = %+v", c.items)
	}
	raw, err := os.ReadFile(filepath.Join(m.RunDir, "agent-stream.jsonl"))
	if err != nil || strings.Count(string(raw), "\n") != 2 {
		t.Errorf("agent-stream.jsonl = %q, %v", raw, err)
	}
	runs := readArgsLog(t, argsLog)
	if len(runs) != 1 {
		t.Fatalf("runs = %+v", runs)
	}
	if runs[0].DisableMDs != "1" {
		t.Errorf("CLAUDE_CODE_DISABLE_CLAUDE_MDS = %q", runs[0].DisableMDs)
	}
	// Resolve symlinks on both sides: on macOS the temp dir sits under /var, a
	// symlink to /private/var, and the child reports the resolved path.
	want := filepath.Join(m.RunDir, "agent")
	if r, err := filepath.EvalSymlinks(want); err == nil {
		want = r
	}
	got := runs[0].Cwd
	if r, err := filepath.EvalSymlinks(got); err == nil {
		got = r
	}
	if !strings.EqualFold(filepath.Clean(got), filepath.Clean(want)) {
		t.Errorf("cwd = %q, want %q", runs[0].Cwd, want)
	}
	i := slices.Index(runs[0].Args, "--tools")
	if i < 0 || runs[0].Args[i+1] != "" {
		t.Errorf("empty --tools arg lost on the command line: %q", runs[0].Args)
	}
	j := slices.Index(runs[0].Args, "--settings")
	if j < 0 || runs[0].Args[j+1] != `{"alwaysThinkingEnabled":true}` {
		t.Errorf("--settings JSON mangled: %q", runs[0].Args)
	}
	k := slices.Index(runs[0].Args, "-p")
	if k < 0 || !strings.HasPrefix(runs[0].Args[k+1], "Bạn là người chơi 1.") {
		t.Errorf("prompt: %q", runs[0].Args)
	}
}

func TestLauncherRestartUsesResume(t *testing.T) {
	t.Setenv("FAKECLAUDE_EXIT", "3")
	t.Setenv("FAKECLAUDE_SESSION", "sess-42")
	l, argsLog := newTestLauncher(t)
	m := newTestMatch(t, "m-resume")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	if err := l.Restart(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 2)
	runs := readArgsLog(t, argsLog)
	if len(runs) != 2 {
		t.Fatalf("runs = %d", len(runs))
	}
	if slices.Contains(runs[0].Args, "--resume") {
		t.Errorf("first run must not resume: %q", runs[0].Args)
	}
	i := slices.Index(runs[1].Args, "--resume")
	if i < 0 || runs[1].Args[i+1] != "sess-42" {
		t.Errorf("restart args = %q", runs[1].Args)
	}
}

func TestLauncherRestartWithoutSessionStartsFresh(t *testing.T) {
	t.Setenv("FAKECLAUDE_EXIT", "1")
	t.Setenv("FAKECLAUDE_SESSION", "none")
	l, argsLog := newTestLauncher(t)
	m := newTestMatch(t, "m-fresh")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	if err := l.Restart(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 2)
	runs := readArgsLog(t, argsLog)
	if len(runs) != 2 || slices.Contains(runs[1].Args, "--resume") {
		t.Errorf("want fresh restart: %+v", runs)
	}
}

// waitSession polls until the launcher has captured a session id for m.
func waitSession(t *testing.T, l *Launcher, m *match.Match) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		l.mu.Lock()
		r := l.runs[m.ID]
		sid := ""
		if r != nil {
			sid = r.sessionID
		}
		l.mu.Unlock()
		if sid != "" {
			return
		}
	}
	t.Fatal("no session id captured")
}

// Ruling R14: Restart on a running agent kills it and resumes the session.
func TestLauncherRestartWhileRunningKillsAndResumes(t *testing.T) {
	t.Setenv("FAKECLAUDE_SLEEP_MS", "20000")
	t.Setenv("FAKECLAUDE_SESSION", "sess-live")
	l, argsLog := newTestLauncher(t)
	m := newTestMatch(t, "m-busy")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	if err := l.Start(m); err == nil {
		t.Fatal("second Start while running should fail")
	}
	waitSession(t, l, m)
	start := time.Now()
	if err := l.Restart(m); err != nil {
		t.Fatalf("Restart while running: %v", err)
	}
	if time.Since(start) > 10*time.Second {
		t.Errorf("Restart did not kill the child promptly")
	}
	st := c.waitStopped(t, 1) // the killed first process
	if st.State != "stopped" {
		t.Errorf("status of killed process = %+v", st)
	}
	runs := waitRuns(t, argsLog, 2) // the new child records its args asynchronously
	if len(runs) != 2 {
		t.Fatalf("runs = %d, want 2", len(runs))
	}
	i := slices.Index(runs[1].Args, "--resume")
	if i < 0 || runs[1].Args[i+1] != "sess-live" {
		t.Errorf("restart args = %q", runs[1].Args)
	}
	l.Close() // kills the second child
	c.waitStopped(t, 2)
	if err := l.Start(newTestMatch(t, "m-after-close")); err == nil {
		t.Error("Start after Close should fail")
	}
}

// Ruling R15: Stop kills a running agent; no review, no restart afterwards.
func TestLauncherStopKillsWithoutReview(t *testing.T) {
	t.Setenv("FAKECLAUDE_SLEEP_MS", "20000")
	l, argsLog := newTestLauncher(t)
	m := newShortMatch(t, "m-stopme")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	waitRuns(t, argsLog, 1)
	if !l.Busy(m) {
		t.Fatal("Busy = false while running")
	}
	start := time.Now()
	if err := l.Stop(m); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 10*time.Second {
		t.Errorf("Stop did not kill the child promptly")
	}
	if st := c.waitStopped(t, 1); st.State != "stopped" {
		t.Errorf("status = %+v", st)
	}
	if l.Busy(m) {
		t.Error("Busy = true after Stop")
	}
	playToEnd(t, m) // game over after Stop must not spawn a review
	time.Sleep(300 * time.Millisecond)
	if runs := readArgsLog(t, argsLog); len(runs) != 1 {
		t.Fatalf("runs = %d, want 1 (no review after Stop)", len(runs))
	}
	if err := l.Restart(m); err == nil {
		t.Error("Restart after Stop should fail")
	}
	if err := l.Stop(m); err != nil {
		t.Errorf("second Stop: %v", err)
	}
	if err := l.Stop(newTestMatch(t, "m-unknown")); err != nil {
		t.Errorf("Stop of unknown match: %v", err)
	}
}

// Busy stays true from game over until the post-game review has finished.
func TestLauncherBusyDuringReview(t *testing.T) {
	l, argsLog := newTestLauncher(t)
	m := newShortMatch(t, "m-busyreview")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	if l.Busy(m) {
		t.Fatal("Busy after play process exited, game still on")
	}
	t.Setenv("FAKECLAUDE_SLEEP_MS", "20000") // the review process lingers
	playToEnd(t, m)
	if !l.Busy(m) {
		t.Fatal("Busy = false right after game over (review pending)")
	}
	waitRuns(t, argsLog, 2)
	if !l.Busy(m) {
		t.Fatal("Busy = false while review runs")
	}
	if err := l.Stop(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 2)
	if l.Busy(m) {
		t.Fatal("Busy after Stop of review")
	}
}

func TestStatusState(t *testing.T) {
	cases := []struct {
		code int
		over bool
		want string
	}{{0, true, "done"}, {0, false, "stopped"}, {3, true, "stopped"}, {-1, false, "stopped"}}
	for _, c := range cases {
		if got := statusState(c.code, c.over); got != c.want {
			t.Errorf("statusState(%d,%v) = %q, want %q", c.code, c.over, got, c.want)
		}
	}
}
