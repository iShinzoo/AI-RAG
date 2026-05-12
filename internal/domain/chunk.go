package domain

import (
	"time"

	"github.com/google/uuid"
)

type Chunk struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	DocumentID   *uuid.UUID
	TranscriptID *uuid.UUID

	Content  string
	Position int

	CreatedAt time.Time
}
