package routes

import (
	"cm-api/gitlab"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterGitLabRoutes(db *gorm.DB, rgroup *gin.RouterGroup, urgroup *gin.RouterGroup) {
	gitlab.RegisterRoutes(db, rgroup, urgroup)
	RegisterGitLabWebhookRoutes(urgroup, db)
}
