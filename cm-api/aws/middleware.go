package aws

import (
	"github.com/gin-gonic/gin"
)

const ecrKey = "aws.ecr"

func ECR(ecrClient *ECRClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(ecrKey, ecrClient)
		c.Next()
	}
}

func GetECR(c *gin.Context) *ECRClient {
	return c.MustGet(ecrKey).(*ECRClient)
}
