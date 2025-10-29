package main

import game "card-fight/internal/game"

func main() {
	gm := game.NewGame()
	game.RunGame(gm)
}
