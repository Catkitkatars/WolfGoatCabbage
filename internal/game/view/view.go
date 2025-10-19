package view

import (
	"fmt"
	"mygame/internal/game/interfaces"
	"strconv"
)

type View struct{}

func (v *View) RenderText(text string) {
	fmt.Println(text)
}

func (v *View) RenderScene(elems []string) {
	for _, elem := range elems {
		fmt.Printf("%s ", elem)
	}
	fmt.Println()
}

func (v *View) RenderMenu(elems []interfaces.Character) {
	fmt.Println()
	conter := 1
	for _, elem := range elems {
		if elem.GetIsPlayer() {
			continue
		}
		fmt.Println(strconv.Itoa(elem.GetId()) + " - " + elem.GetPic())
		conter++
	}
	fmt.Println("-1" + " - " + "Никого")
}
