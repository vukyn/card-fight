package models

import (
	cardConstants "card-fight/internal/core/card/constants"
	playerModel "card-fight/internal/core/player/models"
	gameConstants "card-fight/internal/game/constants"
	"fmt"
)

type GameState struct {
	debug              bool
	players            []*playerModel.Player
	currentPlayerIndex uint8
	turnCount          uint16
	log                []string
	battleLocked       bool
	gameOver           bool
	winnerReason       string
}

// Debug behaviors ///

func (g *GameState) IsDebug() bool {
	return g.debug
}

func (g *GameState) WithDebug(debug bool) *GameState {
	g.debug = debug
	return g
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
	return g.players[(g.currentPlayerIndex+1)%gameConstants.MAX_PLAYERS]
}

func (g *GameState) GetNextPlayerIndex() uint8 {
	return (g.currentPlayerIndex + 1) % gameConstants.MAX_PLAYERS
}

func (g *GameState) GetPreviousPlayer() *playerModel.Player {
	return g.players[(g.currentPlayerIndex-1+gameConstants.MAX_PLAYERS)%gameConstants.MAX_PLAYERS]
}

func (g *GameState) GetPreviousPlayerIndex() uint8 {
	return (g.currentPlayerIndex - 1 + gameConstants.MAX_PLAYERS) % gameConstants.MAX_PLAYERS
}

// Get the player at index with a boolean indicating validity
func (g *GameState) GetPlayerAt(index uint8) (*playerModel.Player, bool) {
	if int(index) < 0 || int(index) >= len(g.players) {
		g.AddLog(fmt.Sprintf("Player index %d is invalid. Cannot get player (total: %d).", index, len(g.players)))
		return nil, false
	}
	return g.players[index], true
}

func (g *GameState) GetPlayers() []*playerModel.Player {
	return g.players
}

func (g *GameState) GetTotalPlayers() int {
	return len(g.players)
}

func (g *GameState) AdvanceNextPlayer() {
	g.players[g.currentPlayerIndex].HasTurn(false)
	g.currentPlayerIndex = (g.currentPlayerIndex + 1) % gameConstants.MAX_PLAYERS
	g.players[g.currentPlayerIndex].HasTurn(true)
}

/// Game behaviors ///

func (g *GameState) GetTurnCount() uint16 {
	return g.turnCount
}

func (g *GameState) IncreaseTurnCount() {
	g.turnCount++
}

func (g *GameState) SetTurnCount(c uint16) {
	g.turnCount = c
}

func (g *GameState) IsFirstTurn() bool {
	return g.turnCount == 1
}

func (g *GameState) LockBattlePhase() {
	g.battleLocked = true
}

func (g *GameState) UnlockBattlePhase() {
	g.battleLocked = false
}

func (g *GameState) IsBattleLocked() bool {
	return g.battleLocked
}

func (g *GameState) IsGameOver() bool {
	return g.gameOver
}

func (g *GameState) DeclareWinner(player *playerModel.Player, reason string) {
	g.gameOver = true
	g.winnerReason = reason
	g.AddLog(fmt.Sprintf("Game Over: %s wins by %s", player.GetName(), reason))
}

/// Log & Monitoring behaviors ///

func (g *GameState) AddLog(log string) {
	g.log = append(g.log, log)
}

func (g *GameState) GetLog() []string {
	return g.log
}

func (g *GameState) PrintGameState(withDetails bool) {
	fmt.Println("Game State:")
	fmt.Println("- Turn Count:", g.GetTurnCount())
	fmt.Println("- Current Player:", g.GetCurrentPlayer().GetName())
	fmt.Println("- Next Player:", g.GetNextPlayer().GetName())
	if g.turnCount > 0 {
		fmt.Println("- Previous Player:", g.GetPreviousPlayer().GetName())
	}
	fmt.Println("------------------")
	fmt.Printf("Player State: (%d players)\n", g.GetTotalPlayers())
	if withDetails {
		for i, player := range g.players {
			fmt.Println("\tPlayer:", player.GetName())
			fmt.Println("\tHP:", player.GetHP())
			fmt.Println("\tCurrent deck count:", player.GetDeck().Count())
			fmt.Println("\tCard on hand:")
			for _, card := range player.GetHand() {
				fmt.Printf("\t\t- Name: %s, ATK: %d, DEF: %d\n", card.Name, card.ATK, card.DEF)
			}
			fmt.Println("\tCard on field:")
			if len(player.GetField()) == 0 {
				fmt.Println("\t\t (none)")
			} else {
				for _, unit := range player.GetField() {
					fmt.Printf("\t\t- %s [%s] ATK:%d DEF:%d (attacked:%t, changed:%t, summoned this turn:%t)\n", unit.Card.Name, cardConstants.StanceNames[unit.Stance], unit.Card.ATK, unit.Card.DEF, unit.HasAttacked, unit.StanceChanged, unit.SummonedThisTurn)
				}
			}
			if i < g.GetTotalPlayers()-1 {
				fmt.Println("\t--------------------------------")
			}
		}
	}
	// fmt.Println("Log:", g.GetLog())
}
