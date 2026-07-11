package repository

import (
	"cm-api/models"

	"gorm.io/gorm"
)

type GithubTokenRepo struct {
	db *gorm.DB
}

func NewGithubTokenRepo(db *gorm.DB) *GithubTokenRepo {
	return &GithubTokenRepo{db: db}
}

func (r *GithubTokenRepo) GetByUserID(userID uint) (*models.GithubToken, error) {
	var token models.GithubToken
	err := r.db.Where("user_id = ?", userID).First(&token).Error
	return &token, err
}

func (r *GithubTokenRepo) Save(token *models.GithubToken) error {
	return r.db.Save(token).Error
}
