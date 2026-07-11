package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	gitlaboauth "golang.org/x/oauth2/gitlab"
	"gorm.io/gorm"
)

const (
	gitlabStateProvider = "gitlab"
	gitlabLoginFlow     = "gitlab_login"
	gitlabSignupFlow    = "gitlab_signup"
)

type gitlabOAuthUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

func RegisterGitLabOAuthAuthRoutes(api *gin.RouterGroup, db *gorm.DB) {
	handler := newProviderOAuthAuthHandler(
		db,
		gitlabStateProvider,
		"GitLab",
		gitlabLoginFlow,
		gitlabSignupFlow,
		getGitLabOauthConfig,
		fetchGitLabIdentity,
		func(db *gorm.DB, userID uint, identity providerIdentity) error {
			username := identity.Username
			if username == "" {
				username = identity.Email
			}
			return saveSignupProviderRecord(db, userID, "GitLab", "gitlab", username, identity.ProviderID)
		},
	)
	handler.register(api)
}

func getGitLabOauthConfig(flowType string) *oauth2.Config {
	clientID := os.Getenv("GITLAB_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GITLAB_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("GITLAB_OAUTH_REDIRECT_URL")

	if redirectURL == "" {
		redirectURL = "http://localhost:8000/apis/auth/gitlab/callback"
	}

	if flowType == gitlabLoginFlow {
		redirectURL += "/login"
	}

	if flowType == gitlabSignupFlow {
		redirectURL += "/signup"
	}

	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"read_user"},
		Endpoint:     gitlaboauth.Endpoint,
	}
}

func fetchGitLabIdentity(client *http.Client) (providerIdentity, error) {
	resp, err := client.Get("https://gitlab.com/api/v4/user")
	if err != nil {
		return providerIdentity{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return providerIdentity{}, fmt.Errorf("gitlab user returned status %d", resp.StatusCode)
	}

	var user gitlabOAuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return providerIdentity{}, err
	}

	if user.Email != "" {
		return providerIdentity{Email: user.Email, Username: user.Username, ProviderID: user.ID}, nil
	}
	if user.Username != "" {
		return providerIdentity{Email: fmt.Sprintf("%s@gitlab.invalid", user.Username), Username: user.Username, ProviderID: user.ID}, nil
	}
	if user.ID != 0 {
		return providerIdentity{Email: fmt.Sprintf("%d@gitlab.invalid", user.ID), Username: user.Name, ProviderID: user.ID}, nil
	}

	return providerIdentity{}, fmt.Errorf("gitlab account has no usable email")
}
