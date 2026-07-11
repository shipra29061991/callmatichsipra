package routes

import (
	"cm-api/dto"
	"cm-api/models"
	"cm-api/repository"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type EnvironmentHandler struct {
	DB             *gorm.DB
	EnvRepo        *repository.EnvironmentRepository
	EnvVarRepo     *repository.EnvironmentVariableRepository
	EnvMappingRepo *repository.EnvironmentMappingRepository
}

func NewEnvironmentHandler(
	db *gorm.DB,

) *EnvironmentHandler {
	return &EnvironmentHandler{
		DB:             db,
		EnvRepo:        repository.NewEnvironmentRepository(db),
		EnvVarRepo:     repository.NewEnvironmentVariableRepository(db),
		EnvMappingRepo: repository.NewEnvironmentMappingRepository(db),
	}
}

func (h *EnvironmentHandler) CreateEnvironment(c *gin.Context) {

	var req dto.CreateEnvironmentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx := c.Request.Context()

	err := h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		envRepo := repository.NewEnvironmentRepository(tx)
		envVarRepo := repository.NewEnvironmentVariableRepository(tx)
		envVarMappingRepo := repository.NewEnvironmentMappingRepository(tx)

		env := models.Environment{
			Name:   req.Name,
			UserID: c.GetUint("userId"),
		}

		// create the env mapping
		var envVarMapping models.EnvironmentMapping
		var projectID *uint
		var serviceID *uint

		if req.Scope == "global" {
			projectID = nil
			serviceID = nil
		}

		if req.Scope == "project" {
			if req.ProjectID != "" {
				id64, err := strconv.ParseUint(req.ProjectID, 10, 64)
				if err != nil {
					c.JSON(400, gin.H{"error": "invalid projectId"})
					return err
				}
				id := uint(id64)
				projectID = &id
			}
			serviceID = nil

		}

		if req.Scope == "service" {
			if req.ProjectID != "" {
				id64, err := strconv.ParseUint(req.ProjectID, 10, 64)
				if err != nil {
					c.JSON(400, gin.H{"error": "invalid projectId"})
					return err
				}
				id := uint(id64)
				projectID = &id
			}
			if req.ServiceID != "" {
				id64, err := strconv.ParseUint(req.ServiceID, 10, 64)
				if err != nil {
					c.JSON(400, gin.H{"error": "invalid serviceId"})
					return err
				}
				id := uint(id64)
				serviceID = &id
			}
		}

		ok, err := envVarMappingRepo.IsEnvironmentNameUniqueInScope(ctx, req.Name, models.MappingScope(req.Scope), projectID, serviceID, nil)

		if err != nil {
			return err
		}

		if !ok {
			return errors.New("Duplicate environment Name")
		}

		// create the environment
		if err := envRepo.Create(ctx, &env); err != nil {
			return err
		}

		var variables []models.EnvironmentVariable

		for _, v := range req.Variables {
			variables = append(variables, models.EnvironmentVariable{
				EnvironmentID: env.ID,
				Key:           v.Key,
				Value:         v.Value,
				IsSecret:      v.IsSecret,
			})
		}

		// create the enviroment variables
		if err := envVarRepo.CreateBulk(ctx, variables); err != nil {
			return err
		}

		// create the enviroment mapping
		envVarMapping = models.EnvironmentMapping{
			EnvironmentID: env.ID,
			Scope:         models.MappingScope(req.Scope),
			ProjectID:     projectID,
			ServiceID:     serviceID,
		}

		if err := envVarMapping.Validate(); err != nil {
			return err
		}

		envVarMappingRepo.Create(ctx, &envVarMapping)

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "environment created successfully",
	})
}

func (h *EnvironmentHandler) ListEnvironments(c *gin.Context) {
	ctx := c.Request.Context()

	envs, err := h.EnvRepo.List(ctx, c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	var res []dto.EnvironmentList

	res = []dto.EnvironmentList{}

	for _, env := range envs {
		res = append(res, dto.EnvironmentList{
			ID:   env.ID,
			Name: env.Name,
		})
	}

	c.JSON(http.StatusOK, res)
}

func (h *EnvironmentHandler) ListEnvWithVarCount(c *gin.Context) {

	ctx := c.Request.Context()
	scope := c.Query("scope")

	if scope == "" {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Scope is required",
		})
		return
	}

	if scope == "global" {

		envs, err := h.EnvRepo.ListWithVariableCount(ctx, c.GetUint("userId"), &scope, nil)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, envs)
		return
	}

	if scope == "project" {

		projectIdStr := c.Query("projectId")

		var projectID *uint
		if projectIdStr != "" {
			id64, err := strconv.ParseUint(projectIdStr, 10, 64)
			if err != nil {
				c.JSON(400, gin.H{"error": "invalid projectId"})
				return
			}
			id := uint(id64)
			projectID = &id
		}
		envs, err := h.EnvRepo.ListWithVariableCount(ctx, c.GetUint("userId"), &scope, projectID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, envs)
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"error": errors.New("scope is out of scope"),
	})

}

func (h *EnvironmentHandler) UpdateEnvironment(c *gin.Context) {
	idParam := c.Param("id")

	var envID uint
	if _, err := fmt.Sscan(idParam, &envID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment id"})
		return
	}

	var req dto.UpdateEnvironmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	err := h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		envRepo := repository.NewEnvironmentRepository(tx)
		envVarRepo := repository.NewEnvironmentVariableRepository(tx)

		env, err := envRepo.GetByID(ctx, envID)
		if err != nil {
			return err
		}

		// Update name
		env.Name = req.Name
		if err := tx.Save(env).Error; err != nil {
			return err
		}

		// Replace variables
		if err := envVarRepo.DeleteByEnvironmentID(ctx, envID); err != nil {
			return err
		}

		var vars []models.EnvironmentVariable
		for _, v := range req.Variables {
			vars = append(vars, models.EnvironmentVariable{
				EnvironmentID: envID,
				Key:           v.Key,
				Value:         v.Value,
				IsSecret:      v.IsSecret,
			})
		}

		return envVarRepo.CreateBulk(ctx, vars)
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "environment updated successfully",
	})
}

func (h *EnvironmentHandler) DeleteEnvironment(c *gin.Context) {
	idParam := c.Param("id")

	var envID uint
	if _, err := fmt.Sscan(idParam, &envID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid environment id"})
		return
	}

	ctx := c.Request.Context()

	if err := h.EnvRepo.Delete(ctx, envID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "environment deleted successfully",
	})
}

func RegisterEnvironmentRoutes(
	r *gin.RouterGroup,
	db *gorm.DB,
) {

	handler := NewEnvironmentHandler(db)

	r.POST("/environments", handler.CreateEnvironment)
	r.GET("/environments", handler.ListEnvironments)
	r.GET("/envwithvarcount", handler.ListEnvWithVarCount)
	r.PUT("/environments/:id", handler.UpdateEnvironment)
	r.DELETE("/environments/:id", handler.DeleteEnvironment)
}
