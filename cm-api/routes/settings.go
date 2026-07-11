package routes

import (
	"cm-api/bitbucket"
	"cm-api/dto"
	"cm-api/github"
	"cm-api/gitlab"
	"cm-api/models"
	"cm-api/repository"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/ssh"
	"gorm.io/gorm"
)

// type SettingHandler struct {
// 	repo *repository.ProjectRepository
// }

// func NewSettingHandler(db *gorm.DB) *SettingHandler {
// 	return &SettingHandler{
// 		repo: repository.NewProjectRepository(db),
// 	}
// }

type PrivateKeyConfigHandler struct {
	repo         *repository.PrivateKeyConfigRepository
	providerRepo *repository.ProviderRepo
	db           *gorm.DB
}

func NewPrivateKeyConfigHandler(db *gorm.DB) *PrivateKeyConfigHandler {
	return &PrivateKeyConfigHandler{
		repo:         repository.NewPrivateKeyConfigRepository(db),
		providerRepo: repository.NewProviderRepo(db),
		db:           db,
	}
}

func ValidateEncryptedSSHKey(pemData []byte, passphrase string) error {
	if passphrase == "" {
		_, err := ssh.ParsePrivateKey(
			pemData,
		)
		return err
	} else {
		_, err := ssh.ParsePrivateKeyWithPassphrase(
			pemData,
			[]byte(passphrase),
		)
		return err
	}

}

// func (h *PrivateKeyConfigHandler) Create(c *gin.Context) {

// 	var req dto.CreatePrivateKeyConfigMapRequest

// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	err := ValidateEncryptedSSHKey([]byte(req.PrivateKey), "")

// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	cfg := &models.PrivateKeyConfig{
// 		UserID:     c.GetUint("userId"),
// 		Username:   req.Username,
// 		PrivateKey: req.PrivateKey,
// 	}

// 	if err := h.repo.Create(c.Request.Context(), cfg); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"message": "private key config created",
// 	})
// }

func (h *PrivateKeyConfigHandler) Create(c *gin.Context) {

	var (
		username   string
		privateKey string
	)

	// Check content type
	contentType := c.ContentType()

	if contentType == "application/json" {
		// ---- JSON BODY ----
		var req dto.CreatePrivateKeyConfigMapRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		username = req.Username
		privateKey = req.PrivateKey

	} else {
		// ---- MULTIPART FORM (file OR text field) ----
		username = c.PostForm("username")

		// Try reading file
		file, err := c.FormFile("privateKeyFile")
		if err == nil {
			// File exists
			f, err := file.Open()
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			defer f.Close()

			data, err := io.ReadAll(f)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			privateKey = string(data)
		} else {
			// If no file, try text field
			privateKey = c.PostForm("privateKey")
		}
	}

	// Validate required fields
	if username == "" || privateKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "username and private key are required",
		})
		return
	}

	// Validate SSH key
	if err := ValidateEncryptedSSHKey([]byte(privateKey), ""); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	cfg := &models.PrivateKeyConfig{
		UserID:     c.GetUint("userId"),
		Username:   username,
		PrivateKey: privateKey,
	}

	// Start transaction
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(cfg).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Check if user has any existing providers
	var providerCount int64
	if err := tx.Model(&models.Provider{}).Where("user_id = ?", cfg.UserID).Count(&providerCount).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Create provider for SSH
	provider := &models.Provider{
		UserID:         cfg.UserID,
		Name:           "SSH",
		InstallationID: int64(cfg.ID),
		Default:        providerCount == 0, // Set as default if it's the first provider
	}

	if err := tx.Create(provider).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "private key config created",
	})
}

func (h *PrivateKeyConfigHandler) Delete(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Start transaction
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Delete the provider first (InstallationID = id, Name = "SSH")
	if err := tx.Where("installation_id = ? AND name = ?", id, "SSH").Delete(&models.Provider{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Delete the private key config
	if err := tx.Where("id = ?", id).Delete(&models.PrivateKeyConfig{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": true,
	})

}

func (h *PrivateKeyConfigHandler) ListUsernames(c *gin.Context) {
	configs, err := h.repo.List(c.Request.Context(), c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"usernames": configs,
	})
}

func (h *PrivateKeyConfigHandler) List(c *gin.Context) {
	configs, err := h.repo.List(c.Request.Context(), c.GetUint("userId"))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	var resp = []dto.PrivateKeyConfigListResponse{}
	for _, cfg := range configs {
		resp = append(resp, dto.PrivateKeyConfigListResponse{
			ID:       cfg.ID,
			Username: cfg.Username,
		})
	}

	c.JSON(http.StatusOK, resp)
}

// GetPrivateKey retrieves a specific private key config by ID
func (h *PrivateKeyConfigHandler) GetPrivateKey(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	cfg, err := h.repo.GetById(c, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Ensure user owns this private key
	if cfg.UserID != c.GetUint("userId") {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":         cfg.ID,
		"username":   cfg.Username,
		"privateKey": cfg.PrivateKey,
	})
}

// UpdatePrivateKey updates a private key config by ID
func (h *PrivateKeyConfigHandler) UpdatePrivateKey(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var (
		username   string
		privateKey string
	)

	// Check content type
	contentType := c.ContentType()

	if contentType == "application/json" {
		// ---- JSON BODY ----
		var req dto.CreatePrivateKeyConfigMapRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		username = req.Username
		privateKey = req.PrivateKey

	} else {
		// ---- MULTIPART FORM (file OR text field) ----
		username = c.PostForm("username")

		// Try reading file
		file, err := c.FormFile("privateKeyFile")
		if err == nil {
			// File exists
			f, err := file.Open()
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			defer f.Close()

			data, err := io.ReadAll(f)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			privateKey = string(data)
		} else {
			// If no file, try text field
			privateKey = c.PostForm("privateKey")
		}
	}

	// Validate required fields
	if username == "" || privateKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "username and private key are required",
		})
		return
	}

	// Validate the SSH key
	err = ValidateEncryptedSSHKey([]byte(privateKey), "")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid private key: " + err.Error()})
		return
	}

	cfg, err := h.repo.GetById(c, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Ensure user owns this private key
	if cfg.UserID != c.GetUint("userId") {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	cfg.Username = username
	cfg.PrivateKey = privateKey

	if err := h.repo.Update(c.Request.Context(), cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "private key updated successfully",
	})
}

func RegisterPrivateKeyConfigRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
) {

	handler := NewPrivateKeyConfigHandler(db)

	privateKeys := rg.Group("/private-keys")
	{
		privateKeys.POST("", handler.Create)
		privateKeys.GET("", handler.List)
		privateKeys.GET("/:id", handler.GetPrivateKey)
		privateKeys.PUT("/:id", handler.UpdatePrivateKey)
		privateKeys.DELETE("/:id", handler.Delete)
		privateKeys.GET("/usernames", handler.ListUsernames)
	}
}

type ProviderHandler struct {
	repo *repository.ProviderRepo
	db   *gorm.DB
}

func NewProviderHandler(db *gorm.DB) *ProviderHandler {
	return &ProviderHandler{
		repo: repository.NewProviderRepo(db),
		db:   db,
	}
}

func (h *ProviderHandler) List(c *gin.Context) {
	userID := c.GetUint("userId")
	providers, err := h.repo.GetByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Convert to response format
	resp := []gin.H{}
	for _, provider := range providers {
		response := gin.H{
			"id":             provider.ID,
			"name":           provider.Name,
			"username":       provider.Username,
			"installationId": provider.InstallationID,
			"appSlug":        provider.AppSlug,
			"default":        provider.Default,
		}

		// For SSH providers, include the username
		if provider.Name == "SSH" {
			var privateKeyConfig models.PrivateKeyConfig
			if err := h.db.Where("id = ?", provider.InstallationID).First(&privateKeyConfig).Error; err == nil {
				response["username"] = privateKeyConfig.Username
			}
		}

		resp = append(resp, response)
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ProviderHandler) ListRepositories(c *gin.Context) {
	userID := c.GetUint("userId")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid provider id",
		})
		return
	}

	provider, err := h.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "provider not found",
		})
		return
	}

	if provider.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "unauthorized",
		})
		return
	}

	kind := strings.ToLower(provider.Name)
	switch kind {
	case "ssh":
		c.JSON(http.StatusOK, []gin.H{})
		return
	case "github":
		token, err := github.GetInstallationTokenByProviderID(c.Request.Context(), h.db, uint(id))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		repos, err := github.ListRepositories(c.Request.Context(), token.AccessToken)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		resp := make([]gin.H, 0, len(repos))
		for _, repo := range repos {
			resp = append(resp, gin.H{
				"value": repo.Full,
				"label": repo.Full,
			})
		}
		c.JSON(http.StatusOK, resp)
		return
	case "gitlab":
		repos, err := gitlab.ListRepositories(c.Request.Context(), h.db, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		resp := make([]gin.H, 0, len(repos))
		for _, repo := range repos {
			resp = append(resp, gin.H{
				"value": repo.PathWith,
				"label": repo.PathWith,
			})
		}
		c.JSON(http.StatusOK, resp)
		return
	case "bitbucket":
		repos, err := bitbucket.ListRepositories(c.Request.Context(), h.db, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		resp := make([]gin.H, 0, len(repos))
		for _, repo := range repos {
			resp = append(resp, gin.H{
				"value": repo.FullName,
				"label": repo.FullName,
			})
		}
		c.JSON(http.StatusOK, resp)
		return
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "unsupported provider type",
		})
		return
	}
}

func (h *ProviderHandler) SetDefault(c *gin.Context) {
	userID := c.GetUint("userId")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid provider id",
		})
		return
	}

	err = h.repo.SetDefault(userID, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "provider set as default",
	})
}

func (h *ProviderHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userId")

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid provider id",
		})
		return
	}

	// Get the provider first to check ownership and type
	provider, err := h.repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "provider not found",
		})
		return
	}

	// Ensure user owns this provider
	if provider.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "unauthorized",
		})
		return
	}

	// Start transaction
	tx := h.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// If it's an SSH provider, also delete the associated private key config
	if provider.Name == "SSH" {
		if err := tx.Where("id = ?", provider.InstallationID).Delete(&models.PrivateKeyConfig{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
	}

	// Delete the provider
	if err := tx.Delete(provider).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "provider deleted successfully",
	})
}

func RegisterProviderRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
) {
	handler := NewProviderHandler(db)

	providers := rg.Group("/providers")
	{
		providers.GET("", handler.List)
		providers.GET("/:id/repositories", handler.ListRepositories)
		providers.GET("/:id/repository-inspect", handler.InspectRepository)
		providers.POST("/:id/default", handler.SetDefault)
		providers.DELETE("/:id", handler.Delete)
	}
}
