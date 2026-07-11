package dto

import "cm-api/models"

type CreateProjectDTO struct {
	Name string `json:"name" binding:"required"`
}

type UpdateProjectDTO struct {
	Name string `json:"name" binding:"required"`
}

type ProjectResponseDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type GrantProjectAccessDTO struct {
	Email      string                   `json:"email" binding:"required,email"`
	Permission models.ProjectPermission `json:"permission" binding:"required"`
}

type ProjectAccessDTO struct {
	UserID     uint                     `json:"userId"`
	Email      string                   `json:"email"`
	Permission models.ProjectPermission `json:"permission"`
}

type EnvironmentList struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
