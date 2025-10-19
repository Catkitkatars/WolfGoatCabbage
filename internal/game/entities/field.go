package entities

import (
	"mygame/internal/config"
	"mygame/internal/game/interfaces"
)

type Field struct {
	Left  *Beach
	Right *Beach
	pics  []string
}

func InitBeaches(cfg *config.Config) *Field {
	beachSize := len(cfg.Characters) + 1
	return &Field{
		Left:  &Beach{Characters: make([]interfaces.Character, 0, beachSize)},
		Right: &Beach{Characters: make([]interfaces.Character, 0, beachSize)},
		pics:  initPics(&cfg.Field),
	}
}

func initPics(field *config.Field) []string {
	prepare := make([]string, 0, field.Length)
	for i := 0; i < field.Length; i++ {
		prepare = append(prepare, field.Pic)
	}
	return prepare
}

func (f *Field) IsGameOver() bool {
	return len(f.Left.Characters) <= 0
}

func (f *Field) AddCharacters(chars []interfaces.Character) {
	f.Left.Characters = append(f.Left.Characters, chars...)
}

func (f *Field) MakeScene() (*Beach, []string) {
	var beach *Beach
	var fieldCap = len(f.Left.Characters) + len(f.pics) + len(f.Right.Characters)
	var field = make([]string, 0, fieldCap)
	var menuReady = false

	for i := range f.Left.Characters {
		if f.Left.Characters[i] == nil {
			continue
		}
		if f.Left.Characters[i].GetIsPlayer() {
			menuReady = true
			beach = f.Left
		}
	}
	field = append(field, f.Left.GetCharactersPics()...)
	if !menuReady {
		beach = f.Right
	}
	field = append(field, f.pics...)
	field = append(field, f.Right.GetCharactersPics()...)

	return beach, field
}

func (f *Field) Transfer(fromBeach *Beach, charID int) {
	var from, to *Beach
	switch fromBeach {
	case f.Left:
		from, to = f.Left, f.Right
	case f.Right:
		from, to = f.Right, f.Left
	default:
		return
	}

	characterIdx := -1
	playerIdx := -1
	for i, ch := range from.Characters {
		if ch == nil {
			continue
		}
		if ch.GetIsPlayer() {
			continue
		}
		if ch.GetId() == charID {
			characterIdx = i
		}
	}
	f.transferCharacter(from, to, characterIdx)
	for i, ch := range from.Characters {
		if ch == nil {
			continue
		}
		if ch.GetIsPlayer() {
			playerIdx = i
			continue
		}
	}
	f.transferCharacter(from, to, playerIdx)
}

func (f *Field) transferCharacter(from *Beach, to *Beach, idx int) {
	if idx == -1 {
		return
	}
	ch := from.Characters[idx]
	from.Characters = append(from.Characters[:idx], from.Characters[idx+1:]...)
	to.Characters = append(to.Characters, ch)
}

func (f *Field) IsSomeoneWasEaten() bool {
	return f.beachHasTrouble(f.Left.Characters) || f.beachHasTrouble(f.Right.Characters)
}

func (f *Field) beachHasTrouble(chars []interfaces.Character) bool {
	if f.playerPresent(chars) {
		return false
	}

	for _, predator := range chars {
		if predator == nil || predator.GetIsPlayer() {
			continue
		}
		for _, prey := range chars {
			if prey == nil || prey.GetIsPlayer() || predator == prey {
				continue
			}
			if predator.Do(prey.GetName()) {
				return true
			}
		}
	}

	return false
}

func (f *Field) playerPresent(chars []interfaces.Character) bool {
	for _, char := range chars {
		if char != nil && char.GetIsPlayer() {
			return true
		}
	}
	return false
}
