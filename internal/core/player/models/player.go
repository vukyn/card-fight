package models

import (
	cardModel "card-fight/internal/core/card/models"
	"card-fight/internal/core/player/constants"
	cardData "card-fight/internal/data"
)

type Player struct {
	name  string
	state State
}

/// Player behaviors ///

func (p *Player) GetName() string {
	return p.name
}

func (p *Player) GetHP() uint32 {
	return p.state.hp
}

func (p *Player) IsTurn() bool {
	return p.state.isTurn
}

func (p *Player) WithName(name string) *Player {
	p.name = name
	return p
}

func (p *Player) WithHP(hp uint32) *Player {
	if hp > constants.MAX_HP {
		hp = constants.MAX_HP
	}
	p.state.hp = hp
	return p
}

func (p *Player) WithDefaultDeck() *Player {
	if len(p.state.deck) > 0 {
		return p
	}
	for i := range cardData.DefaultCards {
		p.AddCardToDeck(cardData.DefaultCards[i])
	}
	return p
}

func (p *Player) HasTurn(hasTurn bool) {
	p.state.isTurn = hasTurn
}

/// Card behaviors ///

func (p *Player) GetDeck() []*cardModel.Card {
	return p.state.deck
}

func (p *Player) GetDiscard() []*cardModel.Card {
	return p.state.discard
}

func (p *Player) GetHand() []*cardModel.Card {
	return p.state.hand
}

func (p *Player) GetFieldAttack() []*cardModel.Card {
	return p.state.fieldAttack
}

func (p *Player) GetFieldDefense() []*cardModel.Card {
	return p.state.fieldDefense
}

func (p *Player) AddCardToDeck(card *cardModel.Card) {
	p.state.deck = append(p.state.deck, card)
}

func (p *Player) AddCardToDiscard(card *cardModel.Card) {
	p.state.discard = append(p.state.discard, card)
}

func (p *Player) AddCardToHand(card *cardModel.Card) {
	p.state.hand = append(p.state.hand, card)
}

type State struct {
	isTurn       bool
	hp           uint32
	deck         []*cardModel.Card
	discard      []*cardModel.Card
	hand         []*cardModel.Card
	fieldAttack  []*cardModel.Card
	fieldDefense []*cardModel.Card
}
