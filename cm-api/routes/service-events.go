package routes

import (
	"cm-api/dto"
	"cm-api/models"
	"cm-api/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ServiceEventHandler struct {
	repo        repository.ServiceStatusEventRepository
	serviceRepo repository.ServiceRepository
	accessRepo  *repository.CompanyUserRepository
}

func NewServiceEventHandler(db *gorm.DB) *ServiceEventHandler {
	return &ServiceEventHandler{
		repo:        repository.NewServiceStatusEventRepository(db),
		serviceRepo: repository.NewServiceRepository(db),
		accessRepo:  repository.NewCompanyUserRepository(db),
	}
}

// ListLatestByService
// GET /services/:serviceId/events
func (h *ServiceEventHandler) List(c *gin.Context) {
	serviceID, err := strconv.Atoi(c.Param("serviceId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service id"})
		return
	}

	service, err := h.serviceRepo.GetByID(uint(serviceID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}
	if service.ProjectID != nil {
		allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), *service.ProjectID, models.ProjectPermissionView)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
			return
		}
	} else if service.UserID != c.GetUint("userId") {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient service permission"})
		return
	}

	events, err := h.repo.ListLatestByService(c.Request.Context(), uint(serviceID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.DeploymentEventDTO, 0, len(events))
	for _, e := range events {
		resp = append(resp, dto.DeploymentEventDTO{
			ID:          e.ID,
			ServiceId:   e.ServiceID,
			Status:      string(e.Type),
			Title:       string(e.Type),
			Message:     string(e.Message),
			Time:        e.CreatedAt,
			Version:     uint(e.ImageTag),
			Commit:      e.Commit,
			ShortCommit: e.ShortCommit,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func RegisterServiceEventRoutes(r *gin.RouterGroup, db *gorm.DB) {
	handler := NewServiceEventHandler(db)

	services := r.Group("/services")
	{
		services.GET("/events/:serviceId", handler.List)
	}
}
