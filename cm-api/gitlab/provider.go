package gitlab

import (
	"cm-api/models"
	"cm-api/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	gitlaboauth "golang.org/x/oauth2/gitlab"
	"gorm.io/gorm"
)

type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

type GitLabConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

type Repository struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	PathWith string `json:"path_with_namespace"`
}

type Branch struct {
	Name string `json:"name"`
}

type Commit struct {
	ID      string    `json:"id"`
	Message string    `json:"message"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
}

type RepoFile struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type GitLabUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

func getGitLabConfig() GitLabConfig {
	return GitLabConfig{
		ClientID:     os.Getenv("GITLAB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITLAB_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("PUBLIC_API_URL") + "/gitlab/callback",
		Scopes:       []string{"api", "read_user"},
	}
}

func GetConfig() *oauth2.Config {
	cfg := getGitLabConfig()
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes:       cfg.Scopes,
		Endpoint:     gitlaboauth.Endpoint,
	}
}

func RegisterRoutes(db *gorm.DB, rgroup *gin.RouterGroup, urgroup *gin.RouterGroup) {
	public := urgroup.Group("/gitlab")
	public.GET("/callback", func(c *gin.Context) {
		callback(c, db)
	})

	public.GET("/redirect", func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing token"})
			return
		}

		claims, err := parseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
			return
		}

		c.Set("userId", claims.UserID)
		redirectToProvider(c, db, "provider")
	})
}

type authClaims struct {
	UserID uint   `json:"userId"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func parseToken(tokenStr string) (*authClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&authClaims{},
		func(t *jwt.Token) (interface{}, error) {
			return []byte(utils.GetEnv("JWT_SIGNING_SECRET", "supersecret")), nil
		},
	)
	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(*authClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}

func redirectToProvider(c *gin.Context, db *gorm.DB, reqType string) {
	cfg := getGitLabConfig()
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "GitLab OAuth credentials not configured"})
		return
	}

	state, err := utils.GenerateState()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to generate state"})
		return
	}

	oauthState := models.OAuthState{
		State:       state,
		Provider:    "gitlab",
		RequestType: reqType,
		ReturnURL:   c.Query("fromurl"),
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}
	if reqType == "provider" {
		oauthState.UserID = c.GetUint("userId")
	}

	if err := db.Create(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	oauthConfig := GetConfig()
	authURL := oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	c.Redirect(http.StatusFound, authURL)
}

func callback(c *gin.Context, db *gorm.DB) {
	code := c.Query("code")
	if code == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing authorization code"})
		return
	}

	state := c.Query("state")
	if state == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing state"})
		return
	}

	var oauthState models.OAuthState
	if err := db.Where("state = ? AND provider = ?", state, "gitlab").First(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid state"})
		return
	}
	defer db.Delete(&oauthState)

	if time.Now().After(oauthState.ExpiresAt) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "state expired"})
		return
	}

	if oauthState.RequestType == "provider" {
		if err := handleOAuthCallback(c, db, code, oauthState.UserID); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	redirectURL := oauthState.ReturnURL
	if redirectURL == "" {
		redirectURL = os.Getenv("REDIRECT_SETTING_URL")
	}
	if redirectURL == "" {
		redirectURL = "/"
	}
	c.Redirect(http.StatusFound, redirectURL)
}

func handleOAuthCallback(c *gin.Context, db *gorm.DB, code string, userID uint) error {
	// Exchange code for tokens
	accessToken, refreshToken, expiresIn, err := exchangeCodeForToken(c.Request.Context(), code)
	if err != nil {
		return fmt.Errorf("failed to exchange code for token: %w", err)
	}

	// Get user info from GitLab
	user, err := getGitLabUser(c.Request.Context(), accessToken)
	if err != nil {
		return fmt.Errorf("failed to get GitLab user: %w", err)
	}

	// Save token
	if err := saveGitLabToken(db, userID, user, accessToken, refreshToken, expiresIn); err != nil {
		return fmt.Errorf("failed to save GitLab token: %w", err)
	}

	// Create provider
	if err := saveProvider(db, userID, "GitLab", user.Username, user.ID); err != nil {
		return fmt.Errorf("failed to save provider: %w", err)
	}

	return nil
}

func exchangeCodeForToken(ctx context.Context, code string) (string, string, int, error) {
	cfg := getGitLabConfig()

	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"redirect_uri":  {cfg.RedirectURL},
	}

	resp, err := http.PostForm("https://gitlab.com/oauth/token", data)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", 0, fmt.Errorf("failed to exchange code for token: %s", resp.Status)
	}

	var tokenResp OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", "", 0, err
	}

	return tokenResp.AccessToken, tokenResp.RefreshToken, tokenResp.ExpiresIn, nil
}

func getGitLabUser(ctx context.Context, accessToken string) (*GitLabUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://gitlab.com/api/v4/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get GitLab user: %s", resp.Status)
	}

	var user GitLabUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}

func saveGitLabToken(db *gorm.DB, userID uint, user *GitLabUser, accessToken, refreshToken string, expiresIn int) error {
	token := models.GithubToken{}
	err := db.Where("user_id = ? AND provider = ?", userID, "gitlab").First(&token).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
	token.UserID = userID
	token.Provider = "gitlab"
	token.GithubUserID = user.ID
	token.GithubLogin = user.Username
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.TokenType = "Bearer"
	token.Expiry = expiry
	token.RefreshTokenExpiry = expiry

	return db.Save(&token).Error
}

func saveProvider(db *gorm.DB, userID uint, providerName, username string, gitlabUserID int64) error {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var count int64
	if err := tx.Model(&models.Provider{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		tx.Rollback()
		return err
	}

	var provider models.Provider
	err := tx.Where("user_id = ? AND name = ? AND installation_id = ?", userID, providerName, gitlabUserID).First(&provider).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}

	provider.UserID = userID
	provider.Name = providerName
	provider.Username = username
	provider.InstallationID = gitlabUserID
	provider.AppSlug = "gitlab"
	if provider.ID == 0 {
		provider.Default = count == 0
	}

	if err := tx.Save(&provider).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

// getAccessToken retrieves the access token for a user's GitLab connection.
// If the token is expiring within 10 minutes, it automatically refreshes the token.
func getAccessToken(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	var token models.GithubToken
	if err := db.Where("user_id = ? AND provider = ?", userID, "gitlab").First(&token).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", errors.New("no gitlab token found for user")
		}
		return "", err
	}

	// Check if token is expiring within 10 minutes
	if time.Now().Add(10 * time.Minute).After(token.Expiry) {
		// Token is expiring soon, refresh it
		if token.RefreshToken == "" {
			return "", errors.New("refresh token not available")
		}

		newAccessToken, newRefreshToken, expiresIn, err := refreshAccessToken(ctx, token.RefreshToken)
		if err != nil {
			return "", fmt.Errorf("failed to refresh access token: %w", err)
		}

		// Update token in database
		newExpiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
		if err := db.Model(&token).Updates(map[string]interface{}{
			"access_token":         newAccessToken,
			"refresh_token":        newRefreshToken,
			"expiry":               newExpiry,
			"refresh_token_expiry": newExpiry,
		}).Error; err != nil {
			return "", fmt.Errorf("failed to update token: %w", err)
		}

		return newAccessToken, nil
	}

	return token.AccessToken, nil
}

// refreshAccessToken exchanges a refresh token for a new access token
func refreshAccessToken(ctx context.Context, refreshToken string) (string, string, int, error) {
	cfg := getGitLabConfig()

	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
	}

	resp, err := http.PostForm("https://gitlab.com/oauth/token", data)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", 0, fmt.Errorf("failed to refresh token: %s", resp.Status)
	}

	var tokenResp OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", "", 0, err
	}

	return tokenResp.AccessToken, tokenResp.RefreshToken, tokenResp.ExpiresIn, nil
}

func ListRepositories(ctx context.Context, db *gorm.DB, userID uint) ([]Repository, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://gitlab.com/api/v4/projects?membership=true&simple=true", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to list gitlab repositories: %s", resp.Status)
	}

	var result []Repository
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

func GetAccessToken(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	return getAccessToken(ctx, db, userID)
}

func ListBranches(ctx context.Context, db *gorm.DB, userID uint, projectID string) ([]Branch, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/branches", url.PathEscape(projectID)), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to list gitlab branches: %s", resp.Status)
	}

	var result []Branch
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

func GetLatestCommit(ctx context.Context, db *gorm.DB, userID uint, projectID, branch string) (*Commit, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	if branch == "" {
		branch = "main"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/commits/%s", url.PathEscape(projectID), url.PathEscape(branch)), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get gitlab latest commit: %s", resp.Status)
	}

	var payload struct {
		ID            string    `json:"id"`
		Message       string    `json:"message"`
		AuthorName    string    `json:"author_name"`
		CommittedDate time.Time `json:"committed_date"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	return &Commit{ID: payload.ID, Message: payload.Message, Author: payload.AuthorName, Date: payload.CommittedDate}, nil
}

func GetCommitsOfBranch(ctx context.Context, db *gorm.DB, userID uint, projectID, branch string, limit int) ([]Commit, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	if branch == "" {
		branch = "main"
	}

	url := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/commits?ref_name=%s", url.PathEscape(projectID), url.QueryEscape(branch))
	if limit > 0 {
		url += fmt.Sprintf("&per_page=%d", limit)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get gitlab commits: %s", resp.Status)
	}

	var payload []struct {
		ID            string    `json:"id"`
		Message       string    `json:"message"`
		AuthorName    string    `json:"author_name"`
		CommittedDate time.Time `json:"committed_date"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	result := make([]Commit, 0, len(payload))
	for _, p := range payload {
		result = append(result, Commit{
			ID:      p.ID,
			Message: p.Message,
			Author:  p.AuthorName,
			Date:    p.CommittedDate,
		})
	}
	return result, nil
}

func ListFilesFromRoot(ctx context.Context, db *gorm.DB, userID uint, projectID, branch, folderPath string) ([]RepoFile, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	if branch == "" {
		branch = "main"
	}
	trimmedPath := strings.Trim(folderPath, "/")
	base := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/tree?ref=%s", url.PathEscape(projectID), url.QueryEscape(branch))
	if trimmedPath != "" {
		base = base + "&path=" + url.QueryEscape(trimmedPath)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to list gitlab files: %s", resp.Status)
	}

	var payload []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	result := make([]RepoFile, 0, len(payload))
	for _, p := range payload {
		result = append(result, RepoFile{Path: p.Path, Type: p.Type})
	}
	return result, nil
}

func DownloadFile(ctx context.Context, db *gorm.DB, userID uint, projectID, branch, filePath string) ([]byte, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	if branch == "" {
		branch = "main"
	}

	// Use GitLab API to get raw file content
	rawURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/repository/files/%s/raw?ref=%s",
		url.PathEscape(projectID), url.PathEscape(filePath), url.QueryEscape(branch))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to download file: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}
