package game

import (
	cardConstants "card-fight/internal/core/card/constants"
	cardModel "card-fight/internal/core/card/models"
	player "card-fight/internal/core/player"
	cardData "card-fight/internal/data"
	gameConstants "card-fight/internal/game/constants"
	gameModel "card-fight/internal/game/models"
	"fmt"
)

func init() {
	for _, card := range cardData.DefaultCards {
		if card.ATK > cardConstants.MAX_ATK {
			card.ATK = cardConstants.MAX_ATK
		}
		if card.DEF > cardConstants.MAX_DEF {
			card.DEF = cardConstants.MAX_DEF
		}
	}
}

// Init new game state
func NewGame() *gameModel.GameState {
	game := new(gameModel.GameState)
	game.AddPlayer(player.NewPlayer("Player 1", gameConstants.DEFAULT_HP).WithDefaultDeck(true))
	game.AddPlayer(player.NewPlayer("Player 2", gameConstants.DEFAULT_HP).WithDefaultDeck(true))
	return game
}

func RunGame(game *gameModel.GameState) {
	// for {
	// 	game.PrintGameState()
	// 	AdvanceTurn(game)
	// }
	for _, player := range game.GetPlayers() {
		player.DrawFirstHand()
	}
	game.PrintGameState(true)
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
