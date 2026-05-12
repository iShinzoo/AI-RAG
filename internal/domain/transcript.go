package domain

import (
	"time"

	"github.com/google/uuid"
)

type Transcript struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	MediaFileID uuid.UUID `gorm:"type:uuid;not null"`
	Content     string

	CreatedAt time.Time
	UpdatedAt time.Time
}
