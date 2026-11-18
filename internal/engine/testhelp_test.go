package engine

import "fmt"

func deckOf(n int, atk, def int) []Card {
	d := make([]Card, n)
	for i := range d {
		d[i] = Card{ID: fmt.Sprintf("c%d", i), Name: fmt.Sprintf("Card %d", i), ATK: atk, DEF: def}
	}
	return d
}
