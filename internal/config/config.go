package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ilyakaznacheev/cleanenv"
)

var Cfg Config

type Field struct {
	Pic    string `yaml:"pic"`
	Length int    `yaml:"length"`
}

type Character struct {
	Id       int    `yaml:"id"`
	Name     string `yaml:"name"`
	Pic      string `yaml:"pic"`
	EatEnemy string `yaml:"eat-enemy"`
	IsPlayer bool   `yaml:"is-player"`
}

type Player struct {
	Name string `yaml:"name"`
	Pic  string `yaml:"pic"`
}

type Config struct {
	GameName   string      `yaml:"game-name"`
	Field      Field       `yaml:"field"`
	Player     Player      `yaml:"player"`
	Characters []Character `yaml:"characters"`
}

func InitConfig(path string) (*Config, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return &Config{}, fmt.Errorf("resolve config path: %w", err)
	}

	if _, err := os.Stat(absPath); errors.Is(err, os.ErrNotExist) {
		return &Config{}, fmt.Errorf("config file %s does not exist", absPath)
	} else if err != nil {
		return &Config{}, fmt.Errorf("stat config file: %w", err)
	}

	if err := cleanenv.ReadConfig(absPath, &Cfg); err != nil {
		return &Config{}, fmt.Errorf("read config: %w", err)
	}

	return &Cfg, nil
}
