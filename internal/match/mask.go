package match

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/vukyn/card-fight/internal/engine"
)

// HiddenMark replaces a hidden card's name in text the human reads (AGT-010).
const HiddenMark = "[lá ẩn]"

// genericNameWords are name words shared by whole factions: masking them would garble the
// commentary without hiding anything, so they are never masked on their own.
var genericNameWords = map[string]bool{
	"dragon": true, "goblin": true, "forest": true, "knight": true,
	"rồng": true, "rừng": true, "hiệp": true,
}

// minMaskedWord is the shortest name word masked on its own ("Archer" for Elf Archer).
const minMaskedWord = 4

var nameWord = regexp.MustCompile(`\p{L}+`)

// MaskHidden replaces, in text the human will read, the names of the agent's hidden cards (its
// hand and its face-down Phép/Bẫy cards) with HiddenMark: the full names and their distinctive
// words, case-insensitive. A name or word the human can already see on the table is kept, and
// after game over the text is returned unchanged.
func (m *Match) MaskHidden(text string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maskLocked(text)
}

// maskLocked is MaskHidden with m.mu held.
func (m *Match) maskLocked(text string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	v := m.g.View(m.Agent)
	if v.Over {
		return text
	}
	hidden, public := hiddenAndPublic(v)
	return maskNames(text, hidden, public)
}

// hiddenAndPublic lists the names in the agent's hand and face-down zones, and the names of every
// card the human can see: both fields, both graveyards, face-up zones and environments.
func hiddenAndPublic(v engine.PlayerView) (hidden, public []string) {
	for _, c := range v.Me.Hand {
		hidden = append(hidden, c.Name)
	}
	for i, side := range []engine.SideView{v.Me, v.Opponent} {
		own := i == 0
		for _, u := range side.Field {
			if u != nil {
				public = append(public, u.Card.Name)
			}
		}
		for _, c := range side.Discard {
			public = append(public, c.Name)
		}
		for _, s := range side.Spells {
			switch {
			case s == nil:
			case s.FaceDown && own: // the agent's own face-down card; the opponent's is a blank card
				hidden = append(hidden, s.Card.Name)
			case !s.FaceDown:
				public = append(public, s.Card.Name)
			}
		}
		if side.Env != nil {
			public = append(public, side.Env.Name)
		}
	}
	return hidden, public
}

// maskNames masks every hidden full name that is not also public, then every distinctive word of
// those names: at least minMaskedWord letters, not generic, and not a word of any public name.
func maskNames(text string, hidden, public []string) string {
	publicNames, publicWords := map[string]bool{}, map[string]bool{}
	for _, n := range public {
		publicNames[strings.ToLower(n)] = true
		for _, w := range nameWord.FindAllString(n, -1) {
			publicWords[strings.ToLower(w)] = true
		}
	}
	var names []string
	words := map[string]bool{}
	for _, n := range hidden {
		ln := strings.ToLower(strings.TrimSpace(n))
		if ln == "" || publicNames[ln] || slices.Contains(names, ln) {
			continue
		}
		names = append(names, ln)
		for _, w := range nameWord.FindAllString(ln, -1) {
			if utf8.RuneCountInString(w) >= minMaskedWord && !genericNameWords[w] && !publicWords[w] {
				words[w] = true
			}
		}
	}
	slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) })
	for _, n := range names {
		text = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(n) + `\b`).ReplaceAllLiteralString(text, HiddenMark)
	}
	for w := range words {
		text = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(w) + `\b`).ReplaceAllLiteralString(text, HiddenMark)
	}
	return text
}
