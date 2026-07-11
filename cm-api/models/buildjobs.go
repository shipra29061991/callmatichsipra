package models

import (
	"time"

	"gorm.io/gorm"
)

type JobToken struct {
	ID uint `gorm:"primaryKey"`

	// Job identity (could be JobID, PodUID, ExecutionID, etc.)
	JobID string `gorm:"index;not null"`

	// Actual token used for auth
	Token string `gorm:"uniqueIndex;not null"`

	// Lifecycle
	ExpiresAt *time.Time `gorm:"index"` // optional TTL
	RevokedAt *time.Time `gorm:"index"`

	// Metadata (optional but useful)
	IssuedFor  string // e.g. "job-runner", "worker", "scheduler"
	LastUsedAt *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"` // soft delete (optional)
}
