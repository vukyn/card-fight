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

// genericNameWords are name words never masked on their own: words shared by whole factions,
// whose masking would garble the commentary without hiding anything, and everyday game
// vocabulary, whose masking would itself point at the card ("Vào battle đánh thẳng" read as
// "Vào [lá ẩn] đánh thẳng" names a hidden Battle Mage).
var genericNameWords = map[string]bool{
	"dragon": true, "goblin": true, "forest": true, "knight": true,
	"rồng": true, "rừng": true, "hiệp": true,
	"battle": true, "trap": true, "attack": true, "defense": true, "direct": true, "summon": true,
	"cast": true, "spell": true, "phase": true, "turn": true, "card": true, "deck": true,
	"hand": true, "field": true, "grave": true, "main": true,
}

// minMaskedWord is the shortest name word masked on its own ("Archer" for Elf Archer).
const minMaskedWord = 4

var nameWord = regexp.MustCompile(`\p{L}+`)

// MaskHidden replaces, in text the human will read, the agent's hidden cards (its hand and its
// face-down Phép/Bẫy cards) with HiddenMark: their full names, their ids and their distinctive
// name words, case-insensitive. A name or id the human can already see on the table is kept,
// and after game over the text is returned unchanged.
func (m *Match) MaskHidden(text string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maskLocked(text)
}

// maskLocked is MaskHidden with m.mu held. forced cards are masked even when a copy is public
// (the card a set: reason sets face down, review I2).
func (m *Match) maskLocked(text string, forced ...engine.Card) string {
	if strings.TrimSpace(text) == "" {
		return text
	}
	v := m.g.View(m.Agent)
	if v.Over {
		return text
	}
	hidden, public := hiddenAndPublic(v)
	return maskCards(text, hidden, public, forced)
}

// hiddenAndPublic lists the cards in the agent's hand and face-down zones, and every card the
// human can see: both fields, both graveyards, face-up zones and environments.
func hiddenAndPublic(v engine.PlayerView) (hidden, public []engine.Card) {
	hidden = append(hidden, v.Me.Hand...)
	for i, side := range []engine.SideView{v.Me, v.Opponent} {
		own := i == 0
		for _, u := range side.Field {
			if u != nil {
				public = append(public, u.Card)
			}
		}
		public = append(public, side.Discard...)
		for _, s := range side.Spells {
			switch {
			case s == nil:
			case s.FaceDown && own: // the agent's own face-down card; the opponent's is a blank card
				hidden = append(hidden, s.Card)
			case !s.FaceDown:
				public = append(public, s.Card)
			}
		}
		if side.Env != nil {
			public = append(public, *side.Env)
		}
	}
	return hidden, public
}

// maskCards masks the full name and the id of every hidden card that is not also public, every
// forced card's name and id regardless, then every distinctive word of those names: at least
// minMaskedWord letters, not generic, and not a word of any public name.
func maskCards(text string, hidden, public, forced []engine.Card) string {
	publicNames, publicIDs, publicWords := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range public {
		publicNames[strings.ToLower(c.Name)] = true
		publicIDs[c.ID] = true
		for _, w := range nameWord.FindAllString(c.Name, -1) {
			publicWords[strings.ToLower(w)] = true
		}
	}
	var tokens []string // full names and ids, matched as whole tokens
	words := map[string]bool{}
	add := func(c engine.Card, force bool) {
		name := strings.ToLower(strings.TrimSpace(c.Name))
		if name != "" && (force || !publicNames[name]) && !slices.Contains(tokens, name) {
			tokens = append(tokens, name)
			for _, w := range nameWord.FindAllString(name, -1) {
				if utf8.RuneCountInString(w) >= minMaskedWord && !genericNameWords[w] && !publicWords[w] {
					words[w] = true
				}
			}
		}
		if c.ID != "" && (force || !publicIDs[c.ID]) && !slices.Contains(tokens, c.ID) {
			tokens = append(tokens, c.ID)
		}
	}
	for _, c := range hidden {
		add(c, false)
	}
	for _, c := range forced {
		add(c, true)
	}
	slices.SortFunc(tokens, func(a, b string) int { return len(b) - len(a) })
	for _, s := range tokens {
		text = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(s)+`\b`).ReplaceAllLiteralString(text, HiddenMark)
	}
	for w := range words {
		text = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(w)+`\b`).ReplaceAllLiteralString(text, HiddenMark)
	}
	return text
}
