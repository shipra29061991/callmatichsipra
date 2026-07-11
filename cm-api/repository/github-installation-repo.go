package repository

import (
	"cm-api/models"

	"gorm.io/gorm"
)

type GithubInstallationRepo struct {
	db *gorm.DB
}

func NewGithubInstallationRepo(db *gorm.DB) *GithubInstallationRepo {
	return &GithubInstallationRepo{db: db}
}

func (r *GithubInstallationRepo) GetByUserID(userID uint) (*models.GithubInstallation, error) {
	var installation models.GithubInstallation
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").First(&installation).Error
	return &installation, err
}

func (r *GithubInstallationRepo) Save(installation *models.GithubInstallation) error {
	return r.db.Save(installation).Error
}
