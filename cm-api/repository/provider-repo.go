package repository

import (
	"cm-api/models"

	"gorm.io/gorm"
)

type ProviderRepo struct {
	db *gorm.DB
}

func NewProviderRepo(db *gorm.DB) *ProviderRepo {
	return &ProviderRepo{db: db}
}

func (r *ProviderRepo) GetByID(id uint) (*models.Provider, error) {
	var provider models.Provider
	err := r.db.First(&provider, id).Error
	return &provider, err
}

func (r *ProviderRepo) GetByUserID(userID uint) ([]models.Provider, error) {
	var providers []models.Provider
	err := r.db.Where("user_id = ?", userID).Find(&providers).Error
	return providers, err
}

func (r *ProviderRepo) Save(provider *models.Provider) error {
	return r.db.Save(provider).Error
}

func (r *ProviderRepo) GetDefaultByUserID(userID uint) (*models.Provider, error) {
	var provider models.Provider
	err := r.db.Where("user_id = ? AND default = ?", userID, true).First(&provider).Error
	return &provider, err
}

func (r *ProviderRepo) SetDefault(userID uint, providerID uint) error {
	// Start transaction
	tx := r.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Unset all defaults for the user
	if err := tx.Model(&models.Provider{}).Where("user_id = ?", userID).Update("default", false).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Set the specified provider as default
	if err := tx.Model(&models.Provider{}).Where("id = ? AND user_id = ?", providerID, userID).Update("default", true).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
