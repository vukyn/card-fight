package mcpserver

import "github.com/vukyn/card-fight/internal/match"

// decklistNote reminds the agent what the list is and is not (AGT-022).
const decklistNote = "Counts only, sorted by name: your deck's order is random and hidden, and this list never reveals it. Use it to plan what can still be drawn or searched; never name a card you have not played in your text or reasons."

// decklistOut is my_decklist's reply: the agent's own deck as the match started and what it holds
// now, as counts per card. It never carries the deck order or the opponent's deck.
type decklistOut struct {
	Start       []match.DeckLine `json:"start"`
	StartTotal  int              `json:"start_total"`
	InDeck      []match.DeckLine `json:"in_deck"`
	InDeckTotal int              `json:"in_deck_total"`
	Note        string           `json:"note"`
}

func total(ls []match.DeckLine) int {
	n := 0
	for _, l := range ls {
		n += l.Count
	}
	return n
}

// myDecklist answers my_decklist for the match's agent seat.
func myDecklist(m *match.Match) decklistOut {
	start, now := m.AgentStartDeck(), m.AgentDeckNow()
	return decklistOut{Start: nonNil(start), StartTotal: total(start), InDeck: nonNil(now), InDeckTotal: total(now), Note: decklistNote}
}
