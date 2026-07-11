package dto

type CreateEnvVarRequest struct {
	Key      string `json:"key" binding:"required"`
	Value    string `json:"value"`
	IsSecret bool   `json:"is_secret"`
}

type CreateEnvironmentRequest struct {
	Name      string                `json:"name" binding:"required"`
	Variables []CreateEnvVarRequest `json:"variables"`
	Scope     string                `json:"scope" binding:"required"`
	ProjectID string                `json:"project_id"`
	ServiceID string                `json:"string_id"`
}

type UpdateEnvVarRequest struct {
	ID       uint   `json:"id"` // optional, if updating existing
	Key      string `json:"key" binding:"required"`
	Value    string `json:"value"`
	IsSecret bool   `json:"is_secret"`
}

type UpdateEnvironmentRequest struct {
	Name      string                `json:"name" binding:"required"`
	Variables []UpdateEnvVarRequest `json:"variables"`
}

type EnvironmentWithVarCount struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	VariableCount int64  `json:"variable_count"`
	UpdatedAt     string `json:"updatedAt"`
}

type ServiceEnvironmentResponse struct {
	Id        uint                  `json:"id"`
	Variables []UpdateEnvVarRequest `json:"variables"`
	Secrets   []Secret              `json:"secrets"`
}

type ServiceEnvironmentUpdateRequest struct {
	Id        uint                  `json:"id"`
	Variables []UpdateEnvVarRequest `json:"variables"`
	Secrets   []Secret              `json:"secrets"`
	Deploy    bool                  `json:"deploy"`
}
