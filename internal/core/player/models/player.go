package models

import (
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
	deckModel "card-fight/internal/core/deck/models"
	"card-fight/internal/core/player/constants"
	cardData "card-fight/internal/data"
)

func NewPlayer(name string, hp uint32) *Player {
	return &Player{
		name: name,
		state: State{
			hp:      hp,
			deck:    deckModel.NewDeck(),
			discard: make([]*cardModel.Card, 0, constants.MAX_PLAYER_HAND_SIZE),
			field:   make([]FieldUnit, 0, constants.MAX_FIELD_SIZE),
			hand:    make([]*cardModel.Card, 0, constants.MAX_PLAYER_HAND_SIZE),
		},
	}
}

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

func (p *Player) ReduceHP(amount uint32) {
	if amount >= p.state.hp {
		p.state.hp = 0
		return
	}
	p.state.hp -= amount
}

func (p *Player) WithDefaultDeck(shuffle bool) *Player {
	if p.state.deck == nil {
		p.state.deck = deckModel.NewDeck()
	}
	if p.state.deck.Count() > 0 {
		return p
	}
	for i := range cardData.DefaultCardPool {
		p.AddCardToDeck(cardData.DefaultCardPool[i])
	}
	if shuffle {
		p.ShuffleDeck()
	}
	return p
}

func (p *Player) HasTurn(hasTurn bool) {
	p.state.isTurn = hasTurn
}

/// Card behaviors ///

func (p *Player) GetDeck() *deckModel.Deck {
	return p.state.deck
}

func (p *Player) GetDiscard() []*cardModel.Card {
	return p.state.discard
}

func (p *Player) GetHand() []*cardModel.Card {
	return p.state.hand
}

func (p *Player) GetField() []FieldUnit {
	return p.state.field
}

func (p *Player) AddCardToDeck(card *cardModel.Card) {
	p.state.deck.AddCard(card)
}

func (p *Player) AddCardToDiscard(card *cardModel.Card) {
	p.state.discard = append(p.state.discard, card)
}

func (p *Player) AddCardToHand(card *cardModel.Card) {
	p.state.hand = append(p.state.hand, card)
}

func (p *Player) AddCardToFieldWithStance(card *cardModel.Card, stance cardConstants.Stance) bool {
	if len(p.state.field) >= constants.MAX_FIELD_SIZE {
		return false
	}
	p.state.field = append(p.state.field, FieldUnit{
		Card:             card,
		Stance:           stance,
		SummonedThisTurn: true,
	})
	return true
}

func (p *Player) RemoveCardFromFieldAt(index int) *cardModel.Card {
	if index < 0 || index >= len(p.state.field) {
		return nil
	}
	card := p.state.field[index].Card
	p.state.field = append(p.state.field[:index], p.state.field[index+1:]...)
	return card
}

func (p *Player) CanSummon() bool {
	return !p.state.hasSummoned && len(p.state.field) < constants.MAX_FIELD_SIZE
}

func (p *Player) ResetTurnFlags() {
	p.state.hasSummoned = false
	for i := range p.state.field {
		p.state.field[i].HasAttacked = false
		p.state.field[i].StanceChanged = false
		p.state.field[i].SummonedThisTurn = false
	}
}

func (p *Player) HasSummoned() bool {
	return p.state.hasSummoned
}

func (p *Player) MarkSummoned() {
	p.state.hasSummoned = true
}

func (p *Player) RemoveCardFromHandAt(index int) *cardModel.Card {
	if index < 0 || index >= len(p.state.hand) {
		return nil
	}
	c := p.state.hand[index]
	p.state.hand = append(p.state.hand[:index], p.state.hand[index+1:]...)
	return c
}

func (p *Player) ShuffleDeck() {
	p.state.deck.Shuffle()
}

func (p *Player) DrawCard() *cardModel.Card {
	return p.state.deck.DrawCard()
}

func (p *Player) DrawFirstHand() {
	for range constants.FIRST_HAND_SIZE {
		card := p.DrawCard()
		if card == nil {
			break
		}
		p.AddCardToHand(card)
	}
}

type State struct {
	isTurn      bool
	hp          uint32
	deck        *deckModel.Deck
	discard     []*cardModel.Card
	hand        []*cardModel.Card
	field       []FieldUnit
	hasSummoned bool
}

type FieldUnit struct {
	Card             *cardModel.Card
	Stance           cardConstants.Stance
	HasAttacked      bool
	StanceChanged    bool
	SummonedThisTurn bool
}
