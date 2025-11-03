package network

import (
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
	playerModel "card-fight/internal/core/player/models"
	gameConstants "card-fight/internal/game/constants"
	gameModel "card-fight/internal/game/models"
	"encoding/json"
	"fmt"
	"net"
)

// Client represents the client that connects to the host
type Client struct {
	conn        *Connection
	game        *gameModel.GameState
	playerIndex uint8
	playerName  string
	hostName    string
	stateChan   chan *StateSyncMessage
	errorChan   chan error
}

// ConnectToHost connects to a host server
func ConnectToHost(address string, playerName string) (*Client, error) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to host: %w", err)
	}

	client := &Client{
		conn:       NewConnection(conn),
		playerName: playerName,
		stateChan:  make(chan *StateSyncMessage, 10),
		errorChan:  make(chan error, 10),
	}

	// Initialize empty game state (will be populated during handshake)
	client.game = &gameModel.GameState{}
	client.game.WithDebug(false)
	client.game.AddPlayer(playerModel.NewPlayer("Player 1", gameConstants.DEFAULT_HP).WithDefaultDeck(true))
	client.game.AddPlayer(playerModel.NewPlayer("Player 2", gameConstants.DEFAULT_HP).WithDefaultDeck(true))

	// Perform handshake
	if err := client.performHandshake(); err != nil {
		client.conn.Close()
		return nil, fmt.Errorf("handshake failed: %w", err)
	}

	// Start receiving messages
	go client.receiveMessages()

	return client, nil
}

// performHandshake performs the initial handshake with the host
func (c *Client) performHandshake() error {
	// Send handshake request
	request := &Message{
		Type: MessageTypeHandshakeRequest,
		Data: HandshakeRequest{
			PlayerName: c.playerName,
		},
	}

	if err := c.conn.SendMessage(request); err != nil {
		return err
	}

	// Wait for handshake response
	msg, err := c.conn.ReceiveMessage()
	if err != nil {
		return err
	}

	if msg.Type != MessageTypeHandshakeResponse {
		return fmt.Errorf("expected handshake response, got %s", msg.Type)
	}

	// Extract response
	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		return err
	}
	var response HandshakeResponse
	if err := json.Unmarshal(dataBytes, &response); err != nil {
		return err
	}

	if !response.Success {
		return fmt.Errorf("handshake failed: %s", response.Message)
	}

	c.playerIndex = response.PlayerIndex
	c.hostName = response.HostName

	// Set player names (game already has two players from NewGame)
	if p0, ok := c.game.GetPlayerAt(0); ok {
		p0.WithName(c.hostName)
	}
	if p1, ok := c.game.GetPlayerAt(1); ok {
		p1.WithName(c.playerName)
	}

	return nil
}

// receiveMessages receives messages from the host in a goroutine
func (c *Client) receiveMessages() {
	for {
		msg, err := c.conn.ReceiveMessage()
		if err != nil {
			c.errorChan <- err
			return
		}

		switch msg.Type {
		case MessageTypeStateSync:
			dataBytes, err := json.Marshal(msg.Data)
			if err != nil {
				c.errorChan <- err
				continue
			}
			var state StateSyncMessage
			if err := json.Unmarshal(dataBytes, &state); err != nil {
				c.errorChan <- err
				continue
			}
			c.stateChan <- &state

		case MessageTypeError:
			dataBytes, err := json.Marshal(msg.Data)
			if err != nil {
				c.errorChan <- err
				continue
			}
			var errorMsg ErrorMessage
			if err := json.Unmarshal(dataBytes, &errorMsg); err != nil {
				c.errorChan <- err
				continue
			}
			c.errorChan <- fmt.Errorf("server error: %s", errorMsg.Error)

		case MessageTypeGameEvent:
			// Handle game events if needed
		}
	}
}

// SendAction sends an action to the host
func (c *Client) SendAction(action *ActionMessage) error {
	action.PlayerIndex = c.playerIndex
	msg := &Message{
		Type: MessageTypeAction,
		Data: action,
	}
	return c.conn.SendMessage(msg)
}

// WaitForState waits for and returns the next state update
func (c *Client) WaitForState() (*StateSyncMessage, error) {
	select {
	case state := <-c.stateChan:
		return state, nil
	case err := <-c.errorChan:
		return nil, err
	}
}

// ApplyState applies a state update to the local game state
func (c *Client) ApplyState(state *StateSyncMessage) error {
	// Update game state from sync message
	c.game.SetTurnCount(state.TurnCount)

	// Set current player turn states directly
	// This is a simplified approach - we sync the turn state from the server
	if p0, ok := c.game.GetPlayerAt(0); ok {
		p0.HasTurn(state.CurrentPlayerIndex == 0)
	}
	if p1, ok := c.game.GetPlayerAt(1); ok {
		p1.HasTurn(state.CurrentPlayerIndex == 1)
	}

	// Sync current player index by checking if we need to advance
	// Since we can't directly set currentPlayerIndex, we'll advance if needed
	currentIdx := c.game.GetCurrentPlayerIndex()
	if currentIdx != state.CurrentPlayerIndex {
		// Only advance if we're not already at the right index
		// This should only happen once at game start
		if currentIdx == 0 && state.CurrentPlayerIndex == 1 {
			c.game.AdvanceNextPlayer()
		} else if currentIdx == 1 && state.CurrentPlayerIndex == 0 {
			c.game.AdvanceNextPlayer()
		}
	}

	if state.BattleLocked {
		c.game.LockBattlePhase()
	} else {
		c.game.UnlockBattlePhase()
	}

	if state.GameOver && state.WinnerIndex != nil {
		winner, ok := c.game.GetPlayerAt(*state.WinnerIndex)
		if ok {
			c.game.DeclareWinner(winner, state.WinnerReason)
		}
	}

	// Update players
	for i, playerState := range state.Players {
		p, ok := c.game.GetPlayerAt(uint8(i))
		if !ok {
			continue
		}

		// Update basic info
		p.WithName(playerState.Name)
		p.WithHP(playerState.HP)
		p.HasTurn(playerState.IsTurn)

		// Update deck count (we can't modify deck directly, but we can track)
		// For now, we'll just note the count - actual deck management stays on server

		// Update hand (only for own player)
		if uint8(i) == c.playerIndex {
			// Clear current hand and rebuild from state
			// Note: This is simplified - in a full implementation, we'd need to sync card instances
			// For now, we'll keep the hand from when cards were drawn locally
		}

		// Update field
		field := p.GetField()
		// Clear existing field
		for len(field) > 0 {
			p.RemoveCardFromFieldAt(0)
		}

		// Add cards from state
		for _, unitState := range playerState.Field {
			// Find or create card
			card := c.findOrCreateCard(unitState.Card.Name, unitState.Card.ATK, unitState.Card.DEF)
			if card != nil {
				p.AddCardToFieldWithStance(card, unitState.Stance)
				// Update field unit flags
				field = p.GetField()
				if len(field) > 0 {
					lastIdx := len(field) - 1
					field[lastIdx].HasAttacked = unitState.HasAttacked
					field[lastIdx].StanceChanged = unitState.StanceChanged
					field[lastIdx].SummonedThisTurn = unitState.SummonedThisTurn
				}
			}
		}

		// Update logs (we can't directly set log, but we can track it)
		// Logs are displayed from state sync, not stored locally
	}

	return nil
}

// findOrCreateCard finds a card in the player's hand or creates a new one
func (c *Client) findOrCreateCard(name string, atk, def uint32) *cardModel.Card {
	// Try to find in hand first
	for _, p := range c.game.GetPlayers() {
		hand := p.GetHand()
		for _, card := range hand {
			if card.Name == name && card.ATK == atk && card.DEF == def {
				return card
			}
		}
	}

	// Create new card if not found
	return &cardModel.Card{
		Name: name,
		ATK:  atk,
		DEF:  def,
	}
}

// GetGame returns the local game state
func (c *Client) GetGame() *gameModel.GameState {
	return c.game
}

// GetPlayerIndex returns the client's player index
func (c *Client) GetPlayerIndex() uint8 {
	return c.playerIndex
}

// IsMyTurn returns whether it's the client's turn
func (c *Client) IsMyTurn() bool {
	return c.game.GetCurrentPlayerIndex() == c.playerIndex
}

// Close closes the client connection
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Helper functions for creating actions
func (c *Client) CreateSummonAction(handIndex int, stance cardConstants.Stance) *ActionMessage {
	return &ActionMessage{
		ActionType: ActionTypeSummon,
		HandIndex:  handIndex,
		Stance:     stance,
	}
}

func (c *Client) CreateStanceChangeAction(fieldIndex int) *ActionMessage {
	return &ActionMessage{
		ActionType: ActionTypeStanceChange,
		FieldIndex: fieldIndex,
	}
}

func (c *Client) CreateBattleAction(attackerIndex int, targetIndex int) *ActionMessage {
	return &ActionMessage{
		ActionType:    ActionTypeBattle,
		AttackerIndex: attackerIndex,
		TargetIndex:   targetIndex,
	}
}

func (c *Client) CreateEndBattleAction() *ActionMessage {
	return &ActionMessage{
		ActionType: ActionTypeEndBattle,
	}
}

func (c *Client) CreateFinishTurnAction() *ActionMessage {
	return &ActionMessage{
		ActionType: ActionTypeFinishTurn,
	}
}
