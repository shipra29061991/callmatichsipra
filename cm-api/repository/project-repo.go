package repository

import (
	"cm-api/models"

	"gorm.io/gorm"
)

// type ProjectRepository interface {
// 	Create(project *models.Project) error
// 	FindAll(userId uint) ([]models.Project, error)
// 	FindByID(id uint) (*models.Project, error)
// 	Update(project *models.Project) error
// 	Delete(id uint) error
// }

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db}
}

func (r *ProjectRepository) Create(project *models.Project) error {
	return r.db.Create(project).Error
}

func (r *ProjectRepository) FindAll(userId uint) ([]models.Project, error) {
	var projects []models.Project
	err := r.db.
		Model(&models.Project{}).
		Distinct("projects.*").
		Joins("LEFT JOIN company_users ON company_users.project_id = projects.id").
		Where("projects.user_id = ? OR company_users.user_id = ?", userId, userId).
		Find(&projects).Error
	return projects, err
}

func (r *ProjectRepository) FindByID(id uint) (*models.Project, error) {
	var project models.Project
	err := r.db.First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *ProjectRepository) Update(project *models.Project) error {
	return r.db.Save(project).Error
}

func (r *ProjectRepository) Delete(id uint) error {
	return r.db.Delete(&models.Project{}, id).Error
}
