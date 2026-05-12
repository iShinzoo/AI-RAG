package domain

import (
	"time"

	"github.com/google/uuid"
)

type Embedding struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	ChunkID uuid.UUID `gorm:"type:uuid;not null"`

	Vector string `gorm:"type:vector(1536)"`

	CreatedAt time.Time
}
