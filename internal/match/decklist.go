package match

import (
	"cmp"
	"slices"

	"github.com/vukyn/card-fight/internal/engine"
)

// DeckLine is one distinct card of a deck list (AGT-022): Count copies of the card ID / Name,
// printings counted together.
type DeckLine struct {
	Count int    `json:"count"`
	ID    string `json:"id"`
	Name  string `json:"name"`
}

// deckLines groups cards by id into DeckLines sorted by name then id: what the cards are, never
// the order they came in.
func deckLines(cs []engine.Card) []DeckLine {
	var out []DeckLine
	at := map[string]int{}
	for _, c := range cs {
		if i, ok := at[c.ID]; ok {
			out[i].Count++
			continue
		}
		at[c.ID] = len(out)
		out = append(out, DeckLine{Count: 1, ID: c.ID, Name: c.Name})
	}
	slices.SortFunc(out, func(a, b DeckLine) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out
}

// AgentStartDeck is the agent's deck as the match started: its deck and hand when the match was
// created (the setup step deals no hands, so in a real match the whole deck), fixed for the match.
func (m *Match) AgentStartDeck() []DeckLine {
	return slices.Clone(m.startDeck)
}

// AgentDeckNow is what the agent's deck holds now, as counts sorted by name: never its order.
func (m *Match) AgentDeckNow() []DeckLine {
	m.mu.Lock()
	defer m.mu.Unlock()
	return deckLines(m.g.DeckContents(m.Agent))
}

// startDeckOf lists the cards p holds in deck and hand: the starting deck while nothing was played.
func startDeckOf(g *engine.Game, p engine.PlayerID) []DeckLine {
	return deckLines(append(g.DeckContents(p), g.View(p).Me.Hand...))
}
