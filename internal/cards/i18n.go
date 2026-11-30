package cards

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/vukyn/card-fight/internal/engine"
)

// LocalText is one text in both languages, raw: {card:<id>} placeholders are kept.
type LocalText struct {
	VI string `json:"vi"`
	EN string `json:"en"`
}

// CardLoc is a card's bilingual texts. Effects[i] parallels engine.Card.Effects[i]; Text is the
// display text of an equip / environment / continuous spell.
type CardLoc struct {
	Effects []LocalText `json:"effects,omitempty"`
	Text    *LocalText  `json:"text,omitempty"`
}

var cardRefPattern = regexp.MustCompile(`\{card:([a-z0-9_]+)\}`)

// cardRefs returns the ids named by {card:<id>} placeholders, in order of appearance.
func cardRefs(text string) []string {
	var ids []string
	for _, match := range cardRefPattern.FindAllStringSubmatch(text, -1) {
		ids = append(ids, match[1])
	}
	return ids
}

// resolveCardRefs replaces each placeholder with names[id]; an id missing from names is left as is.
func resolveCardRefs(text string, names map[string]string) string {
	return cardRefPattern.ReplaceAllStringFunc(text, func(placeholder string) string {
		if name, ok := names[cardRefPattern.FindStringSubmatch(placeholder)[1]]; ok {
			return name
		}
		return placeholder
	})
}

// parseLocalText pairs a Vietnamese text with its required English twin (nil = absent). A missing
// or blank twin, or one that opens with an English keyword label (LabelEN), is a load error.
func parseLocalText(file, id, what, vi string, en *string) (LocalText, error) {
	local := LocalText{VI: vi}
	if en == nil {
		return LocalText{}, fmt.Errorf("%s: card %q %s text_en is required", file, id, what)
	}
	trimmed := strings.TrimSpace(*en)
	if trimmed == "" {
		return LocalText{}, fmt.Errorf("%s: card %q %s text_en must not be empty", file, id, what)
	}
	if bodyRepeatsKeywordEN(trimmed) {
		return LocalText{}, fmt.Errorf("%s: card %q %s text_en must not start with a keyword label; set trigger instead", file, id, what)
	}
	local.EN = *en
	return local, nil
}

// refSource is one card's raw texts, kept for the placeholder pass.
type refSource struct {
	file, kind, id string
	loc            CardLoc
}

// resolveLoadedRefs runs after every file is read, because a placeholder may name a card or token
// of another file: it rejects an unknown id and rewrites the engine copies (what the agent reads, AGT-016) with the English twin and English names.
func resolveLoadedRefs(pool map[string]engine.Card, meta map[string]CardMeta, tokens map[string]Token, sources []refSource) error {
	names := make(map[string]string, len(pool)+len(tokens))
	for id, card := range pool {
		names[id] = card.Name
	}
	for id, token := range tokens {
		names[id] = token.Name
	}
	for _, source := range sources {
		var texts []LocalText
		texts = append(texts, source.loc.Effects...)
		if source.loc.Text != nil {
			texts = append(texts, *source.loc.Text)
		}
		for _, text := range texts {
			for _, raw := range []string{text.VI, text.EN} {
				for _, ref := range cardRefs(raw) {
					if _, ok := names[ref]; !ok {
						return fmt.Errorf("%s: %s %q text names unknown card %q", source.file, source.kind, source.id, ref)
					}
				}
			}
		}
		card := pool[source.id]
		effects := make([]engine.Effect, len(card.Effects))
		for i, effect := range card.Effects {
			effect.Text = resolveCardRefs(source.loc.Effects[i].EN, names)
			effects[i] = effect
		}
		if card.Effects != nil {
			card.Effects = effects
		}
		if source.loc.Text != nil {
			card.Text = resolveCardRefs(source.loc.Text.EN, names)
		}
		pool[source.id] = card
		resolved := ResolvedVI{}
		for _, text := range source.loc.Effects {
			resolved.Effects = append(resolved.Effects, resolveCardRefs(text.VI, names))
		}
		if source.loc.Text != nil {
			resolved.Text = resolveCardRefs(source.loc.Text.VI, names)
		}
		entry := meta[source.id]
		entry.ViResolved = resolved
		meta[source.id] = entry
	}
	return nil
}
