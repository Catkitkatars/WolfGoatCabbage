package entities

import (
	"mygame/internal/game/interfaces"
)

type Beach struct {
	Characters []interfaces.Character
}

func (b *Beach) GetCharactersPics() []string {
	pics := make([]string, 0, len(b.Characters))
	for i := range b.Characters {
		pics = append(pics, b.Characters[i].GetPic())
	}

	return pics
}
