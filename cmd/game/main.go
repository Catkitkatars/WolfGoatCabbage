package main

import (
	"mygame/internal/config"
	"mygame/internal/game"
)

func main() {
	cfg, err := config.InitConfig("config/local.yaml")

	if err != nil {
		panic(err)
	}

	game := game.InitGame(cfg)
	game.Run()
}
