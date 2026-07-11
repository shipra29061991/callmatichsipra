package database

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func DB(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}

func GetDb(c *gin.Context) (*gorm.DB, bool) {
	db, ok := c.Get("db")

	return db.(*gorm.DB), ok
}
