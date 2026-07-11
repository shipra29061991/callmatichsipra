package models

import "time"

type NotificationOAuthState struct {
	BaseModel

	State         string    `gorm:"size:128;uniqueIndex;not null"`
	UserID        uint      `gorm:"not null;index"`
	DestinationID uint      `gorm:"not null;index"`
	ReturnURL     string    `gorm:"size:2048"`
	ExpiresAt     time.Time `gorm:"not null;index"`
}

func (NotificationOAuthState) TableName() string {
	return "notification_oauth_states"
}
