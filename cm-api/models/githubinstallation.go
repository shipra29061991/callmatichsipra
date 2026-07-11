package models

type GithubInstallation struct {
	BaseModel

	UserID uint `gorm:"index"`

	InstallationID int64  `gorm:"uniqueIndex;not null"`
	AppSlug        string `gorm:"size:100"`
	Username       string `gorm:"size:255"`
}
