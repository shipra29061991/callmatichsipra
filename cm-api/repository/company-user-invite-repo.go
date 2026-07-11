package repository

import (
	"errors"
	"time"

	"cm-api/models"

	"gorm.io/gorm"
)

type CompanyUserInviteRepository struct {
	db *gorm.DB
}

func NewCompanyUserInviteRepository(db *gorm.DB) *CompanyUserInviteRepository {
	return &CompanyUserInviteRepository{db: db}
}

func (r *CompanyUserInviteRepository) Create(invite *models.CompanyUserInvite) error {
	return r.db.Create(invite).Error
}

func (r *CompanyUserInviteRepository) Save(invite *models.CompanyUserInvite) error {
	return r.db.Save(invite).Error
}

func (r *CompanyUserInviteRepository) FindByToken(token string) (*models.CompanyUserInvite, error) {
	var invite models.CompanyUserInvite
	err := r.db.Where("token = ?", token).First(&invite).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &invite, err
}

func (r *CompanyUserInviteRepository) FindActiveByProjectAndEmail(projectID uint, email string) (*models.CompanyUserInvite, error) {
	var invite models.CompanyUserInvite
	err := r.db.
		Where("project_id = ? AND email = ? AND accepted_at IS NULL AND expires_at > ?", projectID, email, time.Now()).
		Order("created_at DESC").
		First(&invite).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &invite, err
}

func (r *CompanyUserInviteRepository) FindByEmailAndToken(email, token string) (*models.CompanyUserInvite, error) {
	var invite models.CompanyUserInvite
	err := r.db.
		Where("email = ? AND token = ?", email, token).
		First(&invite).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &invite, err
}

func (r *CompanyUserInviteRepository) ListByProjectID(projectID uint) ([]models.CompanyUserInvite, error) {
	var invites []models.CompanyUserInvite
	err := r.db.
		Where("project_id = ?", projectID).
		Order("created_at DESC").
		Find(&invites).Error
	return invites, err
}

func (r *CompanyUserInviteRepository) MarkAccepted(token string) error {
	now := time.Now()
	return r.db.Model(&models.CompanyUserInvite{}).
		Where("token = ?", token).
		Updates(map[string]any{
			"accepted_at": now,
		}).Error
}
