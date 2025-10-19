package entities

import (
	"mygame/internal/config"
)

type Character struct {
	Id       int
	Name     string
	Pic      string
	EatEnemy string
	IsPlayer bool
}

func InitCharacter(char *config.Character) *Character {
	return &Character{
		Id:       char.Id,
		Name:     char.Name,
		Pic:      char.Pic,
		EatEnemy: char.EatEnemy,
		IsPlayer: char.IsPlayer,
	}
}

func InitCharacters(chars []config.Character) (*Player, []Character) {
	characters := make([]Character, 0, len(chars)-1)
	var player Player

	for i := range chars {
		if chars[i].IsPlayer {
			player = *InitPlayer(&chars[i])
		} else {
			characters = append(characters, *InitCharacter(&chars[i]))
		}
	}
	return &player, characters
}

func (c *Character) Do(currentEnemy string) bool {
	return c.EatEnemy == currentEnemy
}

func (c *Character) GetIsPlayer() bool {
	return c.IsPlayer
}

func (c *Character) GetPic() string {
	return c.Pic
}

func (c *Character) GetName() string {
	return c.Name
}

func (c *Character) GetId() int {
	return c.Id
}
