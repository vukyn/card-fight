package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isVietnameseLetter reports a letter English text never uses: ă â đ ê ô ơ ư (either case) and
// every vowel carrying a Vietnamese tone mark (grave, acute, hook above, tilde, dot below).
func isVietnameseLetter(r rune) bool {
	if strings.ContainsRune("ăâđêôơưĂÂĐÊÔƠƯàáãèéìíòóõùúýÀÁÃÈÉÌÍÒÓÕÙÚÝĩũĨŨ", r) {
		return true
	}
	// Latin Extended Additional: the precomposed Vietnamese vowels (ạ ả ấ ... ỹ).
	return r >= 0x1EA0 && r <= 0x1EF9
}

// vietnameseHits returns each line of s that holds a Vietnamese-only letter.
func vietnameseHits(s string) []string {
	var hits []string
	for _, line := range strings.Split(s, "\n") {
		if strings.IndexFunc(line, isVietnameseLetter) >= 0 {
			if len(line) > 160 {
				at := strings.IndexFunc(line, isVietnameseLetter)
				line = line[max(0, at-60):min(len(line), at+60)]
			}
			hits = append(hits, strings.TrimSpace(line))
		}
	}
	return hits
}

// TestPromptIsEnglish (AGT-016): the generated prompt, built with the real strategy and no
// lessons, holds no Vietnamese letter at all.
func TestPromptIsEnglish(t *testing.T) {
	m := newTestMatch(t, "m-english")
	ad := t.TempDir()
	strategy, err := os.ReadFile(filepath.Join("..", "..", "agent", "strategy.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ad, "strategy.md"), strategy, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ad, "lessons.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir, err := PrepareWorkdir(Config{AgentDir: ad, ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, hit := range vietnameseHits(string(md)) {
		t.Errorf("prompt holds Vietnamese: %q", hit)
	}
}

// TestReviewPromptIsEnglish (AGT-016): the start, resume and post-game review prompts are English, and
// the review asks for English lessons.
func TestReviewPromptIsEnglish(t *testing.T) {
	m := newTestMatch(t, "m-review-english")
	l := NewLauncher(Config{AgentDir: t.TempDir()})
	for name, prompt := range map[string]string{"start": startPrompt(m), "resume": resumePrompt(m), "review": l.reviewPrompt(m)} {
		for _, hit := range vietnameseHits(prompt) {
			t.Errorf("%s prompt holds Vietnamese: %q", name, hit)
		}
	}
	if review := l.reviewPrompt(m); !strings.Contains(review, "in English") {
		t.Errorf("review prompt does not ask for English lessons:\n%s", review)
	}
}

// TestPromptLessonsLanguageAndTurnOne (AGT-016): the prompt tells the agent that old lessons may be
// Vietnamese while it writes English, and states the no-`to_battle` rule in one clear sentence.
func TestPromptLessonsLanguageAndTurnOne(t *testing.T) {
	m := newTestMatch(t, "m-lessons-lang")
	dir, err := PrepareWorkdir(Config{AgentDir: testAgentDir(t), ServerURL: "http://127.0.0.1:9999"}, m)
	if err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Lessons written before may be in Vietnamese; read them, but write in English.",
		"**Turn 1 of the game has no `to_battle` (nor does any turn once you have cast Blood Resurrection in it).**",
	} {
		if !strings.Contains(string(md), want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}

// TestReviewPromptKeepsOldLessons (AGT-018): over the cap, the review must compress the old
// lessons, never replace them with this game's notes alone.
func TestReviewPromptKeepsOldLessons(t *testing.T) {
	m := newTestMatch(t, "m-review-keep")
	l := NewLauncher(Config{AgentDir: t.TempDir()})
	review := l.reviewPrompt(m)
	for _, want := range []string{"compress", "weakest", "Never drop all the old lessons"} {
		if !strings.Contains(review, want) {
			t.Errorf("review prompt lacks %q:\n%s", want, review)
		}
	}
}
