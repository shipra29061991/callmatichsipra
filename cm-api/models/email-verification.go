package models

import (
	"time"
)

// EmailVerification stores email verification tokens
type EmailVerification struct {
	BaseModel
	Email        string    `gorm:"index;not null"`
	Token        string    `gorm:"index;not null;uniqueIndex"`
	ExpiresAt    time.Time `gorm:"not null;index"`
	Verified     bool      `gorm:"default:false"`
	PasswordHash string    // Temporarily store password hash until verified
	InviteToken  string    `gorm:"index"`
}

// TableName specifies the table name
func (EmailVerification) TableName() string {
	return "email_verifications"
}
