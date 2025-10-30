package game

import (
	"bufio"
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
	player "card-fight/internal/core/player"
	cardData "card-fight/internal/data"
	gameConstants "card-fight/internal/game/constants"
	gameModel "card-fight/internal/game/models"
	"fmt"
	rand "math/rand/v2"
	"os"
	"strings"
	"time"
)

func init() {
	for _, card := range cardData.DefaultCardPool {
		if card.ATK > cardConstants.MAX_ATK {
			card.ATK = cardConstants.MAX_ATK
		}
		if card.DEF > cardConstants.MAX_DEF {
			card.DEF = cardConstants.MAX_DEF
		}
	}
}

// Init new game state
func NewGame(debug bool) *gameModel.GameState {
	game := new(gameModel.GameState).WithDebug(debug)
	game.AddPlayer(player.NewPlayer("Player 1", gameConstants.DEFAULT_HP).WithDefaultDeck(true))
	game.AddPlayer(player.NewPlayer("Player 2", gameConstants.DEFAULT_HP).WithDefaultDeck(true))
	return game
}

func RunGame(game *gameModel.GameState) {
	reader := bufio.NewReader(os.Stdin)

	for {
		clearConsole()
		fmt.Println("=== Card Fight ===")
		fmt.Println("1. Start game")
		fmt.Println("2. Exit")
		choice, err := readInt(reader, "Choose an option: ")
		if err != nil {
			fmt.Println("Invalid input. Please enter a number.")
			continue
		}

		switch choice {
		case 1: // Start game
		case 2:
			fmt.Println("Exiting...")
			time.Sleep(500 * time.Millisecond)
			os.Exit(0)
		default:
			fmt.Println("Invalid option. Try again.")
			waitForEnter(reader)
			continue
		}

		// Start game: input names for P1 and P2 using safe accessor
		for i := 0; i < 2; i++ {
			name := readLine(reader, fmt.Sprintf("Enter name for P%d: ", i+1))
			if strings.TrimSpace(name) == "" {
				fmt.Println("Name cannot be empty. Try again.")
				i--
				continue
			}
			if p, ok := game.GetPlayerAt(uint8(i)); ok {
				p.WithName(name)
				game.AddLog(fmt.Sprintf("Player %d assigned name %s", i+1, name))
			} else {
				fmt.Printf("Player index %d is invalid. Cannot assign name.\n", i)
			}
		}

		// Draw first hand for each player
		for _, p := range game.GetPlayers() {
			p.DrawFirstHand()
		}

		// Decide first turn by coin toss: heads -> P1, tails -> P2
		isHeads := CoinToss()
		if !isHeads {
			// Move current index to P2
			game.AdvanceNextPlayer()
		}
		// Set turn flags explicitly
		if p0, ok := game.GetPlayerAt(0); ok {
			p0.HasTurn(isHeads)
		}
		if p1, ok := game.GetPlayerAt(1); ok {
			p1.HasTurn(!isHeads)
		}
		// Log toss result
		if cur := game.GetCurrentPlayer(); cur != nil {
			game.AddLog(fmt.Sprintf("Coin toss: %s starts", cur.GetName()))
		}

		// Main per-turn loop
		for {
			clearConsole()
			cur := game.GetCurrentPlayer()
			next := game.GetNextPlayer()
			fmt.Printf("Turn %d - %s's turn (Next: %s)\n", game.GetTurnCount()+1, cur.GetName(), next.GetName())
			fmt.Println("1. View hand")
			fmt.Println("2. Get current deck count")
			fmt.Println("3. Inspect card (by index)")
			fmt.Println("4. Finish")
			if game.IsDebug() {
				fmt.Println("5. Print game stats")
				fmt.Println("6. Print game log")
			}

			opt, err := readInt(reader, "Choose an action: ")
			if err != nil {
				fmt.Println("Invalid input. Please enter a number.")
				waitForEnter(reader)
				continue
			}

			switch opt {
			case 1:
				hand := cur.GetHand()
				if len(hand) == 0 {
					fmt.Println("Hand is empty.")
				} else {
					fmt.Println("Your hand:")
					for i, c := range hand {
						fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
					}
				}
				waitForEnter(reader)
			case 2:
				fmt.Printf("Deck count: %d\n", cur.GetDeck().Count())
				waitForEnter(reader)
			case 3:
				hand := cur.GetHand()
				if len(hand) == 0 {
					fmt.Println("Hand is empty.")
					waitForEnter(reader)
					continue
				}
				idx, err := readInt(reader, "Enter card index: ")
				if err != nil {
					fmt.Println("Invalid input. Please enter a number.")
					waitForEnter(reader)
					continue
				}
				if idx < 0 || idx >= len(hand) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				c := hand[idx]
				fmt.Printf("Card [%d]: %s (ATK %d, DEF %d)\n", idx, c.Name, c.ATK, c.DEF)
				waitForEnter(reader)
			case 4:
				AdvanceTurn(game) // Continue to next player
			case 5:
				if game.IsDebug() {
					fmt.Println("--------------------------------")
					game.PrintGameState(true)
					waitForEnter(reader)
				} else {
					fmt.Println("Debug mode is not enabled. Please enable debug mode to use this option.")
					waitForEnter(reader)
				}
			case 6:
				if game.IsDebug() {
					fmt.Println("--------------------------------")
					fmt.Println("Game log:")
					for i, log := range game.GetLog() {
						fmt.Printf("[%d] %s\n", i, log)
					}
					fmt.Println("--------------------------------")
					waitForEnter(reader)
				} else {
					fmt.Println("Debug mode is not enabled. Please enable debug mode to use this option.")
					waitForEnter(reader)
				}
			default:
				fmt.Println("Invalid action. Try again.")
				waitForEnter(reader)
			}
		}
	}
}

// CoinToss returns true for heads and false for tails
func CoinToss() bool {
	return rand.IntN(2) == 0 // 0 for true, 1 for false
}

// Advance the turn to the next player
func AdvanceTurn(game *gameModel.GameState) {
	game.IncreaseTurnCount()
	game.AdvanceNextPlayer()
	game.AddLog(fmt.Sprintf("Turn %d: %s takes turn", game.GetTurnCount(), game.GetCurrentPlayer().GetName()))
}

// Resolve the battle between the attacker and the defender (returns the damage dealt)
func ResolveBattle(attacker *cardModel.Card, defender *cardModel.Card, defenseStance bool) int32 {
	attackerATK := attacker.ATK
	defenderATK := defender.ATK
	if defenseStance {
		defenderATK = defender.DEF
	}
	return int32(attackerATK - defenderATK)
}
