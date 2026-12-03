package mcpserver

import (
	"fmt"
	"strings"
	"testing"
)

// AGT-020: search_lessons lists the lesson files, returns one by name, or the matching lines, in
// play as well as after game over.
func lessonsFixture() map[string]string {
	return map[string]string{
		"general":     "1. Gust removes a set trap.\n2. Count auras before an all-in.",
		"as-knight":   "1. Pay Dark Knight in Main 1.",
		"vs-dragon":   "1. Kill the Egg early; GUST the Sanctuary.",
		"vs-lac_hong": "1. Promise destroys the killer.",
		"games":       "m1: as knight vs dragon (Dragon) - won, turn 9, hp_zero",
	}
}

func TestSearchLessonsListsFiles(t *testing.T) {
	_, cs, l := setup(t, true)
	l.files = lessonsFixture()
	txt, isErr := call(t, cs, "search_lessons", map[string]any{})
	if isErr {
		t.Fatal(txt)
	}
	want := []string{"general (12 words)", "as-knight (7 words)", "vs-dragon (8 words)", "vs-lac_hong (5 words)", "games (11 words)"}
	last := -1
	for _, w := range want {
		i := strings.Index(txt, w)
		if i < 0 || i < last {
			t.Fatalf("listing %q: %q missing or out of order", txt, w)
		}
		last = i
	}
}

func TestSearchLessonsReturnsAFile(t *testing.T) {
	_, cs, l := setup(t, true)
	l.files = lessonsFixture()
	txt, isErr := call(t, cs, "search_lessons", map[string]any{"query": "vs-lac_hong"})
	if isErr || !strings.Contains(txt, "Promise destroys the killer.") || strings.Contains(txt, "Gust") {
		t.Fatalf("isErr=%v txt=%q", isErr, txt)
	}
}

func TestSearchLessonsMatchesLines(t *testing.T) {
	_, cs, l := setup(t, true)
	l.files = lessonsFixture()
	txt, isErr := call(t, cs, "search_lessons", map[string]any{"query": "gust"})
	if isErr {
		t.Fatal(txt)
	}
	a := strings.Index(txt, "[general] 1. Gust removes a set trap.")
	b := strings.Index(txt, "[vs-dragon] 1. Kill the Egg early; GUST the Sanctuary.")
	if a < 0 || b < 0 || b < a || strings.Contains(txt, "auras") || strings.Contains(txt, "Promise") {
		t.Fatalf("matches %q", txt)
	}
	if txt, _ := call(t, cs, "search_lessons", map[string]any{"query": "dragon (Dragon)"}); !strings.Contains(txt, "[games] m1: as knight vs dragon") {
		t.Fatalf("the game log is searched too: %q", txt)
	}
	if txt, _ := call(t, cs, "search_lessons", map[string]any{"query": "zzz"}); !strings.Contains(txt, "no lesson") {
		t.Fatalf("no match: %q", txt)
	}
}

func TestSearchLessonsCapped(t *testing.T) {
	_, cs, l := setup(t, true)
	var b strings.Builder
	for i := range 100 {
		fmt.Fprintf(&b, "%d. tribulation lesson\n", i)
	}
	l.files = map[string]string{"general": b.String()}
	txt, isErr := call(t, cs, "search_lessons", map[string]any{"query": "tribulation"})
	if isErr {
		t.Fatal(txt)
	}
	if n := strings.Count(txt, "[general]"); n != maxSearchLines {
		t.Fatalf("%d lines, want %d", n, maxSearchLines)
	}
	if !strings.Contains(txt, "more") {
		t.Fatalf("no note that the list was cut: %q", txt[len(txt)-80:])
	}
	long := strings.Repeat("x", 20<<10)
	l.files = map[string]string{"general": long}
	if txt, _ := call(t, cs, "search_lessons", map[string]any{"query": "general"}); len(txt) > maxSearchBytes+200 {
		t.Fatalf("a whole file is capped too: %d bytes", len(txt))
	}
}
