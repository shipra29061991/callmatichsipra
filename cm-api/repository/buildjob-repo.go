package repository

import (
	"cm-api/models"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"gorm.io/gorm"
)

type JobTokenRepository struct {
	db *gorm.DB
}

func NewJobTokenRepository(db *gorm.DB) *JobTokenRepository {
	return &JobTokenRepository{
		db: db,
	}
}

func generateToken(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (r *JobTokenRepository) Create(
	jobID string,
	ttl time.Duration,
	issuedFor string,
) (string, error) {

	rawToken, err := generateToken(32)
	if err != nil {
		return "", err
	}

	var expiresAt *time.Time
	if ttl > 0 {
		t := time.Now().Add(ttl)
		expiresAt = &t
	}

	jt := &models.JobToken{
		JobID:     jobID,
		Token:     hashToken(rawToken),
		ExpiresAt: expiresAt,
		IssuedFor: issuedFor,
	}

	if err := r.db.Create(jt).Error; err != nil {
		return "", err
	}

	return rawToken, nil
}

func (r *JobTokenRepository) Validate(rawToken string) (*models.JobToken, error) {
	hashed := hashToken(rawToken)

	var jt models.JobToken
	err := r.db.
		Where("token = ?", hashed).
		Where("revoked_at IS NULL").
		Where("(expires_at IS NULL OR expires_at > ?)", time.Now()).
		First(&jt).
		Error

	if err != nil {
		return nil, err
	}

	// Optional: track usage
	_ = r.db.Model(&jt).
		Update("last_used_at", time.Now()).
		Error

	return &jt, nil
}

func (r *JobTokenRepository) RevokeByJobID(jobID string) error {
	now := time.Now()
	return r.db.
		Model(&models.JobToken{}).
		Where("job_id = ?", jobID).
		Update("revoked_at", &now).
		Error
}

func (r *JobTokenRepository) DeleteByJobID(jobID string) error {
	return r.db.
		Where("job_id = ?", jobID).
		Delete(&models.JobToken{}).
		Error
}

func (r *JobTokenRepository) CleanupExpired() error {
	return r.db.
		Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).
		Delete(&models.JobToken{}).
		Error
}

func (r *JobTokenRepository) ValidateForJob(rawToken, jobID string) (*models.JobToken, error) {
	jt, err := r.Validate(rawToken)
	if err != nil {
		return nil, err
	}

	if jt.JobID != jobID {
		return nil, errors.New("token does not belong to job")
	}

	return jt, nil
}
