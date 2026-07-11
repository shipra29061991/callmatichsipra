package es

import (
	"net/http"

	elasticsearch "github.com/elastic/go-elasticsearch/v8"
	"github.com/gin-gonic/gin"
)

const ElasticKey = "elasticsearch"

func ElasticsearchMiddleware(esClient *elasticsearch.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		if esClient == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "elasticsearch client not initialized",
			})
			return
		}

		// Attach client to Gin context
		c.Set(ElasticKey, esClient)
		c.Next()
	}
}

func GetElasticsearch(c *gin.Context) *elasticsearch.Client {
	if esClient, exists := c.Get(ElasticKey); exists {
		return esClient.(*elasticsearch.Client)
	}
	return nil
}
