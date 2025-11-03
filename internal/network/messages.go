package network

import (
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
)

// MessageType represents the type of network message
type MessageType string

const (
	MessageTypeHandshakeRequest  MessageType = "handshake_request"
	MessageTypeHandshakeResponse MessageType = "handshake_response"
	MessageTypeAction            MessageType = "action"
	MessageTypeStateSync         MessageType = "state_sync"
	MessageTypeGameEvent         MessageType = "game_event"
	MessageTypeError             MessageType = "error"
)

// Message is the base message structure
type Message struct {
	Type MessageType `json:"type"`
	Data interface{} `json:"data"`
}

// HandshakeRequest is sent by client to host with player name
type HandshakeRequest struct {
	PlayerName string `json:"player_name"`
}

// HandshakeResponse is sent by host to client with player index assignment
type HandshakeResponse struct {
	PlayerIndex uint8  `json:"player_index"`
	HostName    string `json:"host_name"`
	Success     bool   `json:"success"`
	Message     string `json:"message,omitempty"`
}

// ActionType represents different game actions
type ActionType string

const (
	ActionTypeSummon       ActionType = "summon"
	ActionTypeStanceChange ActionType = "stance_change"
	ActionTypeBattle       ActionType = "battle"
	ActionTypeEndBattle    ActionType = "end_battle"
	ActionTypeFinishTurn   ActionType = "finish_turn"
)

// ActionMessage represents a player action command
type ActionMessage struct {
	ActionType  ActionType `json:"action_type"`
	PlayerIndex uint8      `json:"player_index"`

	// Summon action fields
	HandIndex int                  `json:"hand_index,omitempty"`
	Stance    cardConstants.Stance `json:"stance,omitempty"`

	// Stance change action fields
	FieldIndex int `json:"field_index,omitempty"`

	// Battle action fields
	AttackerIndex int `json:"attacker_index,omitempty"`
	TargetIndex   int `json:"target_index,omitempty"` // -1 for direct attack
}

// SerializableFieldUnit represents a field unit for network transmission
type SerializableFieldUnit struct {
	Card             SerializableCard     `json:"card"`
	Stance           cardConstants.Stance `json:"stance"`
	HasAttacked      bool                 `json:"has_attacked"`
	StanceChanged    bool                 `json:"stance_changed"`
	SummonedThisTurn bool                 `json:"summoned_this_turn"`
}

// SerializableCard represents a card for network transmission
type SerializableCard struct {
	Name string `json:"name"`
	ATK  uint32 `json:"atk"`
	DEF  uint32 `json:"def"`
}

// CardFromModel converts a card model to serializable format
func CardFromModel(card *cardModel.Card) SerializableCard {
	if card == nil {
		return SerializableCard{}
	}
	return SerializableCard{
		Name: card.Name,
		ATK:  card.ATK,
		DEF:  card.DEF,
	}
}

// SerializablePlayerState represents player state for network transmission
type SerializablePlayerState struct {
	Name         string                  `json:"name"`
	HP           uint32                  `json:"hp"`
	DeckCount    int                     `json:"deck_count"`
	HandCount    int                     `json:"hand_count"`
	Hand         []SerializableCard      `json:"hand,omitempty"` // Only for own player
	Field        []SerializableFieldUnit `json:"field"`
	DiscardCount int                     `json:"discard_count"`
	IsTurn       bool                    `json:"is_turn"`
}

// StateSyncMessage represents full game state synchronization
type StateSyncMessage struct {
	TurnCount          uint16                    `json:"turn_count"`
	CurrentPlayerIndex uint8                     `json:"current_player_index"`
	BattleLocked       bool                      `json:"battle_locked"`
	GameOver           bool                      `json:"game_over"`
	WinnerIndex        *uint8                    `json:"winner_index,omitempty"`
	WinnerReason       string                    `json:"winner_reason,omitempty"`
	Players            []SerializablePlayerState `json:"players"`
	Logs               []string                  `json:"logs,omitempty"`
}

// GameEventMessage represents game events (log entries, turn changes)
type GameEventMessage struct {
	EventType string   `json:"event_type"` // "log", "turn_change", "game_over"
	Message   string   `json:"message"`
	Logs      []string `json:"logs,omitempty"`
}

// ErrorMessage represents error notifications
type ErrorMessage struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
