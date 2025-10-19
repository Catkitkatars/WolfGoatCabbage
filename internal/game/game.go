package game

import (
	"errors"
	"fmt"
	"mygame/internal/config"
	"mygame/internal/game/entities"
	"mygame/internal/game/interfaces"
	"mygame/internal/game/view"
)

const questionSelectChar = "Кого перевозим?:"
const congratsWithWin = "Поздравляем! Вы успешно перевезли всех!"
const gameOver = "Игра окончена!"
const someOneEaten = "Кто-то был съеден!"
const enterError = "Введено некорректное значение!"

type Game struct {
	Name   string
	Player *entities.Player
	Chars  []entities.Character
	Field  *entities.Field
	view   *view.View
}

func InitGame(cfg *config.Config) *Game {
	player, characters := entities.InitCharacters(cfg.Characters)
	field := entities.InitBeaches(cfg)

	chars := make([]interfaces.Character, 0, len(characters)+1)
	chars = append(chars, player)
	for i := range characters {
		chars = append(chars, &characters[i])
	}
	field.AddCharacters(chars)
	return &Game{
		Name:   cfg.GameName,
		Player: player,
		Chars:  characters,
		Field:  field,
	}
}

func (g *Game) Run() {

	g.view.RenderText("Игра: " + g.Name)

	for {
		if g.Field.IsSomeoneWasEaten() {
			fmt.Println(someOneEaten)
			break
		}

		if g.Field.IsGameOver() {
			fmt.Println(congratsWithWin)
			fmt.Println(gameOver)
			break
		}

		beach, scene := g.Field.MakeScene()

		g.view.RenderScene(scene)
		g.view.RenderMenu(beach.Characters)
		fmt.Println(questionSelectChar)

		id, err := g.userEnterHandler(beach.Characters)
		if err != nil {
			fmt.Print(err)
			fmt.Println()
			continue
		}

		g.Field.Transfer(beach, id)
	}
}

func (g *Game) userEnterHandler(chars []interfaces.Character) (int, error) {
	var charId int
	fmt.Scan(&charId)
	isRealId := false
	if charId == -1 {
		return charId, nil
	}
	for i := range chars {
		if chars[i] == nil || chars[i].GetIsPlayer() {
			continue
		}
		if chars[i].GetId() == charId {
			isRealId = true
			break
		}
	}
	if !isRealId {
		return 0, errors.New(enterError)
	}

	return charId, nil
}

// Необходимо учитывать где сейчас пользователь, на правом берегу или на левом
// В зависимости от этого, нужно определять, может ли кто-то, кого-то съесть
// Пользователь может перевозить только тех персонажей, которые находятся на его берегу
// Для этого нужно хранить состояние берегов и персонажей
