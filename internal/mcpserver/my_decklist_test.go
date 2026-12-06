package mcpserver

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/vukyn/card-fight/internal/engine"
	"github.com/vukyn/card-fight/internal/match"
)

type decklistReply struct {
	Start       []match.DeckLine `json:"start"`
	StartTotal  int              `json:"start_total"`
	InDeck      []match.DeckLine `json:"in_deck"`
	InDeckTotal int              `json:"in_deck_total"`
	Note        string           `json:"note"`
}

func callDecklist(t *testing.T, call func() (string, bool)) decklistReply {
	t.Helper()
	txt, isErr := call()
	if isErr {
		t.Fatal(txt)
	}
	var r decklistReply
	if err := json.Unmarshal([]byte(txt), &r); err != nil {
		t.Fatalf("%v: %s", err, txt)
	}
	return r
}

// AGT-022: my_decklist returns the agent's starting deck and what its deck holds now, as counts
// sorted by name, never in deck order, and never a card of the opponent's deck.
func TestMyDecklist(t *testing.T) {
	agent := []engine.Card{
		{ID: "zed", Name: "Zed Wolf", ATK: 5, DEF: 1},
		{ID: "bear", Name: "Bear", ATK: 5, DEF: 1},
		{ID: "ant", Name: "Ant", ATK: 5, DEF: 1, Printing: "foil"},
		{ID: "ant", Name: "Ant", ATK: 5, DEF: 1},
		{ID: "moth", Name: "Moth", ATK: 5, DEF: 1},
	}
	rs := engine.Ruleset{StartHP: 1, StartHand: 1, MaxField: 3, DeckMin: len(agent), DeckMax: len(agent)}
	m, cs, _ := setupGame(t, rs, [2][]engine.Card{namedDeck(rs.DeckMax, "SECRETx%03d", "s"), agent}, true)
	r := callDecklist(t, func() (string, bool) { return call(t, cs, "my_decklist", map[string]any{}) })
	wantStart := []match.DeckLine{{Count: 2, ID: "ant", Name: "Ant"}, {Count: 1, ID: "bear", Name: "Bear"}, {Count: 1, ID: "moth", Name: "Moth"}, {Count: 1, ID: "zed", Name: "Zed Wolf"}}
	if !slices.Equal(r.Start, wantStart) || r.StartTotal != 5 {
		t.Fatalf("start %+v (%d), want %+v", r.Start, r.StartTotal, wantStart)
	}
	// The hand card is no longer in the deck.
	v, _ := m.View(m.Agent)
	if len(v.Me.Hand) != 1 {
		t.Fatalf("hand %+v", v.Me.Hand)
	}
	drawn := v.Me.Hand[0].ID
	var want []match.DeckLine
	for _, l := range wantStart {
		if l.ID == drawn {
			l.Count--
		}
		if l.Count > 0 {
			want = append(want, l)
		}
	}
	if !slices.Equal(r.InDeck, want) || r.InDeckTotal != 4 {
		t.Fatalf("in deck %+v (%d), want %+v", r.InDeck, r.InDeckTotal, want)
	}
	if !strings.Contains(r.Note, "order") {
		t.Fatalf("note %q", r.Note)
	}
	raw, _ := call(t, cs, "my_decklist", map[string]any{})
	for _, leak := range []string{"SECRETx", "\"s0\"", "foil", "printing"} {
		if strings.Contains(raw, leak) {
			t.Fatalf("my_decklist leaks %q: %s", leak, raw)
		}
	}
}

// AGT-022: the tool works after game over too (the review) and still lists only the agent's deck.
func TestMyDecklistAfterGameOver(t *testing.T) {
	m, cs, _ := setup(t, true)
	toGameOver(t, m)
	r := callDecklist(t, func() (string, bool) { return call(t, cs, "my_decklist", map[string]any{}) })
	if r.StartTotal != 5 || len(r.Start) != 5 || !strings.HasPrefix(r.Start[0].Name, "AGENTx") {
		t.Fatalf("start %+v", r.Start)
	}
	if !slices.IsSortedFunc(r.InDeck, func(a, b match.DeckLine) int { return strings.Compare(a.Name, b.Name) }) {
		t.Fatalf("in deck not sorted: %+v", r.InDeck)
	}
}
