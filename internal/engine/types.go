package engine

import (
	"errors"
	"strings"
)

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
	// Effects lists the card's effects in data order, at most one per trigger. Each text is
	// display and agent rules text (no rule reads it); each trigger says when that effect fires.
	Effects []Effect `json:"effects,omitempty"`
	// Token marks a card an effect created. A destroyed token vanishes instead of going to
	// the discard, and it never triggers an effect.
	Token bool `json:"token,omitempty"`
	// Cost is what summoning the card costs besides the summon itself (zero: free).
	Cost Cost `json:"cost,omitzero"`
	// SelfDestruct lists the conditions that destroy the card on the field, in data order.
	SelfDestruct []string `json:"self_destruct,omitempty"`
	// Taunt makes the card the only legal attack target while its owner has one on the field.
	Taunt bool `json:"taunt,omitempty"`
}

// Effect is one effect of a card: Trigger is when it fires ("destroyed", "graveyard",
// "kill", "per_turn", "from_graveyard", "on_field"), Text its rules text (body only).
type Effect struct {
	Trigger string `json:"trigger"`
	Text    string `json:"text"`
}

// HasTrigger reports whether the card has an effect with this trigger.
func (c Card) HasTrigger(trigger string) bool {
	for _, e := range c.Effects {
		if e.Trigger == trigger {
			return true
		}
	}
	return false
}

// Cost is the price of summoning a card: field monsters to sacrifice, life points to pay.
type Cost struct {
	Sacrifice int `json:"sacrifice,omitempty"`
	HP        int `json:"hp,omitempty"`
	// Presence is a summon condition, not a price: a monster it matches must stand on the
	// summoner's own field. Nothing is paid and the matched monster stays.
	Presence *Presence `json:"presence,omitempty"`
	// SacrificeMatch limits the sacrifice to own monsters whose name it matches; only
	// meaningful with Sacrifice > 0.
	SacrificeMatch *Presence `json:"sacrifice_match,omitempty"`
}

// Presence names the monster a card needs on its owner's field: exactly one of Name (the
// whole display name) or Contains (a substring). Matching is case-sensitive.
type Presence struct {
	Name     string `json:"name,omitempty"`
	Contains string `json:"contains,omitempty"`
}

// Matches reports whether a monster with this display name satisfies the condition.
func (pr Presence) Matches(name string) bool {
	if pr.Name != "" {
		return name == pr.Name
	}
	return pr.Contains != "" && strings.Contains(name, pr.Contains)
}

// Self-destruct conditions a card may declare.
const (
	SDAfterAttack     = "after_attack"
	SDOwnTurnEnd      = "own_turn_end"
	SDOpponentTurnEnd = "opponent_turn_end"
	SDHandEmpty       = "hand_empty"
	SDTargeted        = "targeted"
)

// Triggers of the effects a player activates.
const (
	TriggerPerTurn       = "per_turn"       // Mỗi lượt: a field monster, once per turn
	TriggerFromGraveyard = "from_graveyard" // Dưới mộ: a graveyard card, once per turn per index
	TriggerOnField       = "on_field"       // Trên sân: a continuous ATK bonus while on its owner's field
)

// SelfDestructConditions lists every valid condition.
var SelfDestructConditions = []string{SDAfterAttack, SDOwnTurnEnd, SDOpponentTurnEnd, SDHandEmpty, SDTargeted}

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
	// ATKBonus is ATK the unit gained on the field. It belongs to the unit, not the card,
	// so it is lost when the unit leaves the field.
	ATKBonus int `json:"atk_bonus,omitempty"`
	// ATKAura is the unit's Trên sân ATK bonus, set only on view copies (Game.side): the
	// engine computes it live from the field and never stores it on the game's own units.
	ATKAura int `json:"atk_aura,omitempty"`
	// Activated marks a unit whose Mỗi lượt effect was activated this turn; reset at its
	// owner's turn start.
	Activated bool `json:"activated,omitempty"`
}

// MaxATK caps a monster's effective ATK.
const MaxATK = 99

// EffectiveATK is the card's ATK plus the unit's stored bonus, capped at MaxATK. Battle uses
// Game.effectiveATK, which adds the Trên sân aura on top.
func (u *Unit) EffectiveATK() int {
	return min(u.Card.ATK+u.ATKBonus, MaxATK)
}

type EventType string

const (
	EvGameStart    EventType = "game_start"
	EvFirstPlayer  EventType = "first_player"
	EvDraw         EventType = "draw"
	EvTurnStart    EventType = "turn_start"
	EvSummon       EventType = "summon"
	EvCost         EventType = "cost"      // a summon's HP cost was paid; Amount is the HP, Detail "hp"
	EvSacrifice    EventType = "sacrifice" // a monster left the field to pay a summon; Slot is its slot
	EvChangeStance EventType = "change_stance"
	EvAttack       EventType = "attack"
	EvDamage       EventType = "damage"
	EvDestroy      EventType = "destroy"
	EvSelfDestruct EventType = "self_destruct" // a monster destroys itself; Detail is the condition, a destroy follows
	EvPhaseStart   EventType = "phase_start"
	EvPhaseEnd     EventType = "phase_end"
	EvToBattle     EventType = "to_battle"
	EvEndBattle    EventType = "end_battle"
	EvEndTurn      EventType = "end_turn"
	EvDiscard      EventType = "discard"
	EvEffect       EventType = "effect"
	EvActivate     EventType = "activate" // a player activated an effect; Slot for a field monster, Detail "grave:<idx>" for a graveyard card
	EvBuff         EventType = "buff"     // a field monster gained ATK; Amount is the ATK gained, Detail "atk", Slot its slot
	EvDecision     EventType = "decision" // Detail "open" when a decision opens, else the chosen option id
	EvGameOver     EventType = "game_over"
	EvShuffle      EventType = "shuffle"   // a player's deck was shuffled; no card
	EvCoinToss     EventType = "coin_toss" // player = the toss winner, who chooses the order
	EvOrder        EventType = "order"     // the toss winner chose; Detail "first" or "second"
)

// ChoiceOption is one answer to a pending decision.
type ChoiceOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Decision is an open choice an effect asked a player to make. It is public unless Private: then the seat that does not decide sees no options.
type Decision struct {
	Decider PlayerID `json:"decider"`
	Card    Card     `json:"card"`
	// Trigger is the effect that offered the decision, so two decisions of one card differ.
	Trigger string         `json:"trigger,omitempty"`
	Options []ChoiceOption `json:"options"`
	// Private hides Options from the seat that does not decide (it sees an empty list).
	Private bool `json:"private,omitempty"`
	// Step is where a multi-step decision is; it may name a hidden card, so it is never serialised.
	Step string `json:"-"`
}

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
	// Trigger is the keyword id of the effect that asked, on decision events only, so an
	// answer is matched to the decision it closed when one card opens several.
	Trigger string `json:"trigger,omitempty"`
	// Label is the chosen option's label, on a decision answer event only, so both seats can
	// name the choice even when the options were private.
	Label string `json:"label,omitempty"`
	// From is "deck" on the summon event of a card an effect took from the deck (EFX-006),
	// so the UI flies it from the deck pile; empty everywhere else.
	From string `json:"from,omitempty"`
}

var (
	ErrNotYourTurn   = errors.New("not your turn")
	ErrIllegalAction = errors.New("illegal action")
	ErrGameOver      = errors.New("game over")
	ErrBadDeck       = errors.New("bad deck")
)
