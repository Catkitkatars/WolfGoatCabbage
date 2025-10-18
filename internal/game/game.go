package game

import (
	"fmt"
	"mygame/internal/config"
	"mygame/internal/game/entities"
	"mygame/internal/game/view"
)

const modeSelectChar = 0
const modeAfterSelectChar = 1

var questionSelectChar = []string{"Кого перевозим?:"}
var congratsWithWin = []string{"Поздравляем! Вы успешно перевезли всех!"}
var gameOver = []string{"Игра окончена!"}
var someOneEaten = []string{"Кто-то был съеден!"}

type Game struct {
	Name   string
	View   *view.View
	Player *entities.Player
	Chars  []entities.Character
	Field  []string
}

func InitGame(cfg *config.Config) *Game {
	return &Game{
		Name:   cfg.GameName,
		Player: entities.InitPlayer(&cfg.Player),
		Chars:  entities.InitCharacters(cfg.Characters),
		Field:  entities.InitField(&cfg.Field),
	}
}

func (g *Game) Run() {
	var selection int
	g.View.Render([]string{"Игра: " + g.Name})

	for {
		notTransportedChars := g.getNotTransportedChars()
		if len(notTransportedChars) == 0 {
			g.View.Render(congratsWithWin)
			break
		}
		g.View.Menu(notTransportedChars)
		g.View.Render(questionSelectChar)
		g.View.Render(g.makeScene(modeSelectChar))
		fmt.Scan(&selection)
		g.userSelectHandler(selection)
		g.View.Render(g.makeScene(modeAfterSelectChar))

		if g.isSomeoneEaten() {
			g.View.Render(someOneEaten)
			g.View.Render(gameOver)
			break
		}
	}
}

func (g *Game) isSomeoneEaten() bool {
	for _, charA := range g.Chars {
		for _, charB := range g.Chars {
			if charA.Transported || charB.Transported || charA.Name == charB.Name {
				continue
			}
			if charA.NumNum(charB.Name) {
				return true
			}
		}
	}
	return false
}

func (g *Game) userSelectHandler(selection int) {
	for i := range g.Chars {
		if i+1 == selection {
			g.Chars[i].Transported = true
		}
	}
}

func (g *Game) makeScene(mode int) []string {
	scene := make([]string, 0, 1+len(g.Field)+len(g.Chars))
	if mode == modeSelectChar {
		scene = append(scene, g.Player.Pic)
	}

	for _, char := range g.Chars {
		if !char.Transported {
			scene = append(scene, char.Pic)
		}
	}

	scene = append(scene, g.Field...)

	for _, char := range g.Chars {
		if char.Transported {
			scene = append(scene, char.Pic)
		}
	}

	if mode == modeAfterSelectChar {
		scene = append(scene, g.Player.Pic)
	}

	return scene
}

func (g *Game) getNotTransportedChars() []entities.Character {
	var chars []entities.Character
	for _, char := range g.Chars {
		if !char.Transported {
			chars = append(chars, char)
		}
	}
	return chars
}
