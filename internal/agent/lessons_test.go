package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/engine/enginetest"
	"github.com/vukyn/card-fight/internal/match"
)

func TestLessonsWriteBacksUp(t *testing.T) {
	dir := t.TempDir()
	fl := FileLessons{Dir: dir}
	if err := fl.Write("m0", "first"); err != nil { // no old file: no backup, no error
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lessons.md"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fl.Write("m1", "new"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "lessons.md"))
	if err != nil || string(got) != "new" {
		t.Fatalf("lessons.md = %q, %v", got, err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "lessons.history", "m1.md"))
	if err != nil || string(bak) != "old" {
		t.Fatalf("backup = %q, %v", bak, err)
	}
	if s, err := fl.Read(); err != nil || s != "new" {
		t.Fatalf("Read = %q, %v", s, err)
	}
}

// A second submit_lessons in the same match must keep the pre-match backup.
func TestLessonsSecondWriteKeepsFirstBackup(t *testing.T) {
	dir := t.TempDir()
	fl := FileLessons{Dir: dir}
	if err := os.WriteFile(filepath.Join(dir, "lessons.md"), []byte("pre-match"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := fl.Write("m1", "v1"); err != nil {
		t.Fatal(err)
	}
	if err := fl.Write("m1", "v2"); err != nil {
		t.Fatal(err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "lessons.history", "m1.md"))
	if err != nil || string(bak) != "pre-match" {
		t.Fatalf("backup = %q, %v", bak, err)
	}
	if s, _ := fl.Read(); s != "v2" {
		t.Fatalf("lessons = %q", s)
	}
}

func TestLessonsRejectsBadMatchID(t *testing.T) {
	dir := t.TempDir()
	fl := FileLessons{Dir: dir}
	for _, id := range []string{"", "..", ".", "../x", "a/b", `a\b`, "/abs"} {
		if err := fl.Write(id, "text"); err == nil {
			t.Errorf("Write(%q) accepted", id)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "lessons.md")); err == nil {
		t.Error("lessons.md written despite bad match id")
	}
}

func TestLessonsReadMissing(t *testing.T) {
	s, err := FileLessons{Dir: t.TempDir()}.Read()
	if err != nil || s != "" {
		t.Fatalf("Read = %q, %v", s, err)
	}
}

func newShortMatch(t *testing.T, id string) *match.Match {
	t.Helper()
	rules := engine.Ruleset{StartHP: 1, StartHand: 1, MaxField: 3, DeckSize: 5}
	deck := testDeck()[:5]
	g, err := engine.New(rules, [2][]engine.Card{deck, deck}, 1)
	if err != nil {
		t.Fatal(err)
	}
	enginetest.Start(t, g)
	m, err := match.New(id, g, 0, filepath.Join(t.TempDir(), "runs", id))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return m
}

// playToEnd ends turns until the deck runs out.
func playToEnd(t *testing.T, m *match.Match) {
	t.Helper()
	for i := 0; i < 50; i++ {
		v, _ := m.View(m.Agent)
		if v.Over {
			return
		}
		if _, err := m.Play(v.Current, "end_turn", "test"); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("game did not end")
}

func waitRuns(t *testing.T, path string, n int) []argsRun {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			if runs := readArgsLog(t, path); len(runs) >= n {
				return runs
			}
		}
	}
	t.Fatalf("fewer than %d runs", n)
	return nil
}

func TestReviewSpawnedOnGameOver(t *testing.T) {
	l, argsLog := newTestLauncher(t)
	m := newShortMatch(t, "m-review")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)  // play process exits by itself (game still on)
	m.MarkLessonsSaved() // what the review's submit_lessons does; the fake cannot call MCP
	playToEnd(t, m)
	st := c.waitStopped(t, 2)
	if st.State != "done" || st.ExitCode != 0 {
		t.Fatalf("review status = %+v", st)
	}
	runs := readArgsLog(t, argsLog)
	if len(runs) != 2 {
		t.Fatalf("runs = %d", len(runs))
	}
	i := slices.Index(runs[1].Args, "--resume")
	if i < 0 || runs[1].Args[i+1] != "sess-fake" {
		t.Fatalf("review args = %q", runs[1].Args)
	}
	k := slices.Index(runs[1].Args, "-p")
	p := runs[1].Args[k+1]
	for _, s := range []string{"submit_lessons", "get_history", "LESSON-MARK", "deck_out"} {
		if !strings.Contains(p, s) {
			t.Errorf("prompt missing %q: %s", s, p)
		}
	}
	if !strings.Contains(p, "thắng") && !strings.Contains(p, "thua") {
		t.Errorf("prompt has no outcome: %s", p)
	}
}

// AGT-005: a review that ends without saving lessons reports stopped, and Restart re-runs the
// review (resume + review prompt) until the lessons are saved.
func TestRestartAfterGameOverRerunsReview(t *testing.T) {
	l, argsLog := newTestLauncher(t)
	m := newShortMatch(t, "m-rerun")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	playToEnd(t, m)
	st := c.waitStopped(t, 2)
	if st.State != "stopped" || !strings.Contains(st.StderrTail, "lessons") {
		t.Fatalf("review without lessons: %+v, want stopped naming the lessons", st)
	}
	if err := l.Restart(m); err != nil {
		t.Fatalf("Restart after a lessons-less review: %v", err)
	}
	if st := c.waitStopped(t, 3); st.State != "stopped" {
		t.Fatalf("second review without lessons: %+v", st)
	}
	runs := readArgsLog(t, argsLog)
	if len(runs) != 3 {
		t.Fatalf("runs = %d, want 3", len(runs))
	}
	i := slices.Index(runs[2].Args, "--resume")
	k := slices.Index(runs[2].Args, "-p")
	if i < 0 || runs[2].Args[i+1] != "sess-fake" || k < 0 || !strings.Contains(runs[2].Args[k+1], "submit_lessons") {
		t.Fatalf("restart must resume with the review prompt: %q", runs[2].Args)
	}
	m.MarkLessonsSaved() // a later review saved them (TestReviewSpawnedOnGameOver: then "done")
	if err := l.Restart(m); err == nil {
		t.Fatal("Restart once the lessons are saved should fail")
	}
}

// Restart in the window between game over and the automatic review taking l.mu must not spawn a
// review of its own: review() would then wait for it as the play process and spawn a second one.
func TestRestartBeforeAutomaticReviewRefused(t *testing.T) {
	l, argsLog := newTestLauncher(t)
	m := newShortMatch(t, "m-window")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1) // agent stopped mid-game (the panel shows Restart)
	l.mu.Lock()
	playToEnd(t, m) // the review goroutine starts and blocks on l.mu
	err := l.restartReviewLocked(m)
	l.mu.Unlock()
	if err == nil {
		t.Fatal("Restart before the automatic review ran must be refused")
	}
	c.waitStopped(t, 2) // the automatic review
	time.Sleep(300 * time.Millisecond)
	if runs := readArgsLog(t, argsLog); len(runs) != 2 {
		t.Fatalf("runs = %d, want 2 (play + one review)", len(runs))
	}
}

func TestRestartAfterGameOverWithoutSessionRefused(t *testing.T) {
	t.Setenv("FAKECLAUDE_SESSION", "none")
	l, _ := newTestLauncher(t)
	m := newShortMatch(t, "m-nosess2")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	playToEnd(t, m)
	c.waitStopped(t, 2)
	if err := l.Restart(m); err == nil {
		t.Fatal("Restart after game over without a session should fail")
	}
}

func TestReviewSkippedWithoutSession(t *testing.T) {
	t.Setenv("FAKECLAUDE_SESSION", "none")
	l, argsLog := newTestLauncher(t)
	m := newShortMatch(t, "m-nosess")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	playToEnd(t, m)
	st := c.waitStopped(t, 2)
	if st.State != "done" || st.StderrTail != "no session to review" {
		t.Fatalf("status = %+v", st)
	}
	if runs := readArgsLog(t, argsLog); len(runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(runs))
	}
}

func TestReviewKillsSlowPlayerAndBlocksRestart(t *testing.T) {
	t.Setenv("FAKECLAUDE_SLEEP_MS", "20000")
	l, argsLog := newTestLauncher(t)
	l.reviewWait = 200 * time.Millisecond
	m := newShortMatch(t, "m-slow")
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	waitRuns(t, argsLog, 1)
	playToEnd(t, m)
	c.waitStopped(t, 1) // play process killed after reviewWait
	runs := waitRuns(t, argsLog, 2)
	if !slices.Contains(runs[1].Args, "--resume") {
		t.Fatalf("review args = %q", runs[1].Args)
	}
	if err := l.Restart(m); err == nil {
		t.Fatal("Restart during review should fail")
	}
}
