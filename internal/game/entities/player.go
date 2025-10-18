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

func (p *Player) Do() string {
	return "Player " + p.Name + " is doing something"
}
