package engine

import "errors"

type PlayerID int

type Stance string

const (
	StanceAttack  Stance = "attack"
	StanceDefense Stance = "defense"
)

type Card struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	ATK  int    `json:"atk"`
	DEF  int    `json:"def"`
	// Printing is the card's look (display only). No rule reads it, and the agent
	// never sees it: see StripPrinting.
	Printing string `json:"printing,omitempty"`
	// Text is the card's effect text (display and agent rules text). No rule reads it.
	Text string `json:"text,omitempty"`
}

type Ruleset struct {
	StartHP               int  `json:"start_hp"`
	StartHand             int  `json:"start_hand"`
	MaxField              int  `json:"max_field"`
	DeckSize              int  `json:"deck_size"`
	FirstPlayerDrawsTurn1 bool `json:"first_player_draws_turn1"`
	SummonedCanAttack     bool `json:"summoned_can_attack"`
	MaxHand               int  `json:"max_hand"`
}

func DefaultRuleset() Ruleset {
	return Ruleset{StartHP: 30, StartHand: 3, MaxField: 3, DeckSize: 30, MaxHand: 5, SummonedCanAttack: true}
}

type Unit struct {
	Card          Card   `json:"card"`
	Stance        Stance `json:"stance"`
	SummonedTurn  int    `json:"summoned_turn"`
	Attacked      bool   `json:"attacked"`
	StanceChanged bool   `json:"stance_changed"`
}

type EventType string

const (
	EvGameStart    EventType = "game_start"
	EvFirstPlayer  EventType = "first_player"
	EvDraw         EventType = "draw"
	EvTurnStart    EventType = "turn_start"
	EvSummon       EventType = "summon"
	EvChangeStance EventType = "change_stance"
	EvAttack       EventType = "attack"
	EvDamage       EventType = "damage"
	EvDestroy      EventType = "destroy"
	EvPhaseStart   EventType = "phase_start"
	EvPhaseEnd     EventType = "phase_end"
	EvToBattle     EventType = "to_battle"
	EvEndBattle    EventType = "end_battle"
	EvEndTurn      EventType = "end_turn"
	EvDiscard      EventType = "discard"
	EvEffect       EventType = "effect"
	EvGameOver     EventType = "game_over"
)

type Event struct {
	Seq    int       `json:"seq"`
	Turn   int       `json:"turn"`
	Player PlayerID  `json:"player"`
	Type   EventType `json:"type"`
	Card   *Card     `json:"card,omitempty"`
	Target *Card     `json:"target,omitempty"`
	Slot   *int      `json:"slot,omitempty"` // field slot a summon went into; a pointer so slot 0 still serialises
	Amount int       `json:"amount,omitempty"`
	Detail string    `json:"detail,omitempty"`
}

var (
	ErrNotYourTurn   = errors.New("not your turn")
	ErrIllegalAction = errors.New("illegal action")
	ErrGameOver      = errors.New("game over")
	ErrBadDeck       = errors.New("bad deck")
)
