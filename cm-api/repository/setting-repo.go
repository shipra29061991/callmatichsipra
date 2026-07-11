package repository

import (
	"cm-api/models"
	"context"

	"gorm.io/gorm"
)

type PrivateKeyConfigRepository struct {
	db *gorm.DB
}

func NewPrivateKeyConfigRepository(db *gorm.DB) *PrivateKeyConfigRepository {
	return &PrivateKeyConfigRepository{db: db}
}

func (r *PrivateKeyConfigRepository) Create(
	ctx context.Context,
	cfg *models.PrivateKeyConfig,
) error {
	return r.db.WithContext(ctx).Create(cfg).Error
}

func (r *PrivateKeyConfigRepository) GetById(
	ctx context.Context,
	id uint,
) (*models.PrivateKeyConfig, error) {
	var cfg models.PrivateKeyConfig
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&cfg).Error

	if err != nil {
		return nil, err
	}

	return &cfg, nil

}

func (r *PrivateKeyConfigRepository) GetByUsername(
	ctx context.Context,
	username string,
) (*models.PrivateKeyConfig, error) {
	var cfg models.PrivateKeyConfig
	err := r.db.WithContext(ctx).
		Where("username = ?", username).
		First(&cfg).Error

	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *PrivateKeyConfigRepository) DeleteByUsername(
	ctx context.Context,
	username string,
) error {
	return r.db.WithContext(ctx).
		Where("username = ?", username).
		Delete(&models.PrivateKeyConfig{}).Error
}

func (r *PrivateKeyConfigRepository) DeleteById(
	ctx context.Context,
	id uint,
) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&models.PrivateKeyConfig{}).Error
}

func (r *PrivateKeyConfigRepository) List(
	ctx context.Context,
	userID uint,
) ([]models.PrivateKeyConfig, error) {

	var configs []models.PrivateKeyConfig

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&configs).Error

	return configs, err
}

// Update updates an existing PrivateKeyConfig
func (r *PrivateKeyConfigRepository) Update(
	ctx context.Context,
	cfg *models.PrivateKeyConfig,
) error {
	return r.db.WithContext(ctx).
		Model(&models.PrivateKeyConfig{}).
		Where("id = ?", cfg.ID).
		Updates(cfg).Error
}
