package routes

import (
	"cm-api/dto"
	"cm-api/kube"
	"cm-api/repository"
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SecretHandler handles requests related to Kubernetes secrets.
// It needs a service repository to lookup the namespace for a given
// service id.
type SecretHandler struct {
	serviceRepo repository.ServiceRepository
}

// NewSecretHandler constructs a SecretHandler with the provided database
// connection. It will instantiate a service repository internally.
// NewSecretHandler creates a handler and wires in a service repository using
// the provided database reference.
func NewSecretHandler(db *gorm.DB) *SecretHandler {
	return &SecretHandler{
		serviceRepo: repository.NewServiceRepository(db),
	}
}

func GetSecretInt(
	c context.Context,
	serviceId string,
	kubeClient *kube.CmClient,
	repo repository.ServiceRepository,
) ([]dto.Secret, error) {
	sid, err := strconv.Atoi(serviceId)
	if err != nil {
		return nil, err
	}

	svc, err := repo.GetByID(uint(sid))
	if err != nil {
		return nil, err
	}

	namespace := svc.Namespace

	labels := map[string]string{
		kube.ServiceIdLabel: svc.CmId,
	}

	secrets, err := kubeClient.GetSecretsByLabels(c, namespace, labels)
	if err != nil {
		return nil, err
	}

	out := make([]dto.Secret, 0)
	for _, s := range secrets {
		for fname, data := range s.Data {
			out = append(out, dto.Secret{Filename: fname, Content: string(data)})
		}
	}

	return out, nil

}

// GetSecrets handles a request to retrieve Kubernetes secrets for a service.
// The service id is provided as a path parameter. The request body should be
// a JSON object describing label selectors (map[string]string) that will be
// forwarded to kube.GetSecretsByLabels. The namespace is determined by
// looking up the service in the database.
func (h *SecretHandler) GetSecrets(c *gin.Context) {

	idStr := c.Param("id")
	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out, err := GetSecretInt(c, idStr, kubeClient, h.serviceRepo)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, out)
}

// RegisterSecretRoutes adds secret-related endpoints to the router group.
func RegisterSecretRoutes(r *gin.RouterGroup, db *gorm.DB) {
	handler := NewSecretHandler(db)
	secrets := r.Group("/secrets")
	{
		// GET /secrets/:id  -> body contains label map
		secrets.GET("/:id", handler.GetSecrets)
	}
}
