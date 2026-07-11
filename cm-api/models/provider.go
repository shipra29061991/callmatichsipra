package models

type Provider struct {
	BaseModel

	UserID         uint   `gorm:"not null;index"`
	Name           string `gorm:"size:100;not null"` // e.g., "GitHub", "SSH"
	Username       string `gorm:"size:255"`
	InstallationID int64  `gorm:"not null"`
	AppSlug        string `gorm:"size:100"`
	Default        bool   `gorm:"default:false"`
}
