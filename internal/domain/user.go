package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email     string    `gorm:"unique;not null"`
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
