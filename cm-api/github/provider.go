package github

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
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	githuboauth "golang.org/x/oauth2/github"
	"gorm.io/gorm"
)

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	AppSlug      string
	Scopes       []string
}

type InstallationToken struct {
	AccessToken string `json:"token"`
}

type Repository struct {
	Name  string `json:"name"`
	Owner string `json:"owner"`
	Full  string `json:"fullName"`
}

type Branch struct {
	Name string `json:"name"`
}

type Commit struct {
	SHA     string    `json:"sha"`
	Message string    `json:"message"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
}

type RepoFile struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

func GetConfig() *oauth2.Config {
	cfg := loadConfig()
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes:       cfg.Scopes,
		Endpoint:     githuboauth.Endpoint,
	}
}

type installationResponse struct {
	Account struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"account"`
}

func loadConfig() Config {
	return Config{
		ClientID:     os.Getenv("GITHUB_OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_OAUTH_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("PUBLIC_API_URL") + "/github/callback",
		AppSlug:      os.Getenv("GITHUB_APP_SLUG"),
		Scopes:       []string{"repo", "read:user"},
	}
}

func RegisterRoutes(db *gorm.DB, rgroup *gin.RouterGroup, urgroup *gin.RouterGroup) {
	cfg := loadConfig()

	public := urgroup.Group("/github")
	public.GET("/callback", func(c *gin.Context) {
		callback(c, db, cfg)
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
		redirectToProvider(c, db, cfg, "provider")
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

func redirectToProvider(c *gin.Context, db *gorm.DB, cfg Config, reqType string) {
	if cfg.AppSlug == "" {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "GITHUB_APP_SLUG is not configured"})
		return
	}

	state, err := utils.GenerateState()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to generate state"})
		return
	}

	oauthState := models.OAuthState{
		State:       state,
		Provider:    "github",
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

	installURL := fmt.Sprintf("https://github.com/apps/%s/installations/new?state=%s&redirect_uri=%s", cfg.AppSlug, state, cfg.RedirectURL)
	c.Redirect(http.StatusFound, installURL)
}

func callback(c *gin.Context, db *gorm.DB, cfg Config) {
	installationIDParam := c.Query("installation_id")
	if installationIDParam == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing installation_id"})
		return
	}

	installationID, err := strconv.ParseInt(installationIDParam, 10, 64)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid installation_id"})
		return
	}

	state := c.Query("state")
	if state == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing state"})
		return
	}

	var oauthState models.OAuthState
	if err := db.Where("state = ? AND provider = ?", state, "github").First(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid state"})
		return
	}
	defer db.Delete(&oauthState)

	if time.Now().After(oauthState.ExpiresAt) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "state expired"})
		return
	}

	if oauthState.RequestType == "provider" {
		username, err := GetInstallationOwner(installationID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		if err := saveProvider(db, oauthState.UserID, "GitHub", username, installationID, cfg.AppSlug); err != nil {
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

func saveProvider(db *gorm.DB, userID uint, providerName, username string, installationID int64, appSlug string) error {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var githubInstallation models.GithubInstallation
	err := tx.Where("user_id = ? AND installation_id = ?", userID, installationID).First(&githubInstallation).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}

	githubInstallation.UserID = userID
	githubInstallation.InstallationID = installationID
	githubInstallation.AppSlug = appSlug
	githubInstallation.Username = username

	if err := tx.Save(&githubInstallation).Error; err != nil {
		tx.Rollback()
		return err
	}

	var count int64
	if err := tx.Model(&models.Provider{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		tx.Rollback()
		return err
	}

	var provider models.Provider
	err = tx.Where("user_id = ? AND name = ? AND installation_id = ?", userID, providerName, githubInstallation.ID).First(&provider).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}

	provider.UserID = userID
	provider.Name = providerName
	provider.Username = username
	provider.InstallationID = int64(githubInstallation.ID)
	provider.AppSlug = appSlug
	if provider.ID == 0 {
		provider.Default = count == 0
	}

	if err := tx.Save(&provider).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func GetInstallationToken(ctx context.Context, installationID int64) (*InstallationToken, error) {
	appToken, err := getGitHubAppToken()
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("https://api.github.com/app/installations/%d/access_tokens", installationID), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+appToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("github installation token request failed: %s", resp.Status)
	}

	var token InstallationToken
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, err
	}

	return &token, nil
}

func getGitHubAppToken() (string, error) {
	// if token := os.Getenv("GITHUB_APP_INSTALLATION_TOKEN"); token != "" {
	// 	return token, nil
	// }

	appID := strings.TrimSpace(os.Getenv("GITHUB_APP_ID"))
	if appID == "" {
		appID = strings.TrimSpace(os.Getenv("GITHUB_CLIENT_ID"))
	}

	privateKeyPath := strings.TrimSpace(os.Getenv("GITHUB_APP_PRIVATE_KEY_PATH"))
	if privateKeyPath == "" {
		privateKeyPath = strings.TrimSpace(os.Getenv("GITHUB_PRIVATE_KEY_PATH"))
	}

	if appID == "" || privateKeyPath == "" {
		return "", fmt.Errorf("github app credentials are not configured")
	}

	privateKeyPEM, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read github app private key file: %w", err)
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return "", fmt.Errorf("failed to parse github app private key: %w", err)
	}

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    appID,
		IssuedAt:  jwt.NewNumericDate(now.Add(-1 * time.Minute)),
		ExpiresAt: jwt.NewNumericDate(now.Add(9 * time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign github app jwt: %w", err)
	}

	return signed, nil
}

func GetGitHubInstallationByProviderID(db *gorm.DB, providerID uint) (*models.GithubInstallation, error) {
	var provider models.Provider
	if err := db.First(&provider, providerID).Error; err != nil {
		return nil, err
	}

	var githubInstallation models.GithubInstallation
	if err := db.First(&githubInstallation, provider.InstallationID).Error; err != nil {
		return nil, err
	}

	return &githubInstallation, nil
}

func GetGitHubInstallationByInstallationID(db *gorm.DB, installationID int64) (*models.GithubInstallation, error) {
	var githubInstallation models.GithubInstallation
	if err := db.Where("installation_id = ?", installationID).First(&githubInstallation).Error; err != nil {
		return nil, err
	}

	return &githubInstallation, nil
}

func GetGitHubInstallationID(db *gorm.DB, providerID uint) (int64, error) {
	githubInstallation, err := GetGitHubInstallationByProviderID(db, providerID)
	if err != nil {
		return 0, err
	}

	return githubInstallation.InstallationID, nil
}

func GetInstallationTokenByProviderID(ctx context.Context, db *gorm.DB, providerID uint) (*InstallationToken, error) {
	installationID, err := GetGitHubInstallationID(db, providerID)
	if err != nil {
		return nil, err
	}

	return GetInstallationToken(ctx, installationID)
}

func ListRepositories(ctx context.Context, accessToken string) ([]Repository, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/installation/repositories", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to list github repositories: %s", resp.Status)
	}

	var payload struct {
		Repositories []struct {
			Name     string `json:"name"`
			FullName string `json:"full_name"`
			Owner    struct {
				Login string `json:"login"`
			} `json:"owner"`
		} `json:"repositories"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	result := make([]Repository, 0, len(payload.Repositories))
	for _, r := range payload.Repositories {
		result = append(result, Repository{Name: r.Name, Owner: r.Owner.Login, Full: r.FullName})
	}
	return result, nil
}

func ListBranches(ctx context.Context, accessToken, owner, repo string) ([]Branch, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.github.com/repos/%s/%s/branches", owner, repo), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to list github branches: %s", resp.Status)
	}

	var payload []struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	result := make([]Branch, 0, len(payload))
	for _, b := range payload {
		result = append(result, Branch{Name: b.Name})
	}
	return result, nil
}

func GetLatestCommit(ctx context.Context, accessToken, owner, repo, branch string) (*Commit, error) {
	if branch == "" {
		branch = "main"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", owner, repo, url.PathEscape(branch)), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to get github latest commit: %s", resp.Status)
	}

	var payload struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Name string    `json:"name"`
				Date time.Time `json:"date"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	return &Commit{
		SHA:     payload.SHA,
		Message: payload.Commit.Message,
		Author:  payload.Commit.Author.Name,
		Date:    payload.Commit.Author.Date,
	}, nil
}

func ListFilesFromRoot(ctx context.Context, accessToken, owner, repo, branch, folderPath string) ([]RepoFile, error) {
	normalizedPath := strings.Trim(folderPath, "/")
	query := ""
	if branch != "" {
		query = "?ref=" + url.QueryEscape(branch)
	}
	endpoint := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s%s", owner, repo, normalizedPath, query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("failed to list github files: %s", resp.Status)
	}

	var payload []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	result := make([]RepoFile, 0, len(payload))
	for _, item := range payload {
		result = append(result, RepoFile{Path: item.Path, Type: item.Type})
	}
	return result, nil
}

func DownloadFile(ctx context.Context, db *gorm.DB, providerID uint, owner, repo, branch, filePath string) ([]byte, error) {
	token, err := GetInstallationTokenByProviderID(ctx, db, providerID)
	if err != nil {
		return nil, err
	}

	// Use GitHub API to download file content
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, filePath, branch)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/vnd.github.raw")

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

func appendQuery(baseURL, key, value string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return baseURL
	}
	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	return u.String()
}

func GetInstallationOwner(installationID int64) (string, error) {
	// 1. Get GitHub App JWT
	jwtToken, err := getGitHubAppToken()
	if err != nil {
		return "", fmt.Errorf("failed to get GitHub app JWT: %w", err)
	}

	// 2. Build request
	url := fmt.Sprintf("https://api.github.com/app/installations/%d", installationID)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	// 3. Execute request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 4. Handle non-200 responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("GitHub API error: status=%d body=%s", resp.StatusCode, string(body))
	}

	// 5. Parse response
	var result installationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Account.Login == "" {
		return "", fmt.Errorf("no account login found in response")
	}

	return result.Account.Login, nil
}
