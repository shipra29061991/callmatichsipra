package routes

import (
	"cm-api/github"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterGitHubRoutes(db *gorm.DB, rgroup *gin.RouterGroup, urgroup *gin.RouterGroup) {
	github.RegisterRoutes(db, rgroup, urgroup)
	RegisterGitHubWebhookRoutes(urgroup, db)
}
