package effects

import (
	"slices"
	"testing"

	"github.com/vukyn/card-fight/internal/cards"
	"github.com/vukyn/card-fight/internal/engine"
)

// EFX-055 cards 1 and 2: Grave Calling and Wayfinding.

func TestDeckSpellsData(t *testing.T) {
	_, meta, _, err := cards.LoadPool("../../data/cards")
	if err != nil {
		t.Fatal(err)
	}
	pool, r := loadReal(t)
	for _, c := range []struct {
		id, name, vi, text string
		no                 int
	}{
		{"grave_calling", "Grave Calling", "Chiêu Hồn", "Choose 1 monster in your deck and send it to the graveyard.", 62},
		{"wayfinding", "Wayfinding", "Dò Đường", "Choose 1 Environment card in your deck and add it to your hand.", 63},
	} {
		card, m := pool[c.id], meta[c.id]
		if card.Name != c.name || m.NameVI != c.vi || m.No != c.no || m.Rarity != "common" || card.Faction != "" ||
			card.Spell != engine.SpellInstant || !r.Handles(c.id) ||
			len(card.Effects) != 1 || card.Effects[0] != (engine.Effect{Trigger: cards.TriggerCast, Text: c.text, Draws: c.id == "wayfinding"}) {
			t.Errorf("%s: card %+v meta %+v", c.id, card, m)
		}
	}
}

// Each card: the gate reads the deck, the cast opens one private step, the options name the deck cards
// (plus Bỏ qua), and the answer moves the picked one.
func TestDeckSpellsScripts(t *testing.T) {
	pool, r := loadReal(t)
	for _, c := range []struct {
		id, kind string
		moved    func(*recAPI) []string
	}{
		{"grave_calling", "monster", func(a *recAPI) []string { return a.milled }},
		{"wayfinding", "environment", func(a *recAPI) []string { return a.searched }},
	} {
		card := pool[c.id]
		if r.CanCast(&recAPI{}, 0, card) {
			t.Errorf("%s: castable with nothing of its kind in the deck", c.id)
		}
		deck := []engine.Card{{ID: "x_one", Name: "One"}, {ID: "x_two", Name: "Two"}}
		gate := &recAPI{deck: deck}
		if !r.CanCast(gate, 0, card) || !slices.Equal(gate.deckKinds, []string{c.kind}) {
			t.Errorf("%s: gate %v kinds %v", c.id, r.CanCast(gate, 0, card), gate.deckKinds)
		}
		cast := &recAPI{}
		r.OnCast(cast, 0, card)
		if len(cast.offered) != 1 || !cast.offered[0].private {
			t.Errorf("%s: offers %+v, want one private step", c.id, cast.offered)
		}
		opts := r.ChoiceOptions(&recAPI{deck: deck, private: true}, 0, card, cards.TriggerCast)
		want := []engine.ChoiceOption{{ID: "card:x_one", Label: "One", LabelEN: "One", Card: "x_one"}, {ID: "card:x_two", Label: "Two", LabelEN: "Two", Card: "x_two"}, {ID: "skip", Label: "Bỏ qua", LabelEN: "Skip"}}
		if !slices.Equal(opts, want) {
			t.Errorf("%s: options %+v", c.id, opts)
		}
		pick := &recAPI{deck: deck, private: true}
		r.OnChoice(pick, 0, card, cards.TriggerCast, "card:x_two")
		r.OnChoice(pick, 0, card, cards.TriggerCast, "skip")
		if got := c.moved(pick); !slices.Equal(got, []string{"x_two"}) {
			t.Errorf("%s: moved %v", c.id, got)
		}
	}
}

// The options cap at 15 deck cards plus Bỏ qua (the 16-option limit).
func TestDeckSpellsOptionsCapped(t *testing.T) {
	pool, r := loadReal(t)
	var deck []engine.Card
	for i := range 20 {
		deck = append(deck, engine.Card{ID: "c" + string(rune('a'+i)), Name: string(rune('A' + i))})
	}
	opts := r.ChoiceOptions(&recAPI{deck: deck, private: true}, 0, pool["grave_calling"], cards.TriggerCast)
	if len(opts) != 16 || opts[15].ID != "skip" || opts[14].ID != "card:co" {
		t.Fatalf("options %d: %+v", len(opts), opts)
	}
}

// In a real game: Grave Calling sends the picked pad to the graveyard; Wayfinding cannot be cast
// with no environment in the deck.
func TestDeckSpellsInGame(t *testing.T) {
	g := spellDuel(t, shipped(t, "grave_calling", "wayfinding"), nil)
	if castable(g, 0, "wayfinding") {
		t.Fatal("Wayfinding castable with no environment in the deck")
	}
	deck := g.View(0).Me.DeckCount
	playHand(t, g, 0, "grave_calling", "cast:%d")
	v := g.View(0)
	if v.Decision == nil || !v.Decision.Private {
		t.Fatalf("decision %+v, want a private step", v.Decision)
	}
	if g.View(1).Decision == nil || len(g.View(1).Decision.Options) != 0 {
		t.Fatalf("the opponent sees options: %+v", g.View(1).Decision)
	}
	evs := mustApply(t, g, 0, "choose:card:pad")
	v = g.View(0)
	if v.Me.DeckCount != deck-1 || len(v.Me.Discard) == 0 || v.Me.Discard[len(v.Me.Discard)-1].ID != "pad" {
		t.Fatalf("deck %d (was %d) discard %+v", v.Me.DeckCount, deck, v.Me.Discard)
	}
	if !slices.ContainsFunc(evs, func(e engine.Event) bool { return e.Type == engine.EvMill && e.Card != nil && e.Card.ID == "pad" }) {
		t.Fatal("no mill event")
	}
}
