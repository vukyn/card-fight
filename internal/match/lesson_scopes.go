package match

import (
	"regexp"

	"github.com/vukyn/card-fight/internal/engine"
)

// LessonScopes names the lesson files a match reads into the agent's prompt and its
// review rewrites (AGT-019): general.md always, as-<AsDeck>.md and vs-<VsFaction>.md
// when set. AsDeck is the agent's shipped deck key, VsFaction the human deck's main
// faction (MainFaction).
type LessonScopes struct {
	AsDeck    string
	VsFaction string
	// VsDeck is the human deck's key (a shipped key or "my:<id>"), only for the game log line (AGT-020).
	VsDeck string
}

// LessonFile is one file of the agent's lessons directory and its word count (AGT-020).
type LessonFile struct {
	Name  string // file stem: general, as-<deck>, vs-<faction> or games
	Words int
}

// GamesFile is the game log's stem: one line per finished match, read only through search_lessons.
const GamesFile = "games"

// GeneralScope is the lesson file every match reads.
const GeneralScope = "general"

// Word caps per lesson file (owner 2026-12-03): the prompt holds at most
// GeneralLessonsWords + 2*ScopedLessonsWords words of lessons, however many games.
const (
	GeneralLessonsWords = 1500 // AGT-025: was 1200
	ScopedLessonsWords  = 800  // AGT-025: was 600
)

// FactionLabel is the English label of a VsFaction value ("mixed" for MainFaction's none).
func FactionLabel(id string) string {
	for _, f := range engine.Factions {
		if f.ID == id {
			return f.LabelEN
		}
	}
	return id
}

// mixedFaction is VsFaction for a deck with no faction card.
const mixedFaction = "mixed"

var scopeKey = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)

// Files returns the file stems of the three scopes; an unset or unsafe key gives "".
func (s LessonScopes) Files() (general, as, vs string) {
	general = GeneralScope
	if scopeKey.MatchString(s.AsDeck) {
		as = "as-" + s.AsDeck
	}
	if scopeKey.MatchString(s.VsFaction) {
		vs = "vs-" + s.VsFaction
	}
	return general, as, vs
}

// MainFaction is the faction most of the deck's cards carry (faction-less cards not
// counted, ties broken by engine.Factions order), or "mixed" when none has one.
func MainFaction(deck []engine.Card) string {
	count := map[string]int{}
	for _, c := range deck {
		if c.Faction != "" {
			count[c.Faction]++
		}
	}
	best, n := mixedFaction, 0
	for _, f := range engine.Factions {
		if count[f.ID] > n {
			best, n = f.ID, count[f.ID]
		}
	}
	return best
}

// SetLessonScopes records which lesson files this match uses; the server sets it once,
// before the agent starts.
func (m *Match) SetLessonScopes(s LessonScopes) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.scopes = s
}

// LessonScopes returns the scopes set by SetLessonScopes (zero = general only).
func (m *Match) LessonScopes() LessonScopes {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.scopes
}
