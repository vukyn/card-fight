package data

import (
	cardModel "card-fight/internal/core/card/models"
)

var DefaultCards = []*cardModel.Card{
	{
		Name: "Goblin Warrior",
		ATK:  3,
		DEF:  2,
	}, {
		Name: "Shield Bearer",
		ATK:  1,
		DEF:  5,
	}, {
		Name: "Berserker",
		ATK:  4,
		DEF:  3,
	},
	{
		Name: "Knight",
		ATK:  5,
		DEF:  4,
	},
	{
		Name: "Archer",
		ATK:  2,
		DEF:  3,
	},
	{
		Name: "Dragonling",
		ATK:  6,
		DEF:  2,
	},
}
