package domain

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	ChatSessionID uuid.UUID `gorm:"type:uuid;not null"`

	Role    string
	Content string

	CreatedAt time.Time
}
