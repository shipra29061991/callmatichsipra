package repository

import (
	"cm-api/dto"
	"cm-api/models"
	"context"

	"gorm.io/gorm"
)

type EnvironmentRepository struct {
	db *gorm.DB
}

func NewEnvironmentRepository(db *gorm.DB) *EnvironmentRepository {
	return &EnvironmentRepository{db: db}
}

func (r *EnvironmentRepository) Create(
	ctx context.Context,
	env *models.Environment,
) error {
	return r.db.WithContext(ctx).Create(env).Error
}

func (r *EnvironmentRepository) GetByID(
	ctx context.Context,
	id uint,
) (*models.Environment, error) {
	var env models.Environment
	err := r.db.WithContext(ctx).
		Preload("Variables").
		First(&env, id).Error
	if err != nil {
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepository) GetByName(
	ctx context.Context,
	name string,
) (*models.Environment, error) {
	var env models.Environment
	err := r.db.WithContext(ctx).
		Preload("Variables").
		Where("name = ?", name).
		First(&env).Error
	if err != nil {
		return nil, err
	}
	return &env, nil
}

func (r *EnvironmentRepository) List(
	ctx context.Context,
	userID uint,
) ([]models.Environment, error) {
	var envs []models.Environment

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&envs).Error

	return envs, err
}

func (r *EnvironmentRepository) Delete(
	ctx context.Context,
	id uint,
) error {
	return r.db.WithContext(ctx).
		Delete(&models.Environment{}, id).Error
}

func (r *EnvironmentRepository) ListWithVariableCount(
	ctx context.Context,
	userID uint,
	scope *string,
	projectId *uint,
) ([]dto.EnvironmentWithVarCount, error) {

	var result []dto.EnvironmentWithVarCount

	q := r.db.WithContext(ctx).
		Table("environment_mappings").
		Select(`
			environments.id,
			environments.name,envs
			COUNT(environment_variables.id) AS variable_count,
			environments.updated_at
		`).
		Joins(`
			JOIN environments
				ON environment_mappings.environment_id = environments.id
			LEFT JOIN environment_variables
				ON environment_variables.environment_id = environments.id
		`).
		Where("environment_mappings.scope = ?", scope).
		Where("environments.user_id = ?", userID).
		Group("environments.id").
		Order("environments.updated_at DESC")

	if projectId != nil {
		q = q.Where("environment_mappings.project_id = ?", projectId)
	}

	err := q.Scan(&result).Error
	return result, err
}
