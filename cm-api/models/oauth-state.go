package models

import "time"

type OAuthState struct {
	BaseModel

	// Random state sent to GitHub
	State string `gorm:"size:128;uniqueIndex;not null"`

	// Internal user initiating OAuth
	UserID uint

	// Provider (future-proof: github, gitlab, etc.)
	Provider string `gorm:"size:50;not null;index"`

	RequestType string `gorm:"size:50;not null;index"`

	ReturnURL string `gorm:"size:2048"`

	// Expiry for cleanup / security
	ExpiresAt time.Time `gorm:"not null"`
}
