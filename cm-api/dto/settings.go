package dto

type CreatePrivateKeyConfigMapRequest struct {
	Username   string `json:"username" binding:"required"`
	PrivateKey string `json:"privateKey" binding:"required"`
}

type PrivateKeyConfigResponse struct {
	Id uint `json:"id" binding:"required"`
}

type PrivateKeyConfigListResponse struct {
	ID       uint   `json:"id" binding:"required"`
	Username string `json:"username" binding:"required"`
}
