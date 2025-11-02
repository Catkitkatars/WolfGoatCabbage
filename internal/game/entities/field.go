package entities

import (
	"mygame/internal/config"
)

type Field struct {
	Left  *Beach
	Right *Beach
}

func InitField(cfg *config.Config) *Field {
	return &Field{
		Left:  InitBeach(cfg),
		Right: &Beach{IsPlayerHere: false, Characters: make([]Character, 0, len(cfg.Characters))},
	}
}

func (f *Field) Move(name string) []Character {
	var toBeach *Beach
	var fromBeach *Beach
	if f.Left.IsPlayerHere {
		fromBeach = f.Left
		toBeach = f.Right
	} else {
		fromBeach = f.Right
		toBeach = f.Left
	}

	fromBeach.Move(name, toBeach)
	return fromBeach.Eating()
}
