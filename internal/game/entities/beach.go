package entities

import (
	"mygame/internal/config"
)

type Beach struct {
	IsPlayerHere bool
	Characters   []Character
}

func InitBeach(cfg *config.Config) *Beach {
	return &Beach{
		IsPlayerHere: true,
		Characters:   InitCharacters(cfg.Characters),
	}
}

func (b *Beach) Eating() []Character {
	if len(b.Characters) <= 1 || b.IsPlayerHere {
		return nil
	}

	var eaten = make([]Character, 0, len(b.Characters))

	for _, char := range b.Characters {
		for _, enemy := range char.EatEnemys {
			for _, possibleEnemy := range b.Characters {
				if char.Name == possibleEnemy.Name {
					continue
				}
				if enemy == possibleEnemy.Name {
					eaten = append(eaten, possibleEnemy)
				}
			}
		}
	}

	return eaten
}

func (b *Beach) Move(name string, toBeach *Beach) {
	toBeach.AddChar(b.RemoveChar(name))
	b.IsPlayerHere = false
	toBeach.IsPlayerHere = true
}

func (b *Beach) AddChar(char *Character) {
	if char == nil {
		return
	}
	b.Characters = append(b.Characters, *char)
}

func (b *Beach) RemoveChar(name string) *Character {
	index := -1
	for i, char := range b.Characters {
		if char.Name == name {
			index = i
			break
		}
	}
	if index == -1 {
		return nil
	}
	removed := b.Characters[index]
	b.Characters = append(b.Characters[:index], b.Characters[index+1:]...)

	return &removed
}
