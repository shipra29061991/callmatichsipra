package routes

import (
	"cm-api/dto"
	"cm-api/models"
	"cm-api/notification"
	"cm-api/repository"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NotificationHandler struct {
	repo repository.NotificationDestinationRepository
}

func NewNotificationHandler(db *gorm.DB) *NotificationHandler {
	return &NotificationHandler{
		repo: repository.NewNotificationDestinationRepository(db),
	}
}

func (h *NotificationHandler) ListApps(c *gin.Context) {
	c.JSON(http.StatusOK, notification.AppDescriptors())
}

func (h *NotificationHandler) ListDestinations(c *gin.Context) {
	destinations, err := h.repo.ListByUserID(c.Request.Context(), c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.NotificationDestinationResponse, 0, len(destinations))
	for _, destination := range destinations {
		resp = append(resp, toNotificationResponse(destination))
	}

	c.JSON(http.StatusOK, resp)
}

func (h *NotificationHandler) CreateDestination(c *gin.Context) {
	var req dto.NotificationDestinationUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	destination, err := buildDestinationModel(c.GetUint("userId"), req, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Create(c.Request.Context(), destination); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toNotificationResponse(*destination))
}

func (h *NotificationHandler) UpdateDestination(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid destination id"})
		return
	}

	existing, err := h.repo.GetByIDAndUserID(c.Request.Context(), uint(id), c.GetUint("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification channel not found"})
		return
	}

	var req dto.NotificationDestinationUpsertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := buildDestinationModel(c.GetUint("userId"), req, existing)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated.ID = existing.ID
	updated.CreatedAt = existing.CreatedAt

	if err := h.repo.Update(c.Request.Context(), updated); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toNotificationResponse(*updated))
}

func (h *NotificationHandler) DeleteDestination(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid destination id"})
		return
	}

	if err := h.repo.Delete(c.Request.Context(), uint(id), c.GetUint("userId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func RegisterNotificationRoutes(r *gin.RouterGroup, db *gorm.DB) {
	handler := NewNotificationHandler(db)
	group := r.Group("/notifications")
	{
		group.GET("/apps", handler.ListApps)
		group.GET("/destinations", handler.ListDestinations)
		group.POST("/destinations", handler.CreateDestination)
		group.PUT("/destinations/:id", handler.UpdateDestination)
		group.DELETE("/destinations/:id", handler.DeleteDestination)
	}
}

func buildDestinationModel(userID uint, req dto.NotificationDestinationUpsertRequest, existing *models.NotificationDestination) (*models.NotificationDestination, error) {
	app := models.NotificationApp(strings.TrimSpace(string(req.App)))
	if !app.IsValid() {
		return nil, fmt.Errorf("unsupported notification app")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	authMode := req.AuthMode
	if authMode == "" {
		authMode = notification.PreferredAuthModeForApp(app)
	}

	config := models.JSONMap{}
	for key, value := range req.Config {
		config[key] = value
	}

	if app == models.NotificationAppEmail {
		recipients := normalizeRecipientConfig(config["recipientEmails"])
		if len(recipients) == 0 {
			return nil, fmt.Errorf("recipientEmails is required for email notifications")
		}
		config["recipientEmails"] = recipients
	} else if strings.TrimSpace(req.WebhookURL) == "" {
		return nil, fmt.Errorf("webhookUrl is required for webhook notifications")
	}

	if app == models.NotificationAppZulip {
		if strings.TrimSpace(req.AuthUsername) == "" || strings.TrimSpace(req.AuthToken) == "" {
			return nil, fmt.Errorf("authUsername and authToken are required for Zulip")
		}
		if strings.TrimSpace(stringValue(config["stream"])) == "" || strings.TrimSpace(stringValue(config["topic"])) == "" {
			return nil, fmt.Errorf("stream and topic are required for Zulip")
		}
	}

	if app == models.NotificationAppElement {
		if strings.TrimSpace(req.AuthToken) == "" {
			return nil, fmt.Errorf("authToken is required for Element")
		}
		if strings.TrimSpace(stringValue(config["roomId"])) == "" {
			return nil, fmt.Errorf("roomId is required for Element")
		}
	}

	destination := &models.NotificationDestination{
		UserID:            userID,
		App:               app,
		Name:              name,
		Enabled:           true,
		AuthMode:          authMode,
		WebhookURL:        strings.TrimSpace(req.WebhookURL),
		AuthUsername:      strings.TrimSpace(req.AuthUsername),
		AuthToken:         strings.TrimSpace(req.AuthToken),
		OAuthClientID:     strings.TrimSpace(req.OAuthClientID),
		OAuthClientSecret: strings.TrimSpace(req.OAuthClientSecret),
		OAuthAuthURL:      strings.TrimSpace(req.OAuthAuthURL),
		OAuthTokenURL:     strings.TrimSpace(req.OAuthTokenURL),
		OAuthScopes:       strings.Join(req.OAuthScopes, ","),
		Config:            config,
	}

	if existing != nil {
		destination.BaseModel = existing.BaseModel
		destination.Enabled = existing.Enabled
		if destination.AuthToken == "" {
			destination.AuthToken = existing.AuthToken
		}
		if destination.OAuthClientSecret == "" {
			destination.OAuthClientSecret = existing.OAuthClientSecret
		}
		destination.OAuthAccessToken = existing.OAuthAccessToken
		destination.OAuthRefreshToken = existing.OAuthRefreshToken
		destination.OAuthTokenType = existing.OAuthTokenType
		destination.OAuthExpiresAt = existing.OAuthExpiresAt
	}

	if req.Enabled != nil {
		destination.Enabled = *req.Enabled
	}

	return destination, nil
}

func normalizeRecipientConfig(raw any) []string {
	switch v := raw.(type) {
	case []string:
		return compactStrings(v)
	case []any:
		items := make([]string, 0, len(v))
		for _, item := range v {
			items = append(items, stringValue(item))
		}
		return compactStrings(items)
	case string:
		return splitAndCompact(v)
	default:
		return splitAndCompact(stringValue(v))
	}
}

func splitAndCompact(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	})
	return compactStrings(parts)
}

func compactStrings(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", value))
	}
}

func toNotificationResponse(destination models.NotificationDestination) dto.NotificationDestinationResponse {
	scopes := []string{}
	if strings.TrimSpace(destination.OAuthScopes) != "" {
		scopes = splitAndCompact(strings.ReplaceAll(destination.OAuthScopes, " ", ","))
	}

	resp := dto.NotificationDestinationResponse{
		ID:                   destination.ID,
		App:                  destination.App,
		Name:                 destination.Name,
		Enabled:              destination.Enabled,
		AuthMode:             destination.AuthMode,
		WebhookURL:           destination.WebhookURL,
		AuthUsername:         destination.AuthUsername,
		HasAuthToken:         strings.TrimSpace(destination.AuthToken) != "",
		OAuthClientID:        destination.OAuthClientID,
		OAuthAuthURL:         destination.OAuthAuthURL,
		OAuthTokenURL:        destination.OAuthTokenURL,
		OAuthScopes:          scopes,
		HasOAuthClientSecret: strings.TrimSpace(destination.OAuthClientSecret) != "",
		HasOAuthAccessToken:  strings.TrimSpace(destination.OAuthAccessToken) != "",
		HasOAuthRefreshToken: strings.TrimSpace(destination.OAuthRefreshToken) != "",
		Config:               map[string]any(destination.Config),
		CreatedAt:            destination.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:            destination.UpdatedAt.UTC().Format(time.RFC3339),
	}

	if destination.OAuthExpiresAt != nil {
		resp.OAuthExpiresAt = destination.OAuthExpiresAt.UTC().Format(time.RFC3339)
	}

	return resp
}
