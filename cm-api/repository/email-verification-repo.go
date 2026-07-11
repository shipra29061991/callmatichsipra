package repository

import (
	"errors"
	"time"

	"cm-api/models"

	"gorm.io/gorm"
)

type EmailVerificationRepository struct {
	db *gorm.DB
}

func NewEmailVerificationRepo(db *gorm.DB) *EmailVerificationRepository {
	return &EmailVerificationRepository{db: db}
}

// Create creates a new email verification record
func (r *EmailVerificationRepository) Create(ev *models.EmailVerification) error {
	return r.db.Create(ev).Error
}

// FindByToken finds an email verification by token
func (r *EmailVerificationRepository) FindByToken(token string) (*models.EmailVerification, error) {
	var ev models.EmailVerification
	err := r.db.Where("token = ?", token).First(&ev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ev, err
}

// FindByEmail finds unverified email verification by email
func (r *EmailVerificationRepository) FindByEmail(email string) (*models.EmailVerification, error) {
	var ev models.EmailVerification
	err := r.db.Where("email = ? AND verified = ?", email, false).First(&ev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ev, err
}

// MarkAsVerified marks an email verification as verified
func (r *EmailVerificationRepository) MarkAsVerified(token string) error {
	return r.db.Model(&models.EmailVerification{}).
		Where("token = ?", token).
		Update("verified", true).Error
}

// DeleteExpired deletes expired email verification records
func (r *EmailVerificationRepository) DeleteExpired() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.EmailVerification{}).Error
}

// Delete deletes an email verification record
func (r *EmailVerificationRepository) Delete(token string) error {
	return r.db.Where("token = ?", token).Delete(&models.EmailVerification{}).Error
}
