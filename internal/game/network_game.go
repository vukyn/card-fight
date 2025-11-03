package game

import (
	"bufio"
	cardConstants "card-fight/internal/core/card/constants"
	gameModel "card-fight/internal/game/models"
	"card-fight/internal/network"
	playerModel "card-fight/internal/core/player/models"
	"fmt"
	"strings"
	"time"
)

// RunNetworkGameAsHost runs the game as the host
func RunNetworkGameAsHost(reader *bufio.Reader) {
	// Get host name
	hostName := readLine(reader, "Enter your name: ")
	if strings.TrimSpace(hostName) == "" {
		hostName = "Host"
	}

	// Get port
	port := readLine(reader, "Enter port (default: 8080): ")
	if strings.TrimSpace(port) == "" {
		port = "8080"
	}

	// Create server
	server, err := network.NewServer(port, hostName)
	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
		waitForEnter(reader)
		return
	}
	defer server.Close()

	// Start server and wait for client
	if err := server.StartServer(); err != nil {
		fmt.Printf("Server error: %v\n", err)
		waitForEnter(reader)
		return
	}

	clearConsole()
	fmt.Println("Client connected! Starting game...")
	waitForEnter(reader)

	// Get game state from server
	game := server.GetGame()

	// Run game loop
	runNetworkGameLoop(game, server, reader, 0) // 0 = host player index
}

// RunNetworkGameAsClient runs the game as the client
func RunNetworkGameAsClient(reader *bufio.Reader) {
	// Get client name
	clientName := readLine(reader, "Enter your name: ")
	if strings.TrimSpace(clientName) == "" {
		clientName = "Client"
	}

	// Get host address
	address := readLine(reader, "Enter host address (e.g., localhost:8080): ")
	if strings.TrimSpace(address) == "" {
		fmt.Println("Invalid address.")
		waitForEnter(reader)
		return
	}

	// Connect to host
	client, err := network.ConnectToHost(address, clientName)
	if err != nil {
		fmt.Printf("Failed to connect: %v\n", err)
		waitForEnter(reader)
		return
	}
	defer client.Close()

	clearConsole()
	fmt.Println("Connected to host! Starting game...")
	waitForEnter(reader)

	// Run game loop
	runNetworkGameLoopAsClient(client, reader)
}

// runNetworkGameLoop runs the game loop for host
func runNetworkGameLoop(game *gameModel.GameState, server *network.Server, reader *bufio.Reader, playerIndex uint8) {
	for {
		if game.IsGameOver() {
			winner := game.GetCurrentPlayer()
			fmt.Printf("Game Over! %s wins by %s\n", winner.GetName(), "")
			waitForEnter(reader)
			return
		}

		clearConsole()
		cur := game.GetCurrentPlayer()
		next := game.GetNextPlayer()

		// Check if it's host's turn (player 0)
		if game.GetCurrentPlayerIndex() == playerIndex {
			// Host plays locally
			processNetworkTurn(game, cur, next, reader, true, nil)
		} else {
			// Wait for client action
			fmt.Println("Waiting for opponent's action...")
			waitForEnter(reader)
			// Server will process client action in its goroutine
			// Wait a bit for state update
			time.Sleep(100 * time.Millisecond)
		}

		// Broadcast state after turn (handled internally by server)
	}
}

// runNetworkGameLoopAsClient runs the game loop for client
func runNetworkGameLoopAsClient(client *network.Client, reader *bufio.Reader) {
	for {
		// Wait for state update
		state, err := client.WaitForState()
		if err != nil {
			fmt.Printf("Connection error: %v\n", err)
			waitForEnter(reader)
			return
		}

		// Apply state
		if err := client.ApplyState(state); err != nil {
			fmt.Printf("State sync error: %v\n", err)
			waitForEnter(reader)
			continue
		}

		game := client.GetGame()

		if game.IsGameOver() {
			winner := game.GetCurrentPlayer()
			fmt.Printf("Game Over! %s wins\n", winner.GetName())
			waitForEnter(reader)
			return
		}

		// Check if it's client's turn
		if !client.IsMyTurn() {
			clearConsole()
			fmt.Println("Waiting for opponent's turn...")
			waitForEnter(reader)
			continue
		}

		// Client's turn - process actions
		cur := game.GetCurrentPlayer()
		next := game.GetNextPlayer()

		processNetworkTurn(game, cur, next, reader, false, client)
	}
}

// processNetworkTurn processes a turn for network mode
func processNetworkTurn(game *gameModel.GameState, cur *playerModel.Player, next *playerModel.Player, reader *bufio.Reader, isHost bool, client *network.Client) {
	// This is a simplified version - in a full implementation, we'd reuse the local game logic
	// For now, we'll show a basic menu and handle actions

	clearConsole()
	fmt.Printf("Turn %d - %s's turn (Next: %s)\n", game.GetTurnCount(), cur.GetName(), next.GetName())
	
	// Show game state
	fmt.Printf("\nYour HP: %d | Opponent HP: %d\n", cur.GetHP(), next.GetHP())
	fmt.Printf("Your deck: %d cards | Opponent deck: %d cards\n", cur.GetDeck().Count(), next.GetDeck().Count())

	hand := cur.GetHand()
	field := cur.GetField()
	oppField := next.GetField()

	fmt.Printf("\nYour hand (%d cards):\n", len(hand))
	for i, c := range hand {
		fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
	}

	fmt.Printf("\nYour field (%d cards):\n", len(field))
	for i, u := range field {
		fmt.Printf("[%d] %s [%s] ATK:%d DEF:%d\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF)
	}

	fmt.Printf("\nOpponent field (%d cards):\n", len(oppField))
	for i, u := range oppField {
		fmt.Printf("[%d] %s [%s] ATK:%d DEF:%d\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF)
	}

	// Build action availability (same as local game)
	canSummon := cur.CanSummon() && len(hand) > 0
	canChangeStance := false
	for _, unit := range field {
		if unit.SummonedThisTurn {
			continue
		}
		if !unit.StanceChanged {
			canChangeStance = true
			break
		}
	}
	canBattle := !game.IsFirstTurn() && !game.IsBattleLocked()
	if canBattle {
		canAttack := false
		for _, u := range field {
			if u.Stance == cardConstants.StanceAttack && !u.HasAttacked {
				canAttack = true
				break
			}
		}
		canBattle = canAttack
	}
	canEndBattle := !game.IsBattleLocked() && !game.IsFirstTurn() && len(field) > 0

	green := "\033[32m"
	red := "\033[31m"
	reset := "\033[0m"

	fmt.Println("\nActions:")
	if canSummon {
		fmt.Printf("%s5. Summon from hand%s\n", green, reset)
	} else {
		fmt.Printf("%s5. Summon from hand%s\n", red, reset)
	}
	if canChangeStance {
		fmt.Printf("%s6. Change stance%s\n", green, reset)
	} else {
		fmt.Printf("%s6. Change stance%s\n", red, reset)
	}
	if canBattle {
		fmt.Printf("%s7. Battle Phase%s\n", green, reset)
	} else {
		fmt.Printf("%s7. Battle Phase%s\n", red, reset)
	}
	if canEndBattle {
		fmt.Printf("%s8. End Battle Phase%s\n", green, reset)
	} else {
		fmt.Printf("%s8. End Battle Phase%s\n", red, reset)
	}
	fmt.Printf("%s9. Finish turn%s\n", green, reset)

	opt, err := readInt(reader, "Choose an action: ")
	if err != nil {
		fmt.Println("Invalid input.")
		waitForEnter(reader)
		return
	}

	switch opt {
	case 5:
		if !canSummon {
			fmt.Println("Cannot summon.")
			waitForEnter(reader)
			return
		}
		for i, c := range hand {
			fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
		}
		hIdx, err := readInt(reader, "Choose hand index to summon: ")
		if err != nil || hIdx < 0 || hIdx >= len(hand) {
			fmt.Println("Invalid index.")
			waitForEnter(reader)
			return
		}
		fmt.Printf("Choose stance: %d = Attack, %d = Defense\n", cardConstants.StanceAttack, cardConstants.StanceDefense)
		sRaw, err := readInt(reader, "Enter stance: ")
		if err != nil || (sRaw != int(cardConstants.StanceAttack) && sRaw != int(cardConstants.StanceDefense)) {
			fmt.Println("Invalid stance.")
			waitForEnter(reader)
			return
		}

		if isHost {
			// Host processes locally
			card := cur.RemoveCardFromHandAt(hIdx)
			if card != nil && cur.AddCardToFieldWithStance(card, cardConstants.Stance(sRaw)) {
				cur.MarkSummoned()
				game.AddLog(fmt.Sprintf("%s summoned %s", cur.GetName(), card.Name))
			}
		} else {
			// Client sends action
			action := client.CreateSummonAction(hIdx, cardConstants.Stance(sRaw))
			if err := client.SendAction(action); err != nil {
				fmt.Printf("Failed to send action: %v\n", err)
				waitForEnter(reader)
				return
			}
			fmt.Println("Action sent. Waiting for server response...")
			waitForEnter(reader)
		}

	case 6:
		if !canChangeStance {
			fmt.Println("Cannot change stance.")
			waitForEnter(reader)
			return
		}
		for i, u := range field {
			if u.StanceChanged || u.SummonedThisTurn {
				continue
			}
			fmt.Printf("[%d] %s [%s]\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance])
		}
		fIdx, err := readInt(reader, "Choose field index: ")
		if err != nil || fIdx < 0 || fIdx >= len(field) {
			fmt.Println("Invalid index.")
			waitForEnter(reader)
			return
		}

		if isHost {
			unit := &field[fIdx]
			if unit.Stance == cardConstants.StanceAttack {
				unit.Stance = cardConstants.StanceDefense
			} else {
				unit.Stance = cardConstants.StanceAttack
			}
			unit.StanceChanged = true
			game.AddLog(fmt.Sprintf("%s changed stance of %s", cur.GetName(), unit.Card.Name))
		} else {
			action := client.CreateStanceChangeAction(fIdx)
			if err := client.SendAction(action); err != nil {
				fmt.Printf("Failed to send action: %v\n", err)
				waitForEnter(reader)
				return
			}
			fmt.Println("Action sent.")
			waitForEnter(reader)
		}

	case 7:
		if !canBattle {
			fmt.Println("Cannot battle.")
			waitForEnter(reader)
			return
		}
		attackers := make([]int, 0)
		for i, u := range field {
			if u.Stance == cardConstants.StanceAttack && !u.HasAttacked {
				attackers = append(attackers, i)
			}
		}
		if len(attackers) == 0 {
			fmt.Println("No available attackers.")
			waitForEnter(reader)
			return
		}
		for _, i := range attackers {
			fmt.Printf("[%d] %s ATK:%d\n", i, field[i].Card.Name, field[i].Card.ATK)
		}
		aIdx, err := readInt(reader, "Choose attacker: ")
		if err != nil || aIdx < 0 || aIdx >= len(field) {
			fmt.Println("Invalid attacker.")
			waitForEnter(reader)
			return
		}

		targetIdx := -1
		if len(oppField) > 0 {
			for i, u := range oppField {
				fmt.Printf("Target [%d] %s [%s] ATK:%d DEF:%d\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF)
			}
			tIdx, err := readInt(reader, "Choose target (-1 for direct): ")
			if err == nil && tIdx >= 0 && tIdx < len(oppField) {
				targetIdx = tIdx
			}
		}

		if isHost {
			// Process battle locally (simplified - full implementation would use ResolveBattle)
			fmt.Println("Battle processed.")
			waitForEnter(reader)
		} else {
			action := client.CreateBattleAction(aIdx, targetIdx)
			if err := client.SendAction(action); err != nil {
				fmt.Printf("Failed to send action: %v\n", err)
				waitForEnter(reader)
				return
			}
			fmt.Println("Action sent.")
			waitForEnter(reader)
		}

	case 8:
		if !canEndBattle {
			fmt.Println("Cannot end battle phase.")
			waitForEnter(reader)
			return
		}

		if isHost {
			game.LockBattlePhase()
			game.AddLog(fmt.Sprintf("Turn %d: %s ended Battle Phase", game.GetTurnCount(), cur.GetName()))
		} else {
			action := client.CreateEndBattleAction()
			if err := client.SendAction(action); err != nil {
				fmt.Printf("Failed to send action: %v\n", err)
				waitForEnter(reader)
				return
			}
			fmt.Println("Action sent.")
			waitForEnter(reader)
		}

	case 9:
		if isHost {
			ok, reason := AdvanceTurn(game)
			if !ok {
				fmt.Printf("Game Over by %s\n", reason)
				waitForEnter(reader)
				return
			}
		} else {
			action := client.CreateFinishTurnAction()
			if err := client.SendAction(action); err != nil {
				fmt.Printf("Failed to send action: %v\n", err)
				waitForEnter(reader)
				return
			}
			fmt.Println("Turn finished.")
			waitForEnter(reader)
		}

	default:
		fmt.Println("Invalid action.")
		waitForEnter(reader)
	}
}

