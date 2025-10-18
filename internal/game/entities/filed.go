package entities

import "mygame/internal/config"

func InitField(field *config.Field) []string {
	prepare := make([]string, 0, field.Length)
	for i := 0; i < field.Length; i++ {
		prepare = append(prepare, field.Pic)
	}
	return prepare
}
