package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

const (
	microsoftStateProvider = "microsoft"
	microsoftLoginFlow     = "microsoft_login"
	microsoftSignupFlow    = "microsoft_signup"
)

type microsoftOAuthUser struct {
	Sub               string `json:"sub"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	PreferredUsername string `json:"preferred_username"`
	EmailVerified     bool   `json:"email_verified"`
}

func RegisterMicrosoftOAuthAuthRoutes(api *gin.RouterGroup, db *gorm.DB) {
	handler := newProviderOAuthAuthHandler(
		db,
		microsoftStateProvider,
		"Microsoft",
		microsoftLoginFlow,
		microsoftSignupFlow,
		getMicrosoftOauthConfig,
		fetchMicrosoftIdentity,
		nil,
	)
	handler.register(api)
}

func getMicrosoftOauthConfig(flowType string) *oauth2.Config {
	clientID := os.Getenv("MICROSOFT_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("MICROSOFT_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("MICROSOFT_OAUTH_REDIRECT_URL")

	if redirectURL == "" {
		redirectURL = "http://localhost:8000/apis/auth/microsoft/callback"
	}

	if flowType == microsoftLoginFlow {
		redirectURL += "/login"
	}

	if flowType == microsoftSignupFlow {
		redirectURL += "/signup"
	}

	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "profile", "email", "offline_access"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
			TokenURL: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
		},
	}
}

func fetchMicrosoftIdentity(client *http.Client) (providerIdentity, error) {
	resp, err := client.Get("https://graph.microsoft.com/oidc/userinfo")
	if err != nil {
		return providerIdentity{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return providerIdentity{}, fmt.Errorf("microsoft userinfo returned status %d", resp.StatusCode)
	}

	var user microsoftOAuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return providerIdentity{}, err
	}

	if user.Email != "" {
		return providerIdentity{Email: user.Email, Username: user.Name}, nil
	}
	if user.PreferredUsername != "" {
		return providerIdentity{Email: user.PreferredUsername, Username: user.Name}, nil
	}
	if user.Sub != "" {
		return providerIdentity{Email: fmt.Sprintf("%s@microsoft.invalid", user.Sub), Username: user.Name}, nil
	}

	return providerIdentity{}, fmt.Errorf("microsoft account has no usable email")
}
