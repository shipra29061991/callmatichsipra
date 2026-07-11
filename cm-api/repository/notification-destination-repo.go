package repository

import (
	"cm-api/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

type NotificationDestinationRepository interface {
	Create(ctx context.Context, destination *models.NotificationDestination) error
	GetByID(ctx context.Context, id uint) (*models.NotificationDestination, error)
	ListByUserID(ctx context.Context, userID uint) ([]models.NotificationDestination, error)
	ListEnabledByUserID(ctx context.Context, userID uint) ([]models.NotificationDestination, error)
	GetByIDAndUserID(ctx context.Context, id uint, userID uint) (*models.NotificationDestination, error)
	Update(ctx context.Context, destination *models.NotificationDestination) error
	Delete(ctx context.Context, id uint, userID uint) error
}

type notificationDestinationRepository struct {
	db *gorm.DB
}

func NewNotificationDestinationRepository(db *gorm.DB) NotificationDestinationRepository {
	return &notificationDestinationRepository{db: db}
}

func (r *notificationDestinationRepository) Create(ctx context.Context, destination *models.NotificationDestination) error {
	return r.db.WithContext(ctx).Create(destination).Error
}

func (r *notificationDestinationRepository) GetByID(ctx context.Context, id uint) (*models.NotificationDestination, error) {
	var destination models.NotificationDestination
	err := r.db.WithContext(ctx).First(&destination, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &destination, err
}

func (r *notificationDestinationRepository) ListByUserID(ctx context.Context, userID uint) ([]models.NotificationDestination, error) {
	var destinations []models.NotificationDestination
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&destinations).Error
	return destinations, err
}

func (r *notificationDestinationRepository) ListEnabledByUserID(ctx context.Context, userID uint) ([]models.NotificationDestination, error) {
	var destinations []models.NotificationDestination
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("enabled = ?", true).
		Order("created_at DESC").
		Find(&destinations).Error
	return destinations, err
}

func (r *notificationDestinationRepository) GetByIDAndUserID(ctx context.Context, id uint, userID uint) (*models.NotificationDestination, error) {
	var destination models.NotificationDestination
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		Where("user_id = ?", userID).
		First(&destination).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &destination, err
}

func (r *notificationDestinationRepository) Update(ctx context.Context, destination *models.NotificationDestination) error {
	return r.db.WithContext(ctx).Save(destination).Error
}

func (r *notificationDestinationRepository) Delete(ctx context.Context, id uint, userID uint) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Where("user_id = ?", userID).
		Delete(&models.NotificationDestination{}).Error
}
