package repository

import (
	"cm-api/models"
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ServiceSettingsRepository interface {
	GetByServiceID(ctx context.Context, serviceID uint) (*models.ServiceSettings, error)
	EnsureDefaults(ctx context.Context, serviceID uint) (*models.ServiceSettings, error)
	Upsert(ctx context.Context, settings *models.ServiceSettings) error
	ListAutoDeployEnabledServiceIDs(ctx context.Context) ([]uint, error)
}

type serviceSettingsRepository struct {
	db *gorm.DB
}

func NewServiceSettingsRepository(db *gorm.DB) ServiceSettingsRepository {
	return &serviceSettingsRepository{db: db}
}

func (r *serviceSettingsRepository) GetByServiceID(ctx context.Context, serviceID uint) (*models.ServiceSettings, error) {
	var settings models.ServiceSettings
	err := r.db.WithContext(ctx).
		Where("service_id = ?", serviceID).
		First(&settings).Error
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (r *serviceSettingsRepository) EnsureDefaults(ctx context.Context, serviceID uint) (*models.ServiceSettings, error) {
	settings := &models.ServiceSettings{
		ServiceID:     serviceID,
		AutoScaling:   true,
		AutoDeploy:    true,
		PRPreviews:    false,
		Notifications: true,
	}

	if err := r.Upsert(ctx, settings); err != nil {
		return nil, err
	}

	return r.GetByServiceID(ctx, serviceID)
}

func (r *serviceSettingsRepository) Upsert(ctx context.Context, settings *models.ServiceSettings) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "service_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"auto_scaling":  settings.AutoScaling,
				"auto_deploy":   settings.AutoDeploy,
				"pr_previews":   settings.PRPreviews,
				"notifications": settings.Notifications,
			}),
		}).
		Create(settings).Error
}

func (r *serviceSettingsRepository) ListAutoDeployEnabledServiceIDs(ctx context.Context) ([]uint, error) {
	var serviceIDs []uint
	err := r.db.WithContext(ctx).
		Model(&models.ServiceSettings{}).
		Where("auto_deploy = ?", true).
		Pluck("service_id", &serviceIDs).Error

	return serviceIDs, err
}
