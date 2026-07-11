package repository

import (
	"cm-api/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

type OutputEndpointRepository interface {
	Create(ctx context.Context, endpoint *models.OutputEndpoint) error
	ListByUserID(ctx context.Context, userID uint) ([]models.OutputEndpoint, error)
	GetByIDAndUserID(ctx context.Context, id uint, userID uint) (*models.OutputEndpoint, error)
	Update(ctx context.Context, endpoint *models.OutputEndpoint) error
	Delete(ctx context.Context, id uint, userID uint) error
}

type outputEndpointRepository struct {
	db *gorm.DB
}

func NewOutputEndpointRepository(db *gorm.DB) OutputEndpointRepository {
	return &outputEndpointRepository{db: db}
}

func (r *outputEndpointRepository) Create(ctx context.Context, endpoint *models.OutputEndpoint) error {
	return r.db.WithContext(ctx).Create(endpoint).Error
}

func (r *outputEndpointRepository) ListByUserID(ctx context.Context, userID uint) ([]models.OutputEndpoint, error) {
	var endpoints []models.OutputEndpoint
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&endpoints).Error
	return endpoints, err
}

func (r *outputEndpointRepository) GetByIDAndUserID(ctx context.Context, id uint, userID uint) (*models.OutputEndpoint, error) {
	var endpoint models.OutputEndpoint
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Where("user_id = ?", userID).
		First(&endpoint).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &endpoint, err
}

func (r *outputEndpointRepository) Update(ctx context.Context, endpoint *models.OutputEndpoint) error {
	return r.db.WithContext(ctx).Save(endpoint).Error
}

func (r *outputEndpointRepository) Delete(ctx context.Context, id uint, userID uint) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Where("user_id = ?", userID).
		Delete(&models.OutputEndpoint{}).Error
}
