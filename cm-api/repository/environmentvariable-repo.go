package repository

import (
	"cm-api/models"
	"context"

	"gorm.io/gorm"
)

type EnvironmentVariableRepository struct {
	db *gorm.DB
}

func NewEnvironmentVariableRepository(
	db *gorm.DB,
) *EnvironmentVariableRepository {
	return &EnvironmentVariableRepository{db: db}
}

func (r *EnvironmentVariableRepository) Create(
	ctx context.Context,
	variable *models.EnvironmentVariable,
) error {
	return r.db.WithContext(ctx).Create(variable).Error
}

func (r *EnvironmentVariableRepository) CreateBulk(
	ctx context.Context,
	variables []models.EnvironmentVariable,
) error {
	if len(variables) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&variables).Error
}

func (r *EnvironmentVariableRepository) GetByEnvironmentID(
	ctx context.Context,
	envID uint,
) ([]models.EnvironmentVariable, error) {
	var vars []models.EnvironmentVariable
	err := r.db.WithContext(ctx).
		Where("environment_id = ?", envID).
		Order("key ASC").
		Find(&vars).Error
	return vars, err
}

func (r *EnvironmentVariableRepository) GetByKey(
	ctx context.Context,
	envID uint,
	key string,
) (*models.EnvironmentVariable, error) {
	var v models.EnvironmentVariable
	err := r.db.WithContext(ctx).
		Where("environment_id = ? AND key = ?", envID, key).
		First(&v).Error
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *EnvironmentVariableRepository) Update(
	ctx context.Context,
	variable *models.EnvironmentVariable,
) error {
	return r.db.WithContext(ctx).Save(variable).Error
}

func (r *EnvironmentVariableRepository) Delete(
	ctx context.Context,
	id uint,
) error {
	return r.db.WithContext(ctx).
		Delete(&models.EnvironmentVariable{}, id).Error
}

func (r *EnvironmentVariableRepository) DeleteByEnvironmentID(
	ctx context.Context,
	envID uint,
) error {
	return r.db.WithContext(ctx).
		Where("environment_id = ?", envID).
		Delete(&models.EnvironmentVariable{}).Error
}
