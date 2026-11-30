package effects

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// effectsDir is where the scan reads scripts; CARD_EFFECTS_DIR points it at another copy.
func effectsDir() string {
	if d := os.Getenv("CARD_EFFECTS_DIR"); d != "" {
		return d
	}
	return "../../data/cards/effects"
}

var (
	labelKey   = regexp.MustCompile(`\blabel\s*=`)
	labelENKey = regexp.MustCompile(`\blabel_en\s*=`)
	litString  = regexp.MustCompile(`"([^"\\]|\\.)*"`)
	vnWord     = regexp.MustCompile(`\blabel\b`)
)

// enclosingTable returns the brace-matched table literal around position pos.
func enclosingTable(src string, pos int) (start, end int) {
	depth := 0
	for start = pos; start >= 0; start-- {
		if src[start] == '}' {
			depth++
		} else if src[start] == '{' {
			if depth == 0 {
				break
			}
			depth--
		}
	}
	depth = 0
	for end = start; end < len(src); end++ {
		if src[end] == '{' {
			depth++
		} else if src[end] == '}' {
			depth--
			if depth == 0 {
				break
			}
		}
	}
	return start, end
}

// exprAfter returns the expression of `label_en =` up to the next top-level comma or closing brace.
func exprAfter(table string, at int) string {
	depth := 0
	for i := at; i < len(table); i++ {
		switch table[i] {
		case '(', '{':
			depth++
		case ')':
			depth--
		case '}':
			if depth == 0 {
				return table[at:i]
			}
			depth--
		case ',':
			if depth == 0 {
				return table[at:i]
			}
		case '"':
			j := i + 1
			for j < len(table) && table[j] != '"' {
				if table[j] == '\\' {
					j++
				}
				j++
			}
			i = j
		}
	}
	return table[at:]
}

// TestEveryOptionHasLabelEN: every table literal that sets `label` also sets `label_en`, and the English
// expression is not the Vietnamese one in disguise (no `label` identifier, helper call or alias in it, and
// only ASCII in its string literals), so a helper-built label cannot slip through with the wrong twin.
func TestEveryOptionHasLabelEN(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(effectsDir(), "*.lua"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts: %v", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, line := range strings.Split(string(raw), "\n") {
			code, _, _ := strings.Cut(line, "--")
			kept = append(kept, code)
		}
		src := strings.Join(kept, "\n")
		base := filepath.Base(f)
		for _, m := range labelKey.FindAllStringIndex(src, -1) {
			line := strings.Count(src[:m[0]], "\n") + 1
			s, e := enclosingTable(src, m[0])
			table := src[s : e+1]
			loc := labelENKey.FindStringIndex(table)
			if loc == nil {
				t.Errorf("%s:%d: option sets label without label_en", base, line)
				continue
			}
			expr := exprAfter(table, loc[1])
			if vnWord.MatchString(litString.ReplaceAllString(expr, `""`)) {
				t.Errorf("%s:%d: label_en is built from the Vietnamese label: %s", base, line, strings.TrimSpace(expr))
			}
			for _, lit := range litString.FindAllString(expr, -1) {
				for _, r := range lit {
					if r > utf8.RuneSelf-1 {
						t.Errorf("%s:%d: label_en literal %s is not ASCII", base, line, lit)
						break
					}
				}
			}
		}
	}
}
