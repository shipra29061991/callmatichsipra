package kube

import (
	"errors"

	"github.com/gin-gonic/gin"
	"k8s.io/client-go/rest"
)

const KubernetesClientKey = "kubeClient"
const KubernetesConfigKey = "kubeConfig"

func KubernetesClientMiddleware(client *CmClient, config *rest.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(KubernetesClientKey, client)
		c.Set(KubernetesConfigKey, config)
		c.Next()
	}
}

func GetKubeClient(c *gin.Context) (*CmClient, error) {
	client, exists := c.Get(KubernetesClientKey)
	if !exists {
		return nil, errors.New("kubernetes client not found in context")
	}

	kubeClient, ok := client.(*CmClient)
	if !ok {
		return nil, errors.New("invalid kubernetes client type")
	}

	return kubeClient, nil
}

func GetKubeConfig(c *gin.Context) (*rest.Config, error) {
	config, exists := c.Get(KubernetesConfigKey)
	if !exists {
		return nil, errors.New("kubernetes config not found in context")
	}

	kubeConfig, ok := config.(*rest.Config)
	if !ok {
		return nil, errors.New("invalid kubernetes config type")
	}

	return kubeConfig, nil
}
