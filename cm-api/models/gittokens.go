package models

import "time"

type GithubToken struct {
	BaseModel

	UserID uint `gorm:"not null;index;uniqueIndex:idx_provider_user"`
	User   User `gorm:"foreignKey:UserID;references:ID"`

	Provider string `gorm:"size:50;not null;uniqueIndex:idx_provider_user;uniqueIndex:idx_provider_account"`

	// GitHub-side identity
	GithubUserID int64  `gorm:"not null;uniqueIndex:idx_provider_account"` // Provider-side numeric ID or a stable derived ID
	GithubLogin  string `gorm:"size:100"`                                  // optional but useful (username)

	AccessToken        string `gorm:"type:text;not null"`
	RefreshToken       string `gorm:"type:text"`
	TokenType          string `gorm:"size:20"`
	Expiry             time.Time
	RefreshTokenExpiry time.Time
}
