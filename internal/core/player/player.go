package player

import playerModel "card-fight/internal/core/player/models"

func NewPlayer(name string, hp uint32) *playerModel.Player {
	player := new(playerModel.Player).
		WithName(name).
		WithHP(hp)
	return player
}
