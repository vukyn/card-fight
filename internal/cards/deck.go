package cards

import (
	"fmt"
	"math"

	"github.com/vukyn/card-fight/internal/engine"
)

// DeckLine is one line of a deck: Count copies of ID in one printing. An empty
// Printing means the card's default one.
type DeckLine struct {
	ID       string
	Count    int
	Printing string
}

// DeckError is the first deck rule a build broke; Msg is player-facing (Vietnamese).
// Code is a stable machine-readable rule name and Params name cards by id and
// printings by style, so a client can translate without parsing Msg.
type DeckError struct {
	Msg    string
	Code   string
	Params map[string]any
}

func (e *DeckError) Error() string { return e.Msg }

func deckErr(code string, params map[string]any, format string, args ...any) error {
	return &DeckError{Msg: fmt.Sprintf(format, args...), Code: code, Params: params}
}

var printingLabels = map[string]string{
	"normal":    "Thường",
	"foil":      "Foil",
	"fullart":   "Tràn viền",
	"colorless": "Không màu",
	"manga":     "Manga",
}

// PrintingLabel is the player-facing name of a printing style; an unknown style is
// returned as is.
func PrintingLabel(style string) string {
	if l, ok := printingLabels[style]; ok {
		return l
	}
	return style
}

// BuildDeck is the one deck rule set, shared by the YAML loader and account decks.
// Lines expand in order, then by count. Rules, first broken wins: ids in the pool
// (never tokens), count >= 1, the printing is one the card has, Ruleset.DeckMin to
// Ruleset.DeckMax cards (RUL-033: 20 to 30), then per card (printings added together) not banned and
// at most limits.Max(id) copies.
func BuildDeck(name string, lines []DeckLine, pool map[string]engine.Card, meta map[string]CardMeta, limits Limits) (Deck, error) {
	d := Deck{Name: name}
	rules := engine.DefaultRuleset()
	want := rules.DeckMax
	copies := map[string]int{}
	total := 0
	for _, l := range lines {
		c, ok := pool[l.ID]
		if !ok {
			return Deck{}, deckErr("deck_unknown_card", map[string]any{"card": l.ID}, "Lá không tồn tại: %s", l.ID)
		}
		if l.Count < 1 {
			return Deck{}, deckErr("deck_bad_count", map[string]any{"card": l.ID}, "%s: số lượng phải ≥ 1", c.Name)
		}
		if l.Printing != "" {
			has := false
			for _, p := range meta[l.ID].Printings {
				if p.Style == l.Printing {
					has = true
					break
				}
			}
			if !has {
				return Deck{}, deckErr("deck_no_printing", map[string]any{"card": l.ID, "printing": l.Printing}, "%s không có bản in %s", c.Name, PrintingLabel(l.Printing))
			}
			c.Printing = l.Printing
		}
		// Count is user input: stop expanding once past the size, never allocate for it.
		if l.Count > math.MaxInt-total {
			total = math.MaxInt
		} else {
			total += l.Count
		}
		for i := 0; i < l.Count && total <= want; i++ {
			d.Cards = append(d.Cards, c)
		}
		copies[l.ID] += l.Count
	}
	if total < rules.DeckMin {
		return Deck{}, deckErr("deck_too_small", map[string]any{"min": rules.DeckMin, "count": total}, "Deck cần ít nhất %d lá (đang có %d)", rules.DeckMin, total)
	}
	if total > want {
		return Deck{}, deckErr("deck_too_large", map[string]any{"max": want, "count": total}, "Deck tối đa %d lá (đang có %d)", want, total)
	}
	for _, l := range lines {
		limit := limits.Max(l.ID)
		if limit == 0 {
			return Deck{}, deckErr("deck_banned", map[string]any{"card": l.ID}, "%s bị cấm", pool[l.ID].Name)
		}
		if copies[l.ID] > limit {
			return Deck{}, deckErr("deck_over_limit", map[string]any{"card": l.ID, "limit": limit}, "%s: tối đa %d bản", pool[l.ID].Name, limit)
		}
	}
	return d, nil
}
