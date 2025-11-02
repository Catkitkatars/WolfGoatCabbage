package game

import (
	"errors"
	"fmt"
	"mygame/internal/config"
	"mygame/internal/game/entities"
	"mygame/internal/game/view"
)

const congratsWithWin = "Поздравляем! Вы успешно перевезли всех!"
const someOneEatenText = "Была съедена - "
const congratsWithDefeat = "Вы проиграли:("
const enterError = "введено некорректное значение"

type Game struct {
	Name   string
	Player *entities.Player
	Chars  []entities.Character
	Field  *entities.Field
	View   *view.View
}

func InitGame(cfg *config.Config) *Game {
	player := entities.InitPlayer(&cfg.Player)
	chars := entities.InitCharacters(cfg.Characters)
	field := entities.InitField(cfg)

	return &Game{
		Name:   cfg.GameName,
		Player: player,
		Chars:  chars,
		Field:  field,
		View:   view.InitView(cfg),
	}
}

func (g *Game) Run() {

	g.View.RenderText("Игра: " + g.Name)

	for {
		if len(g.Field.Left.Characters) <= 0 {
			g.View.RenderText(congratsWithWin)
			break
		}

		g.View.RenderScene(g.Field, g.Player)
		name, err := g.enterHandler(g.View.RenderMenu(g.Field))

		if err != nil {
			g.View.RenderError(err)
			continue
		}

		someOneEaten := g.Field.Move(name)

		if len(someOneEaten) > 0 {
			for _, char := range someOneEaten {
				g.View.RenderText(someOneEatenText + char.Name)
			}
			g.View.RenderText(congratsWithDefeat)
			break
		}
	}
}

func (g *Game) enterHandler(names []string) (string, error) {
	var charIndex int
	fmt.Scan(&charIndex)

	if charIndex > (len(names)-1) || charIndex < -1 {
		return "", errors.New(enterError)
	}
	if charIndex == -1 {
		return "", nil
	}

	return names[charIndex], nil
}
