package entities

import (
	"mygame/internal/config"
)

type Character struct {
	Name      string
	Pic       string
	EatEnemys []string
}

func InitCharacter(char *config.Character) *Character {
	return &Character{
		Name:      char.Name,
		Pic:       char.Pic,
		EatEnemys: char.EatEnemys,
	}
}

func InitCharacters(chars []config.Character) []Character {
	characters := make([]Character, 0, len(chars)-1)

	for i := range chars {
		characters = append(characters, *InitCharacter(&chars[i]))
	}
	return characters
}

func (c *Character) Do(currentEnemy string) bool {
	for _, enemy := range c.EatEnemys {
		if enemy == currentEnemy {
			return true
		}
	}
	return false
}
