package auth

import (
	"cm-api/models"
	"cm-api/repository"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"gorm.io/gorm"
)

const (
	githubStateProvider = "github"
	githubLoginFlow     = "github_login"
	githubSignupFlow    = "github_signup"
)

type githubOAuthAuthHandler struct {
	db       *gorm.DB
	userRepo *repository.UserRepository
}

type githubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

type githubOAuthUser struct {
	Email string `json:"email"`
	Login string `json:"login"`
}

func AuthCodeURLWithRawRedirect(cfg *oauth2.Config, state string) string {
	return fmt.Sprintf(
		"%s?client_id=%s&redirect_uri=%s&scope=%s&state=%s&response_type=code",
		cfg.Endpoint.AuthURL,
		cfg.ClientID,
		cfg.RedirectURL,
		strings.Join(cfg.Scopes, " "),
		state,
	)
}

func GetOauthConfig(t string) *oauth2.Config {
	clientID := os.Getenv("GITHUB_OAUTH_CLIENT_ID")
	clientSecret := os.Getenv("GITHUB_OAUTH_CLIENT_SECRET")
	redirectURL := os.Getenv("GITHUB_OAUTH_REDIRECT_URL")

	if redirectURL == "" {
		redirectURL = "http://localhost:8000/apis/auth/github/callback"
	}

	if t == githubLoginFlow {
		redirectURL = fmt.Sprintf("%s/login", redirectURL)
	}

	if t == githubSignupFlow {
		redirectURL = fmt.Sprintf("%s/signup", redirectURL)
	}

	oauth2Config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"user:email"},
		Endpoint:     github.Endpoint,
	}

	return oauth2Config
}

func RegisterGitHubOAuthAuthRoutes(api *gin.RouterGroup, db *gorm.DB) {

	handler := &githubOAuthAuthHandler{
		db:       db,
		userRepo: repository.NewUserRepo(db),
	}

	githubAuthGroup := api.Group("/auth/github")
	githubAuthGroup.GET("/redirect/login", handler.redirectForLogin)
	githubAuthGroup.GET("/redirect/signup", handler.redirectForSignup)
	githubAuthGroup.GET("/callback/login", handler.callbackLogin)
	githubAuthGroup.GET("/callback/signup", handler.callbackSignup)
}

func (h *githubOAuthAuthHandler) redirectForLogin(c *gin.Context) {
	h.redirectToGitHub(c, githubLoginFlow)
}

func (h *githubOAuthAuthHandler) redirectForSignup(c *gin.Context) {
	h.redirectToGitHub(c, githubSignupFlow)
}

func (h *githubOAuthAuthHandler) redirectToGitHub(c *gin.Context, flowType string) {
	state := fmt.Sprintf("%s_%d", flowType, time.Now().UnixNano())
	oauthState := models.OAuthState{
		State:       state,
		Provider:    githubStateProvider,
		RequestType: flowType,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}

	if err := h.db.Create(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to create oauth state"})
		return
	}

	cfg := GetOauthConfig(flowType)
	redirectURL := AuthCodeURLWithRawRedirect(cfg, state)
	c.Redirect(http.StatusFound, redirectURL)

}

func (h *githubOAuthAuthHandler) callbackLogin(c *gin.Context) {
	h.handleCallback(c, githubLoginFlow)
}

func (h *githubOAuthAuthHandler) callbackSignup(c *gin.Context) {
	h.handleCallback(c, githubSignupFlow)
}

func (h *githubOAuthAuthHandler) handleCallback(c *gin.Context, expectedFlow string) {
	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing code or state"})
		return
	}

	var oauthState models.OAuthState
	if err := h.db.
		Where("state = ? AND provider = ? AND request_type = ?", state, githubStateProvider, expectedFlow).
		First(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return
	}
	defer h.db.Delete(&oauthState)

	if time.Now().After(oauthState.ExpiresAt) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "oauth state expired"})
		return
	}

	cfg := GetOauthConfig(expectedFlow)

	token, err := cfg.Exchange(c.Request.Context(), code)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to exchange code"})
		return
	}

	client := cfg.Client(c.Request.Context(), token)
	user, err := fetchGitHubUser(client)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch github user"})
		return
	}

	email, err := getGitHubEmail(client, user)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to resolve github email"})
		return
	}

	loginRedirect := resolveLoginRedirectURL()
	signupRedirect := resolveSignupRedirectURL()

	existingUser, err := h.userRepo.FindByEmail(email)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if expectedFlow == githubLoginFlow {
		if existingUser == nil {
			c.Redirect(http.StatusFound, appendQuery(loginRedirect, "error", "user_not_found"))
			return
		}

		token, err := GenerateToken(&jwt.MapClaims{
			"userId": existingUser.ID,
			"email":  existingUser.Email,
			"exp":    time.Now().Add(24 * time.Hour).Unix(),
		})
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
			return
		}

		c.Redirect(http.StatusFound, appendQuery(loginRedirect, "token", token))
		return
	}

	if existingUser != nil {
		c.Redirect(http.StatusFound, appendQuery(signupRedirect, "error", "email_already_registered"))
		return
	}

	newUser := &models.User{Email: email}
	if err := h.userRepo.Create(newUser); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	jwtToken, err := GenerateToken(&jwt.MapClaims{
		"userId": newUser.ID,
		"email":  newUser.Email,
		"exp":    time.Now().Add(24 * time.Hour).Unix(),
	})
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.Redirect(http.StatusFound, appendQuery(loginRedirect, "token", jwtToken))
}

func fetchGitHubUser(client *http.Client) (*githubOAuthUser, error) {
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github /user returned status %d", resp.StatusCode)
	}

	var user githubOAuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func getGitHubEmail(client *http.Client, user *githubOAuthUser) (string, error) {
	if user.Email != "" {
		return user.Email, nil
	}

	resp, err := client.Get("https://api.github.com/user/emails")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Fallback keeps flow alive even when account hides email.
		return fmt.Sprintf("%s@github.invalid", user.Login), nil
	}

	var emails []githubEmail
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}

	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, nil
		}
	}

	for _, email := range emails {
		if email.Verified {
			return email.Email, nil
		}
	}

	if user.Login != "" {
		return fmt.Sprintf("%s@github.invalid", user.Login), nil
	}

	return "", fmt.Errorf("github account has no usable email")
}

func resolveLoginRedirectURL() string {
	if loginURL := os.Getenv("REDIRECT_LOGIN_URL"); loginURL != "" {
		return loginURL
	}

	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		return frontendURL + "/login/callback"
	}

	return "http://localhost:5173/login/callback"
}

func resolveSignupRedirectURL() string {
	if signupURL := os.Getenv("REDIRECT_SIGNUP_URL"); signupURL != "" {
		return signupURL
	}

	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		return frontendURL + "/signup"
	}

	return "http://localhost:5173/signup"
}

func appendQuery(baseURL, key, value string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		if baseURL == "" {
			return ""
		}
		return fmt.Sprintf("%s?%s=%s", baseURL, key, url.QueryEscape(value))
	}

	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	return u.String()
}
