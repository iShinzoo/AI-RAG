package domain

import (
	"time"

	"github.com/google/uuid"
)

type Document struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	FileName    string
	FilePath    string
	ContentType string
	Size        int64

	CreatedAt time.Time
	UpdatedAt time.Time
}