package models

import (
	cardModel "card-fight/internal/core/card/models"
	deckConstants "card-fight/internal/core/deck/constants"
	"math/rand/v2"
)

func NewDeck() *Deck {
	return &Deck{
		cards: make([]*cardModel.Card, 0, deckConstants.MAX_DECK_SIZE),
	}
}

type Deck struct {
	cards []*cardModel.Card
}

func (d *Deck) GetCards() []*cardModel.Card {
	return d.cards
}

func (d *Deck) Count() int {
	return len(d.cards)
}

func (d *Deck) Shuffle() {
	if d.Count() == 0 ||
		d.Count() == 1 {
		return
	}
	rand.Shuffle(d.Count(), func(i, j int) {
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	})
}

func (d *Deck) AddCard(card *cardModel.Card) bool {
	if d.Count() >= deckConstants.MAX_DECK_SIZE {
		return false
	}
	d.cards = append(d.cards, card)
	return true
}

func (d *Deck) DrawCard() *cardModel.Card {
	if d.Count() == 0 {
		return nil
	}
	card := d.cards[0]
	d.cards = d.cards[1:]
	return card
}
