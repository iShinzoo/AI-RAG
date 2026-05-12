package domain

import (
	"time"

	"github.com/google/uuid"
)

type ChatSession struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID uuid.UUID `gorm:"type:uuid;not null"`
	Title  string

	CreatedAt time.Time
	UpdatedAt time.Time
}
