package data

import (
	cardModel "card-fight/internal/core/card/models"
)

var DefaultCardPool = []*cardModel.Card{
	// Tier 1 - Yếu (ATK/DEF thấp)
	{Name: "Goblin Scout", ATK: 2, DEF: 1},
	{Name: "Slime", ATK: 1, DEF: 2},
	{Name: "Wolf Pup", ATK: 2, DEF: 2},
	{Name: "Bat Swarm", ATK: 3, DEF: 1},

	// Tier 2 - Cân bằng (ATK/DEF trung bình)
	{Name: "Goblin Warrior", ATK: 3, DEF: 3},
	{Name: "Shield Bearer", ATK: 2, DEF: 5},
	{Name: "Archer", ATK: 4, DEF: 2},
	{Name: "Shadow Assassin", ATK: 5, DEF: 2},
	{Name: "Stone Golem", ATK: 2, DEF: 6},
	{Name: "Forest Guardian", ATK: 3, DEF: 4},

	// Tier 3 - Mạnh (ATK/DEF cao)
	{Name: "Knight", ATK: 5, DEF: 4},
	{Name: "Berserker", ATK: 6, DEF: 3},
	{Name: "Battle Mage", ATK: 4, DEF: 5},
	{Name: "Iron Fortress", ATK: 3, DEF: 7},
	{Name: "Elite Swordsman", ATK: 6, DEF: 4},

	// Tier 4 - Rất mạnh (ATK/DEF rất cao)
	{Name: "Dragon Whelp", ATK: 7, DEF: 5},
	{Name: "Dark Knight", ATK: 8, DEF: 4},
	{Name: "Ancient Guardian", ATK: 5, DEF: 8},
	{Name: "Phoenix Warrior", ATK: 7, DEF: 6},
	{Name: "Legendary Dragon", ATK: 9, DEF: 7},
}
