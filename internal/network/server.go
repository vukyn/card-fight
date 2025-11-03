package network

import (
	"bufio"
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
	playerModel "card-fight/internal/core/player/models"
	gameConstants "card-fight/internal/game/constants"
	gameModel "card-fight/internal/game/models"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"sync"
)

// Server represents the host game server
type Server struct {
	listener      net.Listener
	conn          *Connection
	game          *gameModel.GameState
	clientReady   bool
	mu            sync.Mutex
	hostName      string
	clientName    string
	actionChan    chan *ActionMessage
	stateSyncChan chan *StateSyncMessage
	errorChan     chan error
}

// NewServer creates a new server instance
func NewServer(port string, hostName string) (*Server, error) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, fmt.Errorf("failed to start server: %w", err)
	}

	game := &gameModel.GameState{}
	game.WithDebug(false)
	game.AddPlayer(playerModel.NewPlayer("Player 1", gameConstants.DEFAULT_HP).WithDefaultDeck(true))
	game.AddPlayer(playerModel.NewPlayer("Player 2", gameConstants.DEFAULT_HP).WithDefaultDeck(true))

	return &Server{
		listener:      listener,
		game:          game,
		hostName:      hostName,
		actionChan:    make(chan *ActionMessage, 10),
		stateSyncChan: make(chan *StateSyncMessage, 10),
		errorChan:     make(chan error, 10),
	}, nil
}

// StartServer starts the server and waits for a client connection
func (s *Server) StartServer() error {
	fmt.Printf("Server listening on port %d\n", s.listener.Addr().(*net.TCPAddr).Port)
	fmt.Println("Waiting for client to connect...")

	conn, err := s.listener.Accept()
	if err != nil {
		return fmt.Errorf("failed to accept connection: %w", err)
	}

	s.conn = NewConnection(conn)
	fmt.Println("Client connected:", s.conn.GetRemoteAddr())

	// Handle handshake
	if err := s.handleHandshake(); err != nil {
		s.conn.Close()
		return fmt.Errorf("handshake failed: %w", err)
	}

	// Initialize game after handshake
	s.initializeGame()

	return nil
}

// handleHandshake handles the initial handshake with the client
func (s *Server) handleHandshake() error {
	// Wait for handshake request
	msg, err := s.conn.ReceiveMessage()
	if err != nil {
		return err
	}

	if msg.Type != MessageTypeHandshakeRequest {
		return fmt.Errorf("expected handshake request, got %s", msg.Type)
	}

	// Extract client name
	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		return err
	}
	var handshakeReq HandshakeRequest
	if err := json.Unmarshal(dataBytes, &handshakeReq); err != nil {
		return err
	}
	s.clientName = handshakeReq.PlayerName

	// Send handshake response
	response := &Message{
		Type: MessageTypeHandshakeResponse,
		Data: HandshakeResponse{
			PlayerIndex: 1, // Client is player 1 (host is player 0)
			HostName:    s.hostName,
			Success:     true,
		},
	}

	if err := s.conn.SendMessage(response); err != nil {
		return err
	}

	s.clientReady = true
	return nil
}

// initializeGame initializes the game with both players
func (s *Server) initializeGame() {
	// Set host as player 0
	if p0, ok := s.game.GetPlayerAt(0); ok {
		p0.WithName(s.hostName)
	}

	// Set client as player 1
	if p1, ok := s.game.GetPlayerAt(1); ok {
		p1.WithName(s.clientName)
	}

	// Draw first hands
	for _, p := range s.game.GetPlayers() {
		p.DrawFirstHand()
	}

	// Coin toss to decide first turn (using math/rand directly to avoid import cycle)
	isHeads := rand.IntN(2) == 0
	if !isHeads {
		s.game.AdvanceNextPlayer()
	}
	if p0, ok := s.game.GetPlayerAt(0); ok {
		p0.HasTurn(isHeads)
	}
	if p1, ok := s.game.GetPlayerAt(1); ok {
		p1.HasTurn(!isHeads)
	}

	if cur := s.game.GetCurrentPlayer(); cur != nil {
		s.game.AddLog(fmt.Sprintf("Coin toss: %s starts", cur.GetName()))
	}

	s.game.SetTurnCount(1)
}

// StartGameLoop starts the game loop for network mode
func (s *Server) StartGameLoop(reader *bufio.Reader) {
	// Start goroutine to receive actions from client
	go s.receiveActions()

	// Main game loop
	for {
		if s.game.IsGameOver() {
			break
		}

		// Check if it's host's turn (player 0)
		if s.game.GetCurrentPlayerIndex() == 0 {
			// Host plays locally
			s.processHostTurn(reader)
		} else {
			// Client's turn - wait for action
			s.processClientTurn()
		}

		// Send state update after each action
		s.BroadcastState()
	}
}

// processHostTurn processes the host's turn (local input)
func (s *Server) processHostTurn(reader *bufio.Reader) {
	// This will be integrated with the game loop in game.go
	// For now, we'll handle it in the game.go integration
}

// processClientTurn waits for and processes client actions
func (s *Server) processClientTurn() {
	// Wait for action from client
	select {
	case action := <-s.actionChan:
		s.processAction(action)
	case err := <-s.errorChan:
		log.Printf("Error receiving action: %v", err)
		return
	}
}

// receiveActions receives actions from the client in a goroutine
func (s *Server) receiveActions() {
	for {
		msg, err := s.conn.ReceiveMessage()
		if err != nil {
			s.errorChan <- err
			return
		}

		if msg.Type == MessageTypeAction {
			dataBytes, err := json.Marshal(msg.Data)
			if err != nil {
				s.errorChan <- err
				continue
			}
			var action ActionMessage
			if err := json.Unmarshal(dataBytes, &action); err != nil {
				s.errorChan <- err
				continue
			}
			s.actionChan <- &action
		}
	}
}

// processAction processes a player action
func (s *Server) processAction(action *ActionMessage) error {
	// Validate it's the current player's turn
	if s.game.GetCurrentPlayerIndex() != action.PlayerIndex {
		return s.sendError("Not your turn")
	}

	cur := s.game.GetCurrentPlayer()
	if cur == nil {
		return s.sendError("Invalid player")
	}

	switch action.ActionType {
	case ActionTypeSummon:
		return s.processSummonAction(action, cur)
	case ActionTypeStanceChange:
		return s.processStanceChangeAction(action, cur)
	case ActionTypeBattle:
		return s.processBattleAction(action, cur)
	case ActionTypeEndBattle:
		return s.processEndBattleAction()
	case ActionTypeFinishTurn:
		return s.processFinishTurnAction()
	default:
		return s.sendError("Unknown action type")
	}
}

// processSummonAction processes a summon action
func (s *Server) processSummonAction(action *ActionMessage, cur *playerModel.Player) error {
	hand := cur.GetHand()
	if action.HandIndex < 0 || action.HandIndex >= len(hand) {
		return s.sendError("Invalid hand index")
	}

	if !cur.CanSummon() {
		return s.sendError("Cannot summon")
	}

	card := cur.RemoveCardFromHandAt(action.HandIndex)
	if card == nil {
		return s.sendError("Failed to remove card from hand")
	}

	if !cur.AddCardToFieldWithStance(card, action.Stance) {
		cur.AddCardToHand(card) // rollback
		return s.sendError("Field full")
	}

	cur.MarkSummoned()
	s.game.AddLog(fmt.Sprintf("%s summoned %s at stance %s", cur.GetName(), card.Name, cardConstants.StanceNames[action.Stance]))
	return nil
}

// processStanceChangeAction processes a stance change action
func (s *Server) processStanceChangeAction(action *ActionMessage, cur *playerModel.Player) error {
	field := cur.GetField()
	if action.FieldIndex < 0 || action.FieldIndex >= len(field) {
		return s.sendError("Invalid field index")
	}

	unit := &field[action.FieldIndex]
	if unit.SummonedThisTurn || unit.StanceChanged {
		return s.sendError("Cannot change stance for this card")
	}

	if unit.Stance == cardConstants.StanceAttack {
		unit.Stance = cardConstants.StanceDefense
	} else {
		unit.Stance = cardConstants.StanceAttack
	}
	unit.StanceChanged = true

	s.game.AddLog(fmt.Sprintf("%s changed stance of %s to %s", cur.GetName(), unit.Card.Name, cardConstants.StanceNames[unit.Stance]))
	return nil
}

// processBattleAction processes a battle action
func (s *Server) processBattleAction(action *ActionMessage, cur *playerModel.Player) error {
	if s.game.IsFirstTurn() || s.game.IsBattleLocked() {
		return s.sendError("Cannot battle now")
	}

	field := cur.GetField()
	if action.AttackerIndex < 0 || action.AttackerIndex >= len(field) {
		return s.sendError("Invalid attacker index")
	}

	attackerUnit := field[action.AttackerIndex]
	if attackerUnit.Stance != cardConstants.StanceAttack || attackerUnit.HasAttacked {
		return s.sendError("Invalid attacker")
	}

	next := s.game.GetNextPlayer()
	oppField := next.GetField()

	if action.TargetIndex == -1 {
		// Direct attack
		if len(oppField) > 0 {
			return s.sendError("Cannot direct attack when opponent has field cards")
		}
		next.ReduceHP(attackerUnit.Card.ATK)
		s.game.AddLog(fmt.Sprintf("Direct attack: %s dealt %d to %s", cur.GetName(), attackerUnit.Card.ATK, next.GetName()))
	} else {
		// Attack target
		if action.TargetIndex < 0 || action.TargetIndex >= len(oppField) {
			return s.sendError("Invalid target index")
		}

		targetUnit := oppField[action.TargetIndex]

		// Mutual destruction check
		if targetUnit.Stance == cardConstants.StanceAttack && attackerUnit.Card.ATK == targetUnit.Card.ATK {
			if card := next.RemoveCardFromFieldAt(action.TargetIndex); card != nil {
				next.AddCardToDiscard(card)
				s.game.AddLog(fmt.Sprintf("Mutual destruction: %s's %s destroyed", next.GetName(), card.Name))
			}
			if card := cur.RemoveCardFromFieldAt(action.AttackerIndex); card != nil {
				cur.AddCardToDiscard(card)
				s.game.AddLog(fmt.Sprintf("Mutual destruction: %s's %s destroyed", cur.GetName(), card.Name))
			}
		} else {
			damage := resolveBattle(attackerUnit.Card, targetUnit.Card, targetUnit.Stance)
			if damage > 0 {
				next.ReduceHP(uint32(damage))
				s.game.AddLog(fmt.Sprintf("%s dealt %d to %s", cur.GetName(), damage, next.GetName()))
				if card := next.RemoveCardFromFieldAt(action.TargetIndex); card != nil {
					next.AddCardToDiscard(card)
					s.game.AddLog(fmt.Sprintf("%s moved %s to discard", next.GetName(), card.Name))
				}
			} else if damage < 0 {
				cur.ReduceHP(uint32(-damage))
				if targetUnit.Stance == cardConstants.StanceAttack {
					if card := cur.RemoveCardFromFieldAt(action.AttackerIndex); card != nil {
						cur.AddCardToDiscard(card)
						s.game.AddLog(fmt.Sprintf("%s took %d recoil damage and %s was destroyed", cur.GetName(), -damage, card.Name))
					}
				} else {
					s.game.AddLog(fmt.Sprintf("%s took %d recoil damage", cur.GetName(), -damage))
				}
			} else {
				s.game.AddLog("Battle resulted in 0 damage")
			}
		}
	}

	// Mark attacker as attacked (if not destroyed)
	if action.AttackerIndex < len(cur.GetField()) {
		field[action.AttackerIndex].HasAttacked = true
	}

	// Check for game over
	if cur.GetHP() == 0 {
		s.game.DeclareWinner(next, "hp")
	} else if next.GetHP() == 0 {
		s.game.DeclareWinner(cur, "hp")
	}

	return nil
}

// processEndBattleAction processes an end battle action
func (s *Server) processEndBattleAction() error {
	if s.game.IsBattleLocked() || s.game.IsFirstTurn() {
		return s.sendError("Cannot end battle phase")
	}

	cur := s.game.GetCurrentPlayer()
	field := cur.GetField()
	if len(field) == 0 {
		return s.sendError("Cannot end battle: no cards on field")
	}

	// Check if any card has attacked
	hasAttacked := false
	for _, u := range field {
		if u.Stance == cardConstants.StanceAttack && u.HasAttacked {
			hasAttacked = true
			break
		}
	}
	if !hasAttacked {
		return s.sendError("Cannot end battle: no attacks made")
	}

	s.game.LockBattlePhase()
	s.game.AddLog(fmt.Sprintf("Turn %d: %s ended Battle Phase", s.game.GetTurnCount(), cur.GetName()))
	return nil
}

// processFinishTurnAction processes a finish turn action
func (s *Server) processFinishTurnAction() error {
	if !s.game.IsBattleLocked() && !s.game.IsFirstTurn() {
		cur := s.game.GetCurrentPlayer()
		field := cur.GetField()
		// Check if battle phase should have ended
		if len(field) > 0 {
			canEnd := false
			for _, u := range field {
				if u.Stance == cardConstants.StanceAttack && u.HasAttacked {
					canEnd = true
					break
				}
			}
			if canEnd {
				return s.sendError("Must end battle phase first")
			}
		}
	}

	cur := s.game.GetCurrentPlayer()
	cur.ResetTurnFlags()
	s.game.UnlockBattlePhase()
	s.game.IncreaseTurnCount()
	s.game.AdvanceNextPlayer()
	s.game.AddLog(fmt.Sprintf("Turn %d: %s takes turn", s.game.GetTurnCount(), s.game.GetCurrentPlayer().GetName()))

	// Draw card for next player
	next := s.game.GetCurrentPlayer()
	card := next.DrawCard()
	if card == nil {
		s.game.DeclareWinner(cur, "deck-out")
		return nil
	}
	next.AddCardToHand(card)
	s.game.AddLog(fmt.Sprintf("Turn %d: %s draws %s", s.game.GetTurnCount(), next.GetName(), card.Name))

	return nil
}

// sendError sends an error message to the client
func (s *Server) sendError(msg string) error {
	errorMsg := &Message{
		Type: MessageTypeError,
		Data: ErrorMessage{
			Error:   msg,
			Message: msg,
		},
	}
	return s.conn.SendMessage(errorMsg)
}

// BroadcastState sends the current game state to the client (public method)
func (s *Server) BroadcastState() {
	stateMsg := s.createStateSyncMessage()
	msg := &Message{
		Type: MessageTypeStateSync,
		Data: stateMsg,
	}
	s.conn.SendMessage(msg)
}

// createStateSyncMessage creates a state sync message from current game state
func (s *Server) createStateSyncMessage() *StateSyncMessage {
	players := make([]SerializablePlayerState, 2)

	for i := 0; i < 2; i++ {
		p, _ := s.game.GetPlayerAt(uint8(i))
		field := p.GetField()
		serializedField := make([]SerializableFieldUnit, len(field))
		for j, unit := range field {
			serializedField[j] = SerializableFieldUnit{
				Card:             CardFromModel(unit.Card),
				Stance:           unit.Stance,
				HasAttacked:      unit.HasAttacked,
				StanceChanged:    unit.StanceChanged,
				SummonedThisTurn: unit.SummonedThisTurn,
			}
		}

		players[i] = SerializablePlayerState{
			Name:         p.GetName(),
			HP:           p.GetHP(),
			DeckCount:    p.GetDeck().Count(),
			HandCount:    len(p.GetHand()),
			Field:        serializedField,
			DiscardCount: len(p.GetDiscard()),
			IsTurn:       p.IsTurn(),
		}
	}

	var winnerIndex *uint8
	if s.game.IsGameOver() {
		idx := s.game.GetCurrentPlayerIndex()
		winnerIndex = &idx
	}

	return &StateSyncMessage{
		TurnCount:          s.game.GetTurnCount(),
		CurrentPlayerIndex: s.game.GetCurrentPlayerIndex(),
		BattleLocked:       s.game.IsBattleLocked(),
		GameOver:           s.game.IsGameOver(),
		WinnerIndex:        winnerIndex,
		WinnerReason:       "", // Will be set if game over
		Players:            players,
		Logs:               s.game.GetLog(),
	}
}

// GetGame returns the game state (for integration with game.go)
func (s *Server) GetGame() *gameModel.GameState {
	return s.game
}

// Close closes the server connection
func (s *Server) Close() error {
	if s.listener != nil {
		s.listener.Close()
	}
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// resolveBattle resolves battle damage (duplicated from game package to avoid import cycle)
func resolveBattle(attacker *cardModel.Card, defender *cardModel.Card, stance cardConstants.Stance) int32 {
	attackerATK := attacker.ATK
	defenderATK := defender.ATK
	if stance == cardConstants.StanceDefense {
		defenderATK = defender.DEF
	}
	return int32(attackerATK - defenderATK)
}
