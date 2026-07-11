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
	googleStateProvider = "google"
	googleLoginFlow     = "google_login"
	googleSignupFlow    = "google_signup"
)

type googleOAuthUser struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Sub           string `json:"sub"`
	Name          string `json:"name"`
}

func RegisterGoogleOAuthAuthRoutes(api *gin.RouterGroup, db *gorm.DB) {
	handler := newProviderOAuthAuthHandler(
		db,
		googleStateProvider,
		"Google",
		googleLoginFlow,
		googleSignupFlow,
		getGoogleOauthConfig,
		fetchGoogleIdentity,
		nil,
	)
	handler.register(api)
}

func getGoogleOauthConfig(flowType string) *oauth2.Config {
	clientID := os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")

	if redirectURL == "" {
		redirectURL = "http://localhost:8000/apis/auth/google/callback"
	}

	if flowType == googleLoginFlow {
		redirectURL += "/login"
	}

	if flowType == googleSignupFlow {
		redirectURL += "/signup"
	}

	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}
}

func fetchGoogleIdentity(client *http.Client) (providerIdentity, error) {
	resp, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		return providerIdentity{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return providerIdentity{}, fmt.Errorf("google userinfo returned status %d", resp.StatusCode)
	}

	var user googleOAuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return providerIdentity{}, err
	}

	if user.Email != "" {
		return providerIdentity{Email: user.Email, Username: user.Name}, nil
	}
	if user.Sub != "" {
		return providerIdentity{Email: fmt.Sprintf("%s@google.invalid", user.Sub), Username: user.Name}, nil
	}

	return providerIdentity{}, fmt.Errorf("google account has no usable email")
}
