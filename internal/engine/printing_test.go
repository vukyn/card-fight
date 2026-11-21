package engine

import (
	"reflect"
	"testing"
)

// printedDeck is deckOf with every card carrying style, except that printing is
// left empty when style is "".
func printedDeck(style string) []Card {
	d := deckOf(30, 4, 4)
	for i := range d {
		d[i].Printing = style
	}
	return d
}

// playScripted plays a fixed number of "first legal action" steps, so two games
// with the same seed take the same path as long as the rules do not differ.
func playScripted(t *testing.T, g *Game, steps int) {
	t.Helper()
	for i := 0; i < steps && !g.over; i++ {
		legal := g.LegalActions(g.Current())
		if len(legal) == 0 {
			t.Fatal("no legal actions")
		}
		if _, err := g.Apply(g.Current(), legal[0].ID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPrintingDoesNotChangeRules(t *testing.T) {
	plain, err := New(DefaultRuleset(), [2][]Card{printedDeck(""), printedDeck("")}, 7)
	if err != nil {
		t.Fatal(err)
	}
	fancy, err := New(DefaultRuleset(), [2][]Card{printedDeck("foil"), printedDeck("manga")}, 7)
	if err != nil {
		t.Fatal(err)
	}
	playScripted(t, plain, 120)
	playScripted(t, fancy, 120)
	got := StripPrintingEvents(fancy.Log())
	want := StripPrintingEvents(plain.Log())
	if len(want) < 20 {
		t.Fatalf("script too short to prove anything: %d events", len(want))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("events differ once printing is cleared")
	}
	if !reflect.DeepEqual(StripPrinting(fancy.View(0)), StripPrinting(plain.View(0))) {
		t.Fatal("views differ once printing is cleared")
	}
}

func TestViewCarriesPrintingForHuman(t *testing.T) {
	g, err := New(DefaultRuleset(), [2][]Card{printedDeck("foil"), printedDeck("manga")}, 3)
	if err != nil {
		t.Fatal(err)
	}
	playScripted(t, g, 40)
	v := g.View(0)
	if len(v.Me.Hand) == 0 || v.Me.Hand[0].Printing != "foil" {
		t.Fatalf("own hand lost printing: %+v", v.Me.Hand)
	}
	// The opponent's face-up cards show their own printing.
	seen := false
	for _, u := range v.Opponent.Field {
		if u != nil {
			seen = true
			if u.Card.Printing != "manga" {
				t.Fatalf("opponent field printing %q", u.Card.Printing)
			}
		}
	}
	for _, c := range v.Opponent.Discard {
		seen = true
		if c.Printing != "manga" {
			t.Fatalf("opponent discard printing %q", c.Printing)
		}
	}
	if !seen {
		t.Fatal("no opponent face-up card to check; test vacuous")
	}
	for _, e := range ViewEvents(g.Log(), 0) {
		if e.Card != nil && e.Type != EvDraw && e.Card.Printing == "" {
			t.Fatalf("event %s lost printing", e.Type)
		}
	}
}

func TestStripPrintingIsDeepCopy(t *testing.T) {
	g, err := New(DefaultRuleset(), [2][]Card{printedDeck("foil"), printedDeck("foil")}, 3)
	if err != nil {
		t.Fatal(err)
	}
	playScripted(t, g, 20)
	v := g.View(0)
	s := StripPrinting(v)
	for _, c := range s.Me.Hand {
		if c.Printing != "" {
			t.Fatal("hand not stripped")
		}
	}
	if v.Me.Hand[0].Printing != "foil" {
		t.Fatal("StripPrinting mutated its input")
	}
	for _, u := range s.Me.Field {
		if u != nil && u.Card.Printing != "" {
			t.Fatal("field not stripped")
		}
	}
	for _, u := range v.Me.Field {
		if u != nil && u.Card.Printing != "foil" {
			t.Fatal("StripPrinting mutated the field of its input")
		}
	}
	evts := g.Log()
	se := StripPrintingEvents(evts)
	for i, e := range se {
		if e.Card != nil && e.Card.Printing != "" || e.Target != nil && e.Target.Printing != "" {
			t.Fatalf("event %d not stripped", i)
		}
	}
	for _, e := range evts {
		if e.Card != nil && e.Card.Printing != "foil" {
			t.Fatal("StripPrintingEvents mutated its input")
		}
	}
}
