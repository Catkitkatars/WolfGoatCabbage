package view

import (
	"fmt"
	"mygame/internal/config"
	"mygame/internal/game/entities"
)

type View struct {
	field string
}

func InitView(cfg *config.Config) *View {
	field := ""
	for i := 1; i <= config.Cfg.Field.Length; i++ {
		field += config.Cfg.Field.Pic
	}
	return &View{
		field: field,
	}
}

func (v *View) RenderText(text string) {
	fmt.Println(text)
}

func (v *View) RenderError(err error) {

}

func (v *View) RenderScene(f *entities.Field, p *entities.Player) {
	var prepeard []string

	if f.Left.IsPlayerHere {
		prepeard = append(prepeard, p.Pic)
	}
	for _, char := range f.Left.Characters {
		prepeard = append(prepeard, char.Pic)
	}
	prepeard = append(prepeard, v.field)
	for _, char := range f.Right.Characters {
		prepeard = append(prepeard, char.Pic)
	}
	if f.Right.IsPlayerHere {
		prepeard = append(prepeard, p.Pic)
	}

	for _, elem := range prepeard {
		fmt.Printf("%s ", elem)
	}
	fmt.Println()
}

func (v *View) RenderMenu(f *entities.Field) []string {
	fmt.Println("Кого перевозим?")
	names := make([]string, 0, cap(f.Left.Characters))
	if f.Left.IsPlayerHere {
		for i, char := range f.Left.Characters {
			fmt.Printf("%d - %s\n", i, char.Pic)
			names = append(names, char.Name)
		}
	} else {
		for i, char := range f.Right.Characters {
			fmt.Printf("%d - %s\n", i, char.Pic)
			names = append(names, char.Name)
		}
	}

	fmt.Println("-1 - Никого")

	return names
}
