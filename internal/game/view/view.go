package view

import (
	"fmt"
	"mygame/internal/config"
	"mygame/internal/game/entities"
	"strconv"
)

type View struct {
	Field *config.Field
}

func (v *View) Render(elems []string) *View {
	for _, elem := range elems {
		fmt.Printf("%s ", elem)
	}
	fmt.Println()
	return v
}

func (v *View) Menu(elems []entities.Character) {
	fmt.Println()
	conter := 1
	for _, elem := range elems {
		fmt.Println(elem.Pic + " - " + strconv.Itoa(elem.Id))
		conter++
	}
}
