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

func writeScope(t *testing.T, dir, scope, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "lessons"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lessons", scope+".md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLessonsWriteBacksUp(t *testing.T) {
	dir := t.TempDir()
	sl := ScopedLessons{Dir: dir}
	if err := sl.Write("m0", "general", "first"); err != nil { // no old file: no backup, no error
		t.Fatal(err)
	}
	writeScope(t, dir, "as-knight", "old")
	if err := sl.Write("m1", "as-knight", "new"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "lessons", "as-knight.md"))
	if err != nil || string(got) != "new" {
		t.Fatalf("as-knight.md = %q, %v", got, err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "lessons.history", "m1-as-knight.md"))
	if err != nil || string(bak) != "old" {
		t.Fatalf("backup = %q, %v", bak, err)
	}
	if s, err := sl.Read("as-knight"); err != nil || s != "new" {
		t.Fatalf("Read = %q, %v", s, err)
	}
	if s, err := sl.Read("general"); err != nil || s != "first" {
		t.Fatalf("Read general = %q, %v", s, err)
	}
}

// A second submit_lessons in the same match must keep the pre-match backup of each scope.
func TestLessonsSecondWriteKeepsFirstBackup(t *testing.T) {
	dir := t.TempDir()
	sl := ScopedLessons{Dir: dir}
	writeScope(t, dir, "general", "pre-match")
	if err := sl.Write("m1", "general", "v1"); err != nil {
		t.Fatal(err)
	}
	if err := sl.Write("m1", "general", "v2"); err != nil {
		t.Fatal(err)
	}
	bak, err := os.ReadFile(filepath.Join(dir, "lessons.history", "m1-general.md"))
	if err != nil || string(bak) != "pre-match" {
		t.Fatalf("backup = %q, %v", bak, err)
	}
	if s, _ := sl.Read("general"); s != "v2" {
		t.Fatalf("lessons = %q", s)
	}
}

func TestLessonsRejectsBadMatchID(t *testing.T) {
	dir := t.TempDir()
	sl := ScopedLessons{Dir: dir}
	for _, id := range []string{"", "..", ".", "../x", "a/b", `a\b`, "/abs"} {
		if err := sl.Write(id, "general", "text"); err == nil {
			t.Errorf("Write(%q) accepted", id)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "lessons", "general.md")); err == nil {
		t.Error("general.md written despite bad match id")
	}
}

// A scope is a file stem the server built from match.LessonScopes; anything else is refused.
func TestLessonsRejectsBadScope(t *testing.T) {
	dir := t.TempDir()
	sl := ScopedLessons{Dir: dir}
	for _, s := range []string{"", "lessons", "as-", "vs-../x", "as-Knight", "general.md", "../general", "vs-a/b"} {
		if err := sl.Write("m1", s, "text"); err == nil {
			t.Errorf("Write scope %q accepted", s)
		}
		if _, err := sl.Read(s); err == nil {
			t.Errorf("Read scope %q accepted", s)
		}
	}
}

// AGT-020: Files lists every lesson file (general, as-*, vs-*, then games) with its word count.
func TestLessonsFilesOrder(t *testing.T) {
	dir := t.TempDir()
	writeScope(t, dir, "vs-dragon", "a b")
	writeScope(t, dir, "general", "one two three")
	writeScope(t, dir, "as-knight", "x")
	writeScope(t, dir, "games", "m1: line")
	writeScope(t, dir, "notes", "ignored, not a lesson file")
	got, err := ScopedLessons{Dir: dir}.Files()
	if err != nil {
		t.Fatal(err)
	}
	want := []LessonFile{
		{Name: "general", Words: 3},
		{Name: "as-knight", Words: 1},
		{Name: "vs-dragon", Words: 2},
		{Name: "games", Words: 2},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Files = %v, want %v", got, want)
	}
	if got, err := (ScopedLessons{Dir: t.TempDir()}).Files(); err != nil || len(got) != 0 {
		t.Fatalf("empty dir: %v %v", got, err)
	}
}

// games.md is read like a scope but never written through Write; AppendGame adds one line per match.
func TestLessonsGamesFile(t *testing.T) {
	dir := t.TempDir()
	sl := ScopedLessons{Dir: dir}
	if err := sl.Write("m1", "games", "x"); err == nil {
		t.Fatal("Write accepted the games file")
	}
	if err := sl.AppendGame("m1", "m1: as knight vs dragon (Dragon) - won, turn 7, hp_zero"); err != nil {
		t.Fatal(err)
	}
	if err := sl.AppendGame("m1", "m1: duplicate"); err != nil {
		t.Fatal(err)
	}
	if err := sl.AppendGame("m2", "m2: as goblin vs forest (Forest) - lost, turn 12, deck_out"); err != nil {
		t.Fatal(err)
	}
	got, err := sl.Read("games")
	if err != nil {
		t.Fatal(err)
	}
	want := "m1: as knight vs dragon (Dragon) - won, turn 7, hp_zero\nm2: as goblin vs forest (Forest) - lost, turn 12, deck_out\n"
	if got != want {
		t.Fatalf("games.md = %q, want %q", got, want)
	}
	for _, bad := range []string{"", "../x", "a/b"} {
		if err := sl.AppendGame(bad, bad+": x"); err == nil {
			t.Errorf("AppendGame(%q) accepted", bad)
		}
	}
	if err := sl.AppendGame("m3", "m3: two\nlines"); err == nil {
		t.Error("a multi-line game entry was accepted")
	}
}

// The repo's lesson files are named as scopes and fit their caps, so the next review can
// rewrite every one of them (AGT-019); the old single file is gone.
func TestShippedLessonsScopes(t *testing.T) {
	dir := filepath.Join("..", "..", "agent", "lessons")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) == 0 {
		t.Fatal("no lesson files")
	}
	for _, e := range ents {
		stem, ok := strings.CutSuffix(e.Name(), ".md")
		if ok && stem == gamesFile {
			continue // the game log (AGT-020): one line per game, no word cap, never in the prompt
		}
		if !ok || !validScope.MatchString(stem) {
			t.Errorf("%s is not a scope file", e.Name())
			continue
		}
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		limit := match.ScopedLessonsWords
		if stem == match.GeneralScope {
			limit = match.GeneralLessonsWords
		}
		if n := len(strings.Fields(string(b))); n > limit {
			t.Errorf("%s: %d words, cap %d", e.Name(), n, limit)
		}
	}
	if _, err := os.Stat(filepath.Join("..", "..", "agent", "lessons.md")); err == nil {
		t.Error("agent/lessons.md still exists; lessons live in agent/lessons/")
	}
}

func TestLessonsReadMissing(t *testing.T) {
	s, err := ScopedLessons{Dir: t.TempDir()}.Read("vs-dragon")
	if err != nil || s != "" {
		t.Fatalf("Read = %q, %v", s, err)
	}
}

func newShortMatch(t *testing.T, id string) *match.Match {
	t.Helper()
	rules := engine.Ruleset{StartHP: 1, StartHand: 1, MaxField: 3, DeckMin: 5, DeckMax: 5}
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
	if !strings.Contains(p, "won") && !strings.Contains(p, "lost") {
		t.Errorf("prompt has no outcome: %s", p)
	}
}

// AGT-019: the review shows each scope's current text with its cap and asks for one call with
// the three fields.
func TestReviewPromptScopes(t *testing.T) {
	l, _ := newTestLauncher(t)
	writeScope(t, l.cfg.AgentDir, "as-knight", "AS-MARK knight lessons")
	writeScope(t, l.cfg.AgentDir, "vs-dragon", "VS-MARK dragon lessons")
	m := newShortMatch(t, "m-review-scopes")
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "dragon"})
	p := l.reviewPrompt(m)
	for _, s := range []string{"submit_lessons", "`general`", "`as_deck`", "`vs_faction`", "1500", "800", "Never drop a field",
		"LESSON-MARK", "AS-MARK", "VS-MARK", "knight", "Dragon",
		// AGT-024: numbered lines, edited one by one; a delete needs a why.
		"1| AS-MARK knight lessons", "1| VS-MARK dragon lessons", "LIST OF LINE EDITS", "op: delete, line, old, why", "stays word for word", "the number before |",
		// general holds no per-game diary; per-game lines are merged before a lesson is deleted.
		"is no game diary", "merge per-game lines into lessons before deleting"} {
		if !strings.Contains(p, s) {
			t.Errorf("review prompt missing %q:\n%s", s, p)
		}
	}
}

// AGT-020: at game over the launcher logs one line for the match in agent/lessons/games.md.
func TestGameOverLogsGameLine(t *testing.T) {
	l, _ := newTestLauncher(t)
	m := newShortMatch(t, "m-gamelog")
	m.SetLessonScopes(match.LessonScopes{AsDeck: "knight", VsFaction: "goblin", VsDeck: "goblins"})
	c := subscribe(t, m)
	if err := l.Start(m); err != nil {
		t.Fatal(err)
	}
	c.waitStopped(t, 1)
	m.MarkLessonsSaved()
	playToEnd(t, m)
	c.waitStopped(t, 2)
	got, err := ScopedLessons{Dir: l.cfg.AgentDir}.Read("games")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 1 {
		t.Fatalf("games.md = %q, want one line", got)
	}
	ln := lines[0]
	if !strings.HasPrefix(ln, "m-gamelog: as knight vs goblins (Goblin) - ") || !strings.Contains(ln, ", turn ") || !strings.HasSuffix(ln, "deck_out") ||
		(!strings.Contains(ln, " won,") && !strings.Contains(ln, " lost,")) {
		t.Fatalf("game line %q", ln)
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
