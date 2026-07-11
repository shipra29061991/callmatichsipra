package repository

import (
	"errors"

	"cm-api/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CompanyUserRepository struct {
	db *gorm.DB
}

func NewCompanyUserRepository(db *gorm.DB) *CompanyUserRepository {
	return &CompanyUserRepository{db: db}
}

func (r *CompanyUserRepository) Upsert(projectID, userID uint, permission models.ProjectPermission) error {
	member := models.CompanyUser{
		ProjectID:  projectID,
		UserID:     userID,
		Permission: permission,
	}

	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "project_id"},
			{Name: "user_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"permission", "updated_at"}),
	}).Create(&member).Error
}

func (r *CompanyUserRepository) FindByProjectAndUser(projectID, userID uint) (*models.CompanyUser, error) {
	var member models.CompanyUser
	err := r.db.Where("project_id = ? AND user_id = ?", projectID, userID).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &member, err
}

func (r *CompanyUserRepository) HasPermission(userID, projectID uint, required models.ProjectPermission) (bool, error) {
	var project models.Project
	if err := r.db.Select("id", "user_id").First(&project, projectID).Error; err != nil {
		return false, err
	}

	if project.UserID == userID {
		return true, nil
	}

	member, err := r.FindByProjectAndUser(projectID, userID)
	if err != nil {
		return false, err
	}
	if member == nil {
		return false, nil
	}

	return member.Permission.Allows(required), nil
}

func (r *CompanyUserRepository) ListByProjectID(projectID uint) ([]models.CompanyUser, error) {
	var members []models.CompanyUser
	err := r.db.
		Preload("User").
		Where("project_id = ?", projectID).
		Order("created_at ASC").
		Find(&members).Error
	return members, err
}
