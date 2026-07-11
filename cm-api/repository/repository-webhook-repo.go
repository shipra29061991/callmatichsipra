package repository

import (
	"cm-api/models"
	"context"

	"gorm.io/gorm"
)

type RepositoryWebhookRepository interface {
	GetByProviderAndRepoPath(ctx context.Context, provider string, repoPath string) (*models.RepositoryWebhook, error)
	Save(ctx context.Context, webhook *models.RepositoryWebhook) error
	DeleteByProviderAndRepoPath(ctx context.Context, provider string, repoPath string) error
}

type repositoryWebhookRepository struct {
	db *gorm.DB
}

func NewRepositoryWebhookRepository(db *gorm.DB) RepositoryWebhookRepository {
	return &repositoryWebhookRepository{db: db}
}

func (r *repositoryWebhookRepository) GetByProviderAndRepoPath(ctx context.Context, provider string, repoPath string) (*models.RepositoryWebhook, error) {
	var webhook models.RepositoryWebhook
	err := r.db.WithContext(ctx).
		Where("LOWER(provider) = LOWER(?) AND LOWER(repo_path) = LOWER(?)", provider, repoPath).
		First(&webhook).Error
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

func (r *repositoryWebhookRepository) Save(ctx context.Context, webhook *models.RepositoryWebhook) error {
	return r.db.WithContext(ctx).Save(webhook).Error
}

func (r *repositoryWebhookRepository) DeleteByProviderAndRepoPath(ctx context.Context, provider string, repoPath string) error {
	return r.db.WithContext(ctx).
		Where("LOWER(provider) = LOWER(?) AND LOWER(repo_path) = LOWER(?)", provider, repoPath).
		Delete(&models.RepositoryWebhook{}).Error
}
