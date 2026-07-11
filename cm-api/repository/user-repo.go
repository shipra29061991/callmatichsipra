package repository

import (
	"errors"

	"cm-api/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	return &user, err
}

func (r *UserRepository) GetOrCreateUser(email string) (models.User, error) {
	var user models.User

	// Try to find existing user
	err := r.db.Where("email = ?", email).First(&user).Error
	if err == nil {
		// User exists
		return user, nil
	}

	// If error is not "record not found", return error
	if err != gorm.ErrRecordNotFound {
		return user, err
	}

	// Create new user
	user = models.User{
		Email: email,
	}

	if err := r.db.Create(&user).Error; err != nil {
		return user, err
	}

	// Create default UserSettings for the new user
	userSettings := models.UserSettings{
		UserID:        user.ID,
		LogRetention:  100, // 100 days
		RevisionLimit: 10,
	}

	if err := r.db.Create(&userSettings).Error; err != nil {
		return user, err
	}

	return user, nil

}
