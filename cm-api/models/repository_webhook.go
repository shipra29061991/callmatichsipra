package models

type RepositoryWebhook struct {
	BaseModel

	Provider string `gorm:"size:50;not null;uniqueIndex:idx_provider_repo_webhook"`
	RepoPath string `gorm:"size:255;not null;uniqueIndex:idx_provider_repo_webhook"`
	HookID   int64  `gorm:"not null"`
	HookUUID string `gorm:"size:100"`
	URL      string `gorm:"size:2000"`
}
