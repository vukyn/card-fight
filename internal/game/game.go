package game

import (
	"bufio"
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
	player "card-fight/internal/core/player"
	playerConstants "card-fight/internal/core/player/constants"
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
		if game.IsDebug() {
			for i := range 2 {
				if p, ok := game.GetPlayerAt(uint8(i)); ok {
					name := fmt.Sprintf("P%d", i+1)
					p.WithName(name)
					game.AddLog(fmt.Sprintf("Player %d assigned name %s", i+1, name))
				} else {
					fmt.Printf("Player index %d is invalid. Cannot assign name.\n", i)
				}
			}
		} else {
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

		// First active turn is 1
		game.SetTurnCount(1)

		// Main per-turn loop
		for {
			clearConsole()
			cur := game.GetCurrentPlayer()
			next := game.GetNextPlayer()

			/*
				Start-of-turn upkeep:
					- Reset flags and unlock battle
					- Draw 1 card or lose by deck-out
			*/

			// Build action availability
			hand := cur.GetHand()
			field := cur.GetField()
			oppField := next.GetField()
			canInspectHand := len(hand) > 0
			canInspectField := len(field) > 0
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
				// need at least one attacker available
				canAttack := false
				for _, u := range field {
					if u.Stance == cardConstants.StanceAttack && !u.HasAttacked {
						canAttack = true
						break
					}
				}
				canBattle = canAttack
			}
			canEndBattle := !game.IsBattleLocked() && !game.IsFirstTurn()
			if canEndBattle {
				// if no card on field, cannot end battle
				if len(field) == 0 {
					canEndBattle = false
				} else {
					// if no card attacked yet, cannot end battle
					c := 0
					for _, u := range field {
						if u.Stance == cardConstants.StanceAttack && !u.HasAttacked {
							c++
						}
					}
					if c == len(field) {
						canEndBattle = false
					}
				}
			}
			canFinishTurn := !canEndBattle

			green := "\033[32m"
			red := "\033[31m"
			reset := "\033[0m"

			fmt.Printf("Turn %d - %s's turn (Next: %s)\n", game.GetTurnCount(), cur.GetName(), next.GetName())
			fmt.Printf("%s1. View hand%s\n", green, reset)
			fmt.Printf("%s2. Get current deck count%s\n", green, reset)
			if canInspectHand {
				fmt.Printf("%s3. Inspect hand card (by index)%s\n", green, reset)
			} else {
				fmt.Printf("%s3. Inspect hand card (by index)%s\n", red, reset)
			}
			if canInspectField {
				fmt.Printf("%s4. Inspect field card (by index)%s\n", green, reset)
			} else {
				fmt.Printf("%s4. Inspect field card (by index)%s\n", red, reset)
			}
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
			if canFinishTurn {
				fmt.Printf("%s9. Finish turn%s\n", green, reset)
			} else {
				fmt.Printf("%s9. Finish turn%s\n", red, reset)
			}
			if game.IsDebug() {
				fmt.Println("10. Print game stats")
				fmt.Println("11. Print game log")
			}

			// Extended inspect actions
			canInspectOppField := len(oppField) > 0
			if canInspectOppField {
				fmt.Printf("%s12. Inspect opponent field%s\n", green, reset)
			} else {
				fmt.Printf("%s12. Inspect opponent field%s\n", red, reset)
			}
			fmt.Printf("%s13. Inspect opponent deck count%s\n", green, reset)
			canInspectOwnDiscard := len(cur.GetDiscard()) > 0
			if canInspectOwnDiscard {
				fmt.Printf("%s14. Inspect your discard pile%s\n", green, reset)
			} else {
				fmt.Printf("%s14. Inspect your discard pile%s\n", red, reset)
			}
			canInspectOppDiscard := len(next.GetDiscard()) > 0
			if canInspectOppDiscard {
				fmt.Printf("%s15. Inspect opponent discard pile%s\n", green, reset)
			} else {
				fmt.Printf("%s15. Inspect opponent discard pile%s\n", red, reset)
			}

			opt, err := readInt(reader, "Choose an action: ")
			if err != nil {
				fmt.Println("Invalid input. Please enter a number.")
				waitForEnter(reader)
				continue
			}

			switch opt {
			case 1:
				if len(hand) == 0 {
					fmt.Println("Hand is empty.")
				} else {
					game.AddLog(fmt.Sprintf("%s inspected hand", cur.GetName()))
					fmt.Println("Your hand:")
					for i, c := range hand {
						fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
					}
				}
				waitForEnter(reader)
			case 2:
				game.AddLog(fmt.Sprintf("%s inspected deck count (%d)", cur.GetName(), cur.GetDeck().Count()))
				fmt.Printf("Deck count: %d\n", cur.GetDeck().Count())
				waitForEnter(reader)
			case 3:
				if !canInspectHand {
					fmt.Println("Cannot inspect: hand is empty.")
					waitForEnter(reader)
					continue
				}
				for i, c := range hand {
					fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
				}
				idx, err := readInt(reader, "Enter hand card index: ")
				if err != nil || idx < 0 || idx >= len(hand) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				c := hand[idx]
				game.AddLog(fmt.Sprintf("%s inspected hand card at index %d (%s)", cur.GetName(), idx, c.Name))
				fmt.Printf("Card [%d]: %s ATK %d, DEF %d\n", idx, c.Name, c.ATK, c.DEF)
				waitForEnter(reader)
			case 4:
				if !canInspectField {
					fmt.Println("Cannot inspect: field is empty.")
					waitForEnter(reader)
					continue
				}
				for i, u := range field {
					fmt.Printf("[%d] %s [%s] ATK:%d DEF:%d\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF)
				}
				idx, err := readInt(reader, "Enter field card index: ")
				if err != nil || idx < 0 || idx >= len(field) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				u := field[idx]
				game.AddLog(fmt.Sprintf("%s inspected field card at index %d (%s)", cur.GetName(), idx, u.Card.Name))
				fmt.Printf("Field [%d]: %s [%s] ATK:%d DEF:%d (attacked:%t, changed:%t, summoned this turn:%t)\n", idx, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF, u.HasAttacked, u.StanceChanged, u.SummonedThisTurn)
				waitForEnter(reader)
			case 5:
				if !canSummon {
					fmt.Println("Cannot summon: field full or already summoned or empty hand.")
					waitForEnter(reader)
					continue
				}
				// choose card from hand
				for i, c := range hand {
					fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
				}
				hIdx, err := readInt(reader, "Choose hand index to summon: ")
				if err != nil || hIdx < 0 || hIdx >= len(hand) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				// choose stance
				stanceAttack := cardConstants.StanceAttack
				stanceDefense := cardConstants.StanceDefense
				fmt.Printf("Choose stance: %d = Attack, %d = Defense\n", stanceAttack, stanceDefense)
				sRaw, err := readInt(reader, "Enter stance: ")
				if err != nil || (sRaw != int(stanceAttack) && sRaw != int(stanceDefense)) {
					fmt.Println("Invalid stance.")
					waitForEnter(reader)
					continue
				}
				// move card from hand to field with chosen stance
				card := cur.RemoveCardFromHandAt(hIdx)
				if card == nil {
					fmt.Println("Failed to pick card.")
					waitForEnter(reader)
					continue
				}
				if !cur.AddCardToFieldWithStance(card, cardConstants.Stance(sRaw)) {
					// rollback to hand
					cur.AddCardToHand(card)
					fmt.Printf("Field full (max %d).\n", playerConstants.MAX_FIELD_SIZE)
					waitForEnter(reader)
					continue
				}
				cur.MarkSummoned()
				game.AddLog(fmt.Sprintf("%s summoned %s at stance %s", cur.GetName(), card.Name, cardConstants.StanceNames[cardConstants.Stance(sRaw)]))
			case 6:
				if !canChangeStance {
					fmt.Println("No card can change stance.")
					waitForEnter(reader)
					continue
				}
				for i, u := range field {
					if u.StanceChanged || u.SummonedThisTurn {
						continue
					}
					fmt.Printf("[%d] %s [%s]\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance])
				}
				fIdx, err := readInt(reader, "Choose field index to toggle stance: ")
				if err != nil || fIdx < 0 || fIdx >= len(field) || field[fIdx].SummonedThisTurn || field[fIdx].StanceChanged {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				if field[fIdx].Stance == cardConstants.StanceAttack {
					field[fIdx].Stance = cardConstants.StanceDefense
				} else {
					field[fIdx].Stance = cardConstants.StanceAttack
				}
				field[fIdx].StanceChanged = true
				game.AddLog(fmt.Sprintf("%s changed stance of %s to %s", cur.GetName(), field[fIdx].Card.Name, cardConstants.StanceNames[field[fIdx].Stance]))
			case 7:
				if !canBattle {
					fmt.Println("Cannot enter Battle Phase now.")
					waitForEnter(reader)
					continue
				}
				// choose attacker
				attackers := make([]int, 0, len(field))
				for i, u := range field {
					if u.Stance == cardConstants.StanceAttack && !u.HasAttacked {
						attackers = append(attackers, i)
					}
				}
				if len(attackers) == 0 {
					fmt.Println("No available attackers.")
					waitForEnter(reader)
					continue
				}
				for _, i := range attackers {
					u := field[i]
					fmt.Printf("[%d] %s ATK:%d\n", i, u.Card.Name, u.Card.ATK)
				}
				aIdx, err := readInt(reader, "Choose attacker index: ")
				if err != nil || aIdx < 0 || aIdx >= len(field) || !(field[aIdx].Stance == cardConstants.StanceAttack && !field[aIdx].HasAttacked) {
					fmt.Println("Invalid attacker.")
					waitForEnter(reader)
					continue
				}
				// if opponent has field choose target; else direct
				attackerDestroyed := false
				if len(oppField) > 0 {
					for i, u := range oppField {
						fmt.Printf("Target [%d] %s [%s] ATK:%d DEF:%d\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF)
					}
					tIdx, err := readInt(reader, "Choose target index: ")
					if err != nil || tIdx < 0 || tIdx >= len(oppField) {
						fmt.Println("Invalid target.")
						waitForEnter(reader)
						continue
					}
					// Mutual destruction rule: both in Attack and equal ATK
					if oppField[tIdx].Stance == cardConstants.StanceAttack && field[aIdx].Card.ATK == oppField[tIdx].Card.ATK {
						// remove defender first
						if card := next.RemoveCardFromFieldAt(tIdx); card != nil {
							next.AddCardToDiscard(card)
							game.AddLog(fmt.Sprintf("Mutual destruction: %s's %s destroyed", next.GetName(), card.Name))
						}
						// remove attacker
						if card := cur.RemoveCardFromFieldAt(aIdx); card != nil {
							cur.AddCardToDiscard(card)
							game.AddLog(fmt.Sprintf("Mutual destruction: %s's %s destroyed", cur.GetName(), card.Name))
						}
						waitForEnter(reader)
						break
					}
					damage := ResolveBattle(field[aIdx].Card, oppField[tIdx].Card, oppField[tIdx].Stance)
					if damage > 0 {
						// Opponent takes damage
						next.ReduceHP(uint32(damage))
						game.AddLog(fmt.Sprintf("%s dealt %d to %s", cur.GetName(), damage, next.GetName()))
						// Defeated: remove target to discard (using our rule: damage>0)
						if card := next.RemoveCardFromFieldAt(tIdx); card != nil {
							next.AddCardToDiscard(card)
							game.AddLog(fmt.Sprintf("%s moved %s to discard", next.GetName(), card.Name))
						}
					} else if damage < 0 {
						cur.ReduceHP(uint32(-damage))
						// Check if defender is in Attack stance for self-destruction
						if oppField[tIdx].Stance == cardConstants.StanceAttack {
							// Attacker takes recoil damage and is destroyed
							if card := cur.RemoveCardFromFieldAt(aIdx); card != nil {
								cur.AddCardToDiscard(card)
								attackerDestroyed = true
								game.AddLog(fmt.Sprintf("%s took %d recoil damage and %s was destroyed", cur.GetName(), -damage, card.Name))
							}
						} else {
							// Defender in Defense stance: only recoil damage, attacker survives
							game.AddLog(fmt.Sprintf("%s took %d recoil damage", cur.GetName(), -damage))
						}
					} else {
						game.AddLog("Battle resulted in 0 damage")
					}
				} else {
					// direct attack
					next.ReduceHP(field[aIdx].Card.ATK)
					game.AddLog(fmt.Sprintf("Direct attack: %s dealt %d to %s", cur.GetName(), field[aIdx].Card.ATK, next.GetName()))
				}
				// mark attacker (only if it wasn't destroyed)
				if !attackerDestroyed && aIdx >= 0 && aIdx < len(field) {
					field[aIdx].HasAttacked = true
				}
				// Check HP-based game over
				if cur.GetHP() == 0 {
					game.DeclareWinner(game.GetNextPlayer(), "hp")
					fmt.Println("Game Over by HP.")
					waitForEnter(reader)
					return
				}
				if next.GetHP() == 0 {
					game.DeclareWinner(game.GetCurrentPlayer(), "hp")
					fmt.Println("Game Over by HP.")
					waitForEnter(reader)
					return
				}
			case 8:
				if !canEndBattle {
					fmt.Println("Cannot end Battle Phase: battle not started or already ended.")
					waitForEnter(reader)
					continue
				}
				game.AddLog(fmt.Sprintf("Turn %d: %s ended Battle Phase", game.GetTurnCount(), cur.GetName()))
				game.LockBattlePhase()
			case 9:
				if !canFinishTurn {
					fmt.Println("Cannot finish turn: battle not ended.")
					waitForEnter(reader)
					continue
				}
				game.AddLog(fmt.Sprintf("Turn %d: %s finished turn", game.GetTurnCount(), cur.GetName()))
				ok, reason := AdvanceTurn(game) // next player's turn
				if !ok {
					fmt.Println("Game Over by", reason)
					waitForEnter(reader)
					return
				}
				// continue loop to new player; drawing will happen at the top
			case 10:
				if game.IsDebug() {
					fmt.Println("--------------------------------")
					game.PrintGameState(true)
					waitForEnter(reader)
				} else {
					fmt.Println("Debug mode is not enabled. Please enable debug mode to use this option.")
					waitForEnter(reader)
				}
			case 11:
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
			case 12:
				// Inspect opponent field
				if len(oppField) == 0 {
					fmt.Println("Opponent field is empty.")
					waitForEnter(reader)
					continue
				}
				for i, u := range oppField {
					fmt.Printf("[%d] %s [%s] ATK:%d DEF:%d\n", i, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF)
				}
				idx, err := readInt(reader, "Enter opponent field index: ")
				if err != nil || idx < 0 || idx >= len(oppField) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				u := oppField[idx]
				game.AddLog(fmt.Sprintf("%s inspected opponent field card at index %d (%s)", cur.GetName(), idx, u.Card.Name))
				fmt.Printf("Opponent Field [%d]: %s [%s] ATK:%d DEF:%d (attacked:%t, changed:%t, summoned this turn:%t)\n", idx, u.Card.Name, cardConstants.StanceNames[u.Stance], u.Card.ATK, u.Card.DEF, u.HasAttacked, u.StanceChanged, u.SummonedThisTurn)
				waitForEnter(reader)
			case 13:
				// Inspect opponent deck count
				fmt.Printf("Opponent deck count: %d\n", next.GetDeck().Count())
				game.AddLog(fmt.Sprintf("%s viewed opponent deck count (%d)", cur.GetName(), next.GetDeck().Count()))
				waitForEnter(reader)
			case 14:
				// Inspect current player discard pile
				ownDiscard := cur.GetDiscard()
				if len(ownDiscard) == 0 {
					fmt.Println("Your discard pile is empty.")
					waitForEnter(reader)
					continue
				}
				for i, c := range ownDiscard {
					fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
				}
				dIdx, err := readInt(reader, "Enter discard card index: ")
				if err != nil || dIdx < 0 || dIdx >= len(ownDiscard) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				c := ownDiscard[dIdx]
				game.AddLog(fmt.Sprintf("%s inspected discard card at index %d (%s)", cur.GetName(), dIdx, c.Name))
				fmt.Printf("Discard [%d]: %s ATK %d, DEF %d\n", dIdx, c.Name, c.ATK, c.DEF)
				waitForEnter(reader)
			case 15:
				// Inspect opponent discard pile
				oppDiscard := next.GetDiscard()
				if len(oppDiscard) == 0 {
					fmt.Println("Opponent discard pile is empty.")
					waitForEnter(reader)
					continue
				}
				for i, c := range oppDiscard {
					fmt.Printf("[%d] %s (ATK %d, DEF %d)\n", i, c.Name, c.ATK, c.DEF)
				}
				oIdx, err := readInt(reader, "Enter opponent discard card index: ")
				if err != nil || oIdx < 0 || oIdx >= len(oppDiscard) {
					fmt.Println("Invalid index.")
					waitForEnter(reader)
					continue
				}
				oc := oppDiscard[oIdx]
				game.AddLog(fmt.Sprintf("%s inspected opponent discard card at index %d (%s)", cur.GetName(), oIdx, oc.Name))
				fmt.Printf("Opponent Discard [%d]: %s ATK %d, DEF %d\n", oIdx, oc.Name, oc.ATK, oc.DEF)
				waitForEnter(reader)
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

// Advance the turn to the next player (success, reason)
func AdvanceTurn(game *gameModel.GameState) (bool, string) {
	next := game.GetNextPlayer()
	cur := game.GetCurrentPlayer()
	cur.ResetTurnFlags()

	game.UnlockBattlePhase()
	game.IncreaseTurnCount()
	game.AdvanceNextPlayer()
	game.AddLog(fmt.Sprintf("Turn %d: %s takes turn", game.GetTurnCount(), game.GetCurrentPlayer().GetName()))

	// draw card
	card := next.DrawCard()
	if card == nil {
		game.DeclareWinner(cur, "deck-out")
		return false, "deck-out"
	}
	next.AddCardToHand(card)
	game.AddLog(fmt.Sprintf("Turn %d: %s draws %s", game.GetTurnCount(), next.GetName(), card.Name))
	return true, ""
}

// Resolve the battle between the attacker and the defender (returns the damage dealt)
func ResolveBattle(attacker *cardModel.Card, defender *cardModel.Card, stance cardConstants.Stance) int32 {
	attackerATK := attacker.ATK
	defenderATK := defender.ATK
	if stance == cardConstants.StanceDefense {
		defenderATK = defender.DEF
	}
	return int32(attackerATK - defenderATK)
}
