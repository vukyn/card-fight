package mcpserver

import (
	"fmt"
	"strings"
)

// search_lessons caps (AGT-020): a reply holds at most maxSearchLines matching lines and
// maxSearchBytes of text, so a large lessons directory cannot flood the agent's context.
const (
	maxSearchLines = 40
	maxSearchBytes = 8 << 10
)

type searchLessonsInput struct {
	Query string `json:"query,omitempty" jsonschema:"empty lists your lesson files; a file name (general, as-<deck>, vs-<faction>, games) returns that file; any other text returns the lines containing it, case-insensitive"`
}

// searchLessons answers search_lessons from the lesson files only (never a log, AGT-020): an empty
// query lists the files with their word counts, a file name returns that file, any other query the
// lines containing it (case-insensitive) as "[<file>] <line>", in Files order; at most
// maxSearchLines lines and maxSearchBytes, with a note when cut.
func searchLessons(lessons Lessons, query string) (string, error) {
	files, err := lessons.Files()
	if err != nil {
		return "", err
	}
	q := strings.TrimSpace(query)
	if q == "" {
		if len(files) == 0 {
			return "no lesson files yet", nil
		}
		var b strings.Builder
		b.WriteString("Lesson files (call search_lessons with a file name to read one, or with a word to search all):\n")
		for _, f := range files {
			fmt.Fprintf(&b, "- %s (%d words)\n", f.Name, f.Words)
		}
		return b.String(), nil
	}
	for _, f := range files {
		if f.Name == q {
			text, err := lessons.Read(f.Name)
			if err != nil {
				return "", err
			}
			if len(text) > maxSearchBytes {
				text = text[:maxSearchBytes] + "\n[cut at " + fmt.Sprint(maxSearchBytes) + " bytes]"
			}
			return text, nil
		}
	}
	needle := strings.ToLower(q)
	var b strings.Builder
	lines, more := 0, 0
	for _, f := range files {
		text, err := lessons.Read(f.Name)
		if err != nil {
			return "", err
		}
		for _, l := range strings.Split(text, "\n") {
			if strings.TrimSpace(l) == "" || !strings.Contains(strings.ToLower(l), needle) {
				continue
			}
			entry := "[" + f.Name + "] " + strings.TrimSpace(l) + "\n"
			if lines >= maxSearchLines || b.Len()+len(entry) > maxSearchBytes {
				more++
				continue
			}
			b.WriteString(entry)
			lines++
		}
	}
	if lines == 0 && more == 0 {
		return fmt.Sprintf("no lesson line contains %q", q), nil
	}
	if more > 0 {
		fmt.Fprintf(&b, "[%d more matching lines not shown; use a narrower word or read one file]\n", more)
	}
	return b.String(), nil
}
