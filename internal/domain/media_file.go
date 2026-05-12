package domain

import (
	"time"

	"github.com/google/uuid"
)

type MediaFile struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	FileName    string
	FilePath    string
	MediaType   string
	DurationSec int

	CreatedAt time.Time
	UpdatedAt time.Time
}