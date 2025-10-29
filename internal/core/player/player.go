package player

import playerModel "card-fight/internal/core/player/models"

func NewPlayer(name string, hp uint32) *playerModel.Player {
	player := playerModel.NewPlayer(name, hp).
		WithDefaultDeck(true)
	return player
}
