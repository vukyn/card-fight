package models

import (
	playerModel "card-fight/internal/core/player/models"
	"card-fight/internal/game/constants"
	"fmt"
)

type GameState struct {
	players            []*playerModel.Player
	currentPlayerIndex uint8
	turnCount          uint16
	log                []string
}

/// Player behaviors ///

func (g *GameState) AddPlayer(player *playerModel.Player) {
	g.players = append(g.players, player)
}

func (g *GameState) GetCurrentPlayer() *playerModel.Player {
	return g.players[g.currentPlayerIndex]
}

func (g *GameState) GetCurrentPlayerIndex() uint8 {
	return g.currentPlayerIndex
}

func (g *GameState) GetNextPlayer() *playerModel.Player {
	return g.players[(g.currentPlayerIndex+1)%constants.MAX_PLAYERS]
}

func (g *GameState) GetPreviousPlayer() *playerModel.Player {
	return g.players[(g.currentPlayerIndex-1+constants.MAX_PLAYERS)%constants.MAX_PLAYERS]
}

func (g *GameState) GetPlayerByIndex(index uint8) *playerModel.Player {
	return g.players[index]
}

func (g *GameState) GetTotalPlayers() uint8 {
	return uint8(len(g.players))
}

func (g *GameState) AdvanceNextPlayer() {
	g.players[g.currentPlayerIndex].HasTurn(false)
	g.currentPlayerIndex = (g.currentPlayerIndex + 1) % constants.MAX_PLAYERS
	g.players[g.currentPlayerIndex].HasTurn(true)
}

/// Game behaviors ///

func (g *GameState) GetTurnCount() uint16 {
	return g.turnCount
}

func (g *GameState) IncreaseTurnCount() {
	g.turnCount++
}

/// Log & Monitoring behaviors ///

func (g *GameState) AddLog(log string) {
	g.log = append(g.log, log)
}

func (g *GameState) GetLog() []string {
	return g.log
}

func (g *GameState) PrintGameState() {
	fmt.Println("Game State:")
	fmt.Println("Current Player:", g.GetCurrentPlayer().GetName())
	fmt.Println("Next Player:", g.GetNextPlayer().GetName())
	fmt.Println("Previous Player:", g.GetPreviousPlayer().GetName())
	fmt.Println("Player Count:", g.GetTotalPlayers())
	fmt.Println("Turn Count:", g.GetTurnCount())
	fmt.Println("Log:", g.GetLog())
}
