package match

import (
	"fmt"
	"strings"
)

// LessonLines splits a lesson file into the lines submit_lessons edits address by number
// (AGT-024), counted from 1; an empty file has none. The review prompt numbers them with
// NumberLessonLines, so the prompt and the tool agree on every number.
func LessonLines(text string) []string {
	text = strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// NumberLessonLines renders a lesson file as "<n>| <line>" lines, the numbers LessonLines gives.
func NumberLessonLines(text string) string {
	var b strings.Builder
	for i, l := range LessonLines(text) {
		fmt.Fprintf(&b, "%d| %s\n", i+1, l)
	}
	return strings.TrimRight(b.String(), "\n")
}
