package entities

import "mygame/internal/config"

type Player struct {
	Id       int
	Name     string
	Pic      string
	EatEnemy string
	IsPlayer bool
}

func InitPlayer(player *config.Character) *Player {
	return &Player{
		Id:       player.Id,
		Name:     player.Name,
		Pic:      player.Pic,
		EatEnemy: player.EatEnemy,
		IsPlayer: player.IsPlayer,
	}
}

func (p *Player) Do(charName string) bool {
	return false
}

func (p *Player) GetIsPlayer() bool {
	return p.IsPlayer
}

func (p *Player) GetPic() string {
	return p.Pic
}

func (p *Player) GetName() string {
	return p.Name
}

func (p *Player) GetId() int {
	return p.Id
}
