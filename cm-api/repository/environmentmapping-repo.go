package repository

import (
	"cm-api/models"
	"context"

	"gorm.io/gorm"
)

type EnvironmentMappingRepository struct {
	db *gorm.DB
}

func NewEnvironmentMappingRepository(db *gorm.DB) *EnvironmentMappingRepository {
	return &EnvironmentMappingRepository{db: db}
}

func (r *EnvironmentMappingRepository) Create(
	ctx context.Context,
	mapping *models.EnvironmentMapping,
) error {
	if err := mapping.Validate(); err != nil {
		return err
	}

	return r.db.WithContext(ctx).Create(mapping).Error
}

func (r *EnvironmentMappingRepository) GetByID(
	ctx context.Context,
	id uint,
) (*models.EnvironmentMapping, error) {
	var mapping models.EnvironmentMapping

	err := r.db.WithContext(ctx).
		Preload("Environment").
		Preload("Project").
		Preload("Service").
		First(&mapping, id).Error

	if err != nil {
		return nil, err
	}

	return &mapping, nil
}

func (r *EnvironmentMappingRepository) List(
	ctx context.Context,
) ([]models.EnvironmentMapping, error) {
	var mappings []models.EnvironmentMapping

	err := r.db.WithContext(ctx).
		Preload("Environment").
		Find(&mappings).Error

	return mappings, err
}

func (r *EnvironmentMappingRepository) GetGlobal(
	ctx context.Context,
) ([]models.EnvironmentMapping, error) {
	var mappings []models.EnvironmentMapping

	err := r.db.WithContext(ctx).
		Where("scope = ?", models.MappingScopeGlobal).
		Preload("Environment").
		Find(&mappings).Error

	return mappings, err
}

func (r *EnvironmentMappingRepository) GetByProject(
	ctx context.Context,
	projectID uint,
) ([]models.EnvironmentMapping, error) {
	var mappings []models.EnvironmentMapping

	err := r.db.WithContext(ctx).
		Where("scope = ? AND project_id = ?", models.MappingScopeProject, projectID).
		Preload("Environment").
		Find(&mappings).Error

	return mappings, err
}

func (r *EnvironmentMappingRepository) GetByService(
	ctx context.Context,
	serviceID uint,
) ([]models.EnvironmentMapping, error) {
	var mappings []models.EnvironmentMapping

	err := r.db.WithContext(ctx).
		Where("scope = ? AND service_id = ?", string(models.MappingScopeService), serviceID).
		Preload("Environment").
		Find(&mappings).Error

	return mappings, err
}

func (r *EnvironmentMappingRepository) GetDefaultByService(
	ctx context.Context,
	serviceId uint,
) (models.EnvironmentMapping, error) {
	var mapping models.EnvironmentMapping

	err := r.db.WithContext(ctx).
		Where(
			"scope = ? AND service_id = ? AND cascaded IS NULL",
			string(models.MappingScopeService),
			serviceId,
		).
		Preload("Environment").
		First(&mapping).Error

	return mapping, err

}

func (r *EnvironmentMappingRepository) Update(
	ctx context.Context,
	mapping *models.EnvironmentMapping,
) error {
	if err := mapping.Validate(); err != nil {
		return err
	}

	return r.db.WithContext(ctx).
		Model(&models.EnvironmentMapping{}).
		Where("id = ?", mapping.ID).
		Updates(mapping).Error
}

func (r *EnvironmentMappingRepository) Delete(
	ctx context.Context,
	id uint,
) error {
	return r.db.WithContext(ctx).
		Delete(&models.EnvironmentMapping{}, id).Error
}

func (r *EnvironmentMappingRepository) IsEnvironmentNameUniqueInScope(
	ctx context.Context,
	envName string,
	scope models.MappingScope,
	projectID *uint,
	serviceID *uint,
	excludeEnvID *uint,
) (bool, error) {

	q := r.db.WithContext(ctx).
		Model(&models.EnvironmentMapping{}).
		Joins("JOIN environments e ON e.id = environment_mappings.environment_id").
		Where("environment_mappings.scope = ?", scope).
		Where("e.name = ?", envName)

	switch scope {
	case models.MappingScopeGlobal:
		q = q.Where(
			"environment_mappings.project_id IS NULL AND environment_mappings.service_id IS NULL",
		)

	case models.MappingScopeProject:
		q = q.Where("environment_mappings.project_id = ?", projectID)

	case models.MappingScopeService:
		q = q.Where("environment_mappings.service_id = ?", serviceID)
	}

	if excludeEnvID != nil {
		q = q.Where("e.id <> ?", *excludeEnvID)
	}

	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}

	return count == 0, nil
}
