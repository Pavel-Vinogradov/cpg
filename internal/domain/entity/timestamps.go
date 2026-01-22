package entity

import "time"

// Timestamps — базовая структура для created_at / updated_at
type Timestamps struct {
	CreatedAt time.Time `pg:"created_at"`
	UpdatedAt time.Time `pg:"updated_at"`
}
