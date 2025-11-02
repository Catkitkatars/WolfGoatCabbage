package entities

import "mygame/internal/config"

type Player struct {
	Name string
	Pic  string
}

func InitPlayer(player *config.Player) *Player {
	return &Player{
		Name: player.Name,
		Pic:  player.Pic,
	}
}
