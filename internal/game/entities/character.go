package entities

import "mygame/internal/config"

type Character struct {
	Id          int
	Name        string
	Pic         string
	EatEnemy    string
	Transported bool
}

func InitCharacter(char *config.Character) *Character {
	return &Character{
		Id:          char.Id,
		Name:        char.Name,
		Pic:         char.Pic,
		EatEnemy:    char.EatEnemy,
		Transported: false,
	}
}

func InitCharacters(chars []config.Character) []Character {
	result := make([]Character, 0, len(chars))
	for i := range chars {
		result = append(result, *InitCharacter(&chars[i]))
	}
	return result
}

func (c *Character) NumNum(currentEnemy string) bool {
	return c.EatEnemy == currentEnemy
}
