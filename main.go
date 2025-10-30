package main

import (
	game "card-fight/internal/game"
	"flag"
	"fmt"
)

func main() {
	debug := flag.Bool("debug", false, "enable debug mode")
	flag.Parse()
	fmt.Println("Debug mode:", *debug)

	gm := game.NewGame(*debug)
	game.RunGame(gm)
}
