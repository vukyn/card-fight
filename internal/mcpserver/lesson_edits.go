package mcpserver

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/vukyn/card-fight/internal/match"
)

// maxLessonEdits bounds one field's edit list (AGT-024).
const maxLessonEdits = 80

// lessonEdit is one line edit of a lesson file (AGT-024). Line numbers count the file's lines as
// the review prompt shows them, from 1, before any edit of this call; every edit of a field
// refers to that same old text, so their order never shifts a number.
type lessonEdit struct {
	Op   string `json:"op" jsonschema:"add, replace or delete"`
	Line int    `json:"line,omitempty" jsonschema:"replace/delete: the line number shown in the review prompt; add: insert after this line (0 or omitted = at the end)"`
	Text string `json:"text,omitempty" jsonschema:"add/replace: the new line (several lines allowed)"`
	Why  string `json:"why,omitempty" jsonschema:"delete: why this lesson no longer holds (required)"`
}

// gameDiaryLine matches a line that opens with a game label ("g45 WIN ...", "g47: ...", "- g3 ..."):
// a per-game note. `general` refuses such a line (AGT-026): it holds rules for every game, and
// per-game notes there crowded out the numbered lessons although the review prompt forbade them.
var gameDiaryLine = regexp.MustCompile(`^(?:[-*]\s*)?[gG]\d+\b`)

// generalDiaryError is the refusal for a per-game line in `general` (AGT-026).
const generalDiaryError = "general is no game diary: a line may not start with a game label (gNN). Fold the point into the numbered lesson it belongs to (replace that line, citing the game in brackets), or put it in as_deck / vs_faction"

// lessonEditCounts sums what one field's edits did, for the tool's reply.
type lessonEditCounts struct{ added, replaced, deleted int }

func (c lessonEditCounts) String() string {
	return fmt.Sprintf("%d added, %d replaced, %d deleted", c.added, c.replaced, c.deleted)
}

// editLines splits an add/replace text into trimmed, non-blank lines.
func editLines(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// applyLessonEdits applies one field's edits to its old text (AGT-024). A line not named by an
// edit is kept word for word, so a lesson leaves the file only through an explicit delete with a
// reason. It refuses an unknown op, a line out of range, a line replaced or deleted twice, an
// empty add/replace and a delete without a reason; the error names the edit (1-based).
func applyLessonEdits(name, old string, edits []lessonEdit) (string, lessonEditCounts, error) {
	var c lessonEditCounts
	if len(edits) > maxLessonEdits {
		return "", c, fmt.Errorf("%s: %d edits (max %d)", name, len(edits), maxLessonEdits)
	}
	lines := match.LessonLines(old)
	n := len(lines)
	replaced := map[int][]string{}
	deleted := map[int]bool{}
	after := map[int][]string{} // inserted after old line i; 0 = at the end
	for i, e := range edits {
		bad := func(format string, a ...any) error {
			return fmt.Errorf("%s edit %d (%s line %d): %s", name, i+1, e.Op, e.Line, fmt.Sprintf(format, a...))
		}
		switch e.Op {
		case "add":
			if e.Line < 0 || e.Line > n {
				return "", c, bad("line must be 0..%d", n)
			}
			add := editLines(e.Text)
			if len(add) == 0 {
				return "", c, bad("text is empty")
			}
			if name == "general" && hasDiaryLine(add) {
				return "", c, bad(generalDiaryError)
			}
			after[e.Line] = append(after[e.Line], add...)
			c.added++
		case "replace", "delete":
			if e.Line < 1 || e.Line > n {
				return "", c, bad("line must be 1..%d", n)
			}
			if _, ok := replaced[e.Line]; ok || deleted[e.Line] {
				return "", c, bad("that line is already replaced or deleted by another edit")
			}
			if e.Op == "delete" {
				if strings.TrimSpace(e.Why) == "" {
					return "", c, bad("why is required: say why this lesson no longer holds")
				}
				deleted[e.Line] = true
				c.deleted++
				continue
			}
			text := editLines(e.Text)
			if len(text) == 0 {
				return "", c, bad("text is empty: use delete with a why to remove a line")
			}
			if name == "general" && hasDiaryLine(text) {
				return "", c, bad(generalDiaryError)
			}
			replaced[e.Line] = text
			c.replaced++
		default:
			return "", c, bad("op must be add, replace or delete")
		}
	}
	var out []string
	for i, l := range lines {
		ln := i + 1
		switch {
		case deleted[ln]:
		case replaced[ln] != nil:
			out = append(out, replaced[ln]...)
		default:
			out = append(out, l)
		}
		out = append(out, after[ln]...)
	}
	out = append(out, after[0]...)
	if len(out) == 0 {
		return "", c, nil
	}
	return strings.Join(out, "\n") + "\n", c, nil
}

// hasDiaryLine reports whether any of lines opens with a game label (AGT-026).
func hasDiaryLine(lines []string) bool {
	for _, l := range lines {
		if gameDiaryLine.MatchString(l) {
			return true
		}
	}
	return false
}
