package routes

import (
	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InstanceTypeHandler struct {
	repo repository.InstanceTypeRepository
}

func NewInstanceTypeHandler(
	repo repository.InstanceTypeRepository,
) *InstanceTypeHandler {
	return &InstanceTypeHandler{repo: repo}
}

func (h *InstanceTypeHandler) List(c *gin.Context) {
	ctx := c.Request.Context()

	instanceTypes, err := h.repo.List(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to list instance types",
		})
		return
	}

	if c.Query("serviceType") == string(models.RedisService) {
		filtered := make([]models.InstanceType, 0, len(instanceTypes))
		for _, instanceType := range instanceTypes {
			if kube.IsRedisCompatibleInstance(instanceType) {
				filtered = append(filtered, instanceType)
			}
		}
		instanceTypes = filtered
	}

	c.JSON(http.StatusOK, gin.H{
		"data": instanceTypes,
	})
}

func RegisterInstanceTypeRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
) {
	repo := repository.NewInstanceTypeRepository(db)
	repository.SeedInstanceTypes(context.TODO(), repo)
	handler := NewInstanceTypeHandler(repo)

	rg.GET("/instance-types", handler.List)

}
