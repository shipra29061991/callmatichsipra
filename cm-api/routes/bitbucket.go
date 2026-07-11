package routes

import (
	"cm-api/bitbucket"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterBitbucketRoutes(db *gorm.DB, rgroup *gin.RouterGroup, urgroup *gin.RouterGroup) {
	bitbucket.RegisterRoutes(db, rgroup, urgroup)
	RegisterBitbucketWebhookRoutes(urgroup, db)
}
