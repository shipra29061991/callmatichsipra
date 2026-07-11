package auth

import (
	"cm-api/models"
	"cm-api/repository"
	"cm-api/utils"
)

const AdminEmail = "admin@system.local"

func EnsureAdminUser(
	userRepo *repository.UserRepository,
	plainPassword string,
) (*models.User, error) {

	// 1. Check if admin already exists
	admin, err := userRepo.FindByEmail(AdminEmail)
	if err != nil {
		return nil, err
	}

	if admin != nil {
		// Admin already exists → idempotent
		return admin, nil
	}

	// 2. Hash password
	hashedPassword, err := utils.HashPassword(plainPassword)
	if err != nil {
		return nil, err
	}

	// 3. Create admin user
	admin = &models.User{
		Email:    AdminEmail,
		Password: hashedPassword,
	}

	if err := userRepo.Create(admin); err != nil {
		return nil, err
	}

	return admin, nil
}
