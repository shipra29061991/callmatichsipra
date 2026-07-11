package dto

import "cm-api/models"

type NotificationDestinationUpsertRequest struct {
	App               models.NotificationApp      `json:"app" binding:"required"`
	Name              string                      `json:"name" binding:"required"`
	Enabled           *bool                       `json:"enabled"`
	AuthMode          models.NotificationAuthMode `json:"authMode"`
	WebhookURL        string                      `json:"webhookUrl"`
	AuthUsername      string                      `json:"authUsername"`
	AuthToken         string                      `json:"authToken"`
	OAuthClientID     string                      `json:"oauthClientId"`
	OAuthClientSecret string                      `json:"oauthClientSecret"`
	OAuthAuthURL      string                      `json:"oauthAuthUrl"`
	OAuthTokenURL     string                      `json:"oauthTokenUrl"`
	OAuthScopes       []string                    `json:"oauthScopes"`
	Config            map[string]any              `json:"config"`
}

type NotificationDestinationResponse struct {
	ID                   uint                        `json:"id"`
	App                  models.NotificationApp      `json:"app"`
	Name                 string                      `json:"name"`
	Enabled              bool                        `json:"enabled"`
	AuthMode             models.NotificationAuthMode `json:"authMode"`
	WebhookURL           string                      `json:"webhookUrl"`
	AuthUsername         string                      `json:"authUsername,omitempty"`
	HasAuthToken         bool                        `json:"hasAuthToken"`
	OAuthClientID        string                      `json:"oauthClientId,omitempty"`
	OAuthAuthURL         string                      `json:"oauthAuthUrl,omitempty"`
	OAuthTokenURL        string                      `json:"oauthTokenUrl,omitempty"`
	OAuthScopes          []string                    `json:"oauthScopes,omitempty"`
	HasOAuthClientSecret bool                        `json:"hasOAuthClientSecret"`
	HasOAuthAccessToken  bool                        `json:"hasOAuthAccessToken"`
	HasOAuthRefreshToken bool                        `json:"hasOAuthRefreshToken"`
	OAuthExpiresAt       string                      `json:"oauthExpiresAt,omitempty"`
	Config               map[string]any              `json:"config,omitempty"`
	CreatedAt            string                      `json:"createdAt"`
	UpdatedAt            string                      `json:"updatedAt"`
}

type NotificationAppDescriptor struct {
	App               models.NotificationApp      `json:"app"`
	DisplayName       string                      `json:"displayName"`
	DeliveryType      string                      `json:"deliveryType"`
	PreferredAuthMode models.NotificationAuthMode `json:"preferredAuthMode"`
	SupportsOAuth     bool                        `json:"supportsOAuth"`
	Fields            []string                    `json:"fields"`
	Notes             string                      `json:"notes,omitempty"`
}

type NotificationOAuthConnectResponse struct {
	AuthorizeURL string `json:"authorizeUrl"`
	State        string `json:"state"`
}
