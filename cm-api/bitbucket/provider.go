package bitbucket

import (
	"cm-api/models"
	"cm-api/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

const (
	apiBaseURL   = "https://api.bitbucket.org/2.0"
	oauthBaseURL = "https://bitbucket.org/site/oauth2"
)

type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

type BitbucketConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

type Repository struct {
	Name       string `json:"name"`
	FullName   string `json:"full_name"`
	Slug       string `json:"slug"`
	Workspace  string
	MainBranch struct {
		Name string `json:"name"`
	} `json:"mainbranch"`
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
	Path string
	Type string
}

type BitbucketUser struct {
	AccountID   string `json:"account_id"`
	DisplayName string `json:"display_name"`
	Nickname    string `json:"nickname"`
	Username    string `json:"username"`
	UUID        string `json:"uuid"`
}

type authClaims struct {
	UserID uint   `json:"userId"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func getBitbucketConfig() BitbucketConfig {
	return BitbucketConfig{
		ClientID:     os.Getenv("BITBUCKET_CLIENT_ID"),
		ClientSecret: os.Getenv("BITBUCKET_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("PUBLIC_API_URL") + "/bitbucket/callback",
		Scopes:       []string{"account", "repository", "webhook"},
	}
}

func GetConfig() *oauth2.Config {
	cfg := getBitbucketConfig()
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Scopes:       cfg.Scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  oauthBaseURL + "/authorize",
			TokenURL: oauthBaseURL + "/access_token",
		},
	}
}

func RegisterRoutes(db *gorm.DB, rgroup *gin.RouterGroup, urgroup *gin.RouterGroup) {
	public := urgroup.Group("/bitbucket")
	public.GET("/callback", func(c *gin.Context) {
		callback(c, db)
	})

	public.GET("/redirect", func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		claims, err := parseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("userId", claims.UserID)
		redirectToProvider(c, db, "provider")
	})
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
	cfg := getBitbucketConfig()
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Bitbucket OAuth credentials not configured"})
		return
	}

	state, err := utils.GenerateState()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to generate state"})
		return
	}

	oauthState := models.OAuthState{
		State:       state,
		Provider:    "bitbucket",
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

	authURL := GetConfig().AuthCodeURL(state, oauth2.AccessTypeOffline)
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
	if err := db.Where("state = ? AND provider = ?", state, "bitbucket").First(&oauthState).Error; err != nil {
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
	accessToken, refreshToken, expiresIn, err := exchangeCodeForToken(c.Request.Context(), code)
	if err != nil {
		return fmt.Errorf("failed to exchange code for token: %w", err)
	}

	user, err := getBitbucketUser(c.Request.Context(), accessToken)
	if err != nil {
		return fmt.Errorf("failed to get Bitbucket user: %w", err)
	}

	token, err := saveBitbucketToken(db, userID, user, accessToken, refreshToken, expiresIn)
	if err != nil {
		return fmt.Errorf("failed to save Bitbucket token: %w", err)
	}

	if err := saveProvider(db, userID, "Bitbucket", providerUsername(user), int64(token.ID)); err != nil {
		return fmt.Errorf("failed to save provider: %w", err)
	}

	return nil
}

func exchangeCodeForToken(ctx context.Context, code string) (string, string, int, error) {
	cfg := getBitbucketConfig()
	data := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {cfg.RedirectURL},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthBaseURL+"/access_token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", "", 0, err
	}
	req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", "", 0, fmt.Errorf("failed to exchange code for token: %s", strings.TrimSpace(string(body)))
	}

	var tokenResp OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", "", 0, err
	}

	return tokenResp.AccessToken, tokenResp.RefreshToken, tokenResp.ExpiresIn, nil
}

func refreshAccessToken(ctx context.Context, refreshToken string) (string, string, int, error) {
	cfg := getBitbucketConfig()
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthBaseURL+"/access_token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", "", 0, err
	}
	req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", "", 0, fmt.Errorf("failed to refresh token: %s", strings.TrimSpace(string(body)))
	}

	var tokenResp OAuthTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", "", 0, err
	}

	return tokenResp.AccessToken, tokenResp.RefreshToken, tokenResp.ExpiresIn, nil
}

func getBitbucketUser(ctx context.Context, accessToken string) (*BitbucketUser, error) {
	var user BitbucketUser
	if err := doJSON(ctx, accessToken, apiBaseURL+"/user", &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func saveBitbucketToken(db *gorm.DB, userID uint, user *BitbucketUser, accessToken, refreshToken string, expiresIn int) (*models.GithubToken, error) {
	token := &models.GithubToken{}
	err := db.Where("user_id = ? AND provider = ?", userID, "bitbucket").First(token).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
	token.UserID = userID
	token.Provider = "bitbucket"
	token.GithubUserID = stableNumericID(user.AccountID)
	token.GithubLogin = providerUsername(user)
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.TokenType = "Bearer"
	token.Expiry = expiry
	token.RefreshTokenExpiry = expiry

	if err := db.Save(token).Error; err != nil {
		return nil, err
	}

	return token, nil
}

func saveProvider(db *gorm.DB, userID uint, providerName, username string, installationID int64) error {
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
	err := tx.Where("user_id = ? AND name = ? AND installation_id = ?", userID, providerName, installationID).First(&provider).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}

	provider.UserID = userID
	provider.Name = providerName
	provider.Username = username
	provider.InstallationID = installationID
	provider.AppSlug = "bitbucket"
	if provider.ID == 0 {
		provider.Default = count == 0
	}

	if err := tx.Save(&provider).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func getAccessToken(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	var token models.GithubToken
	if err := db.Where("user_id = ? AND provider = ?", userID, "bitbucket").First(&token).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", errors.New("no bitbucket token found for user")
		}
		return "", err
	}

	if time.Now().Add(10 * time.Minute).After(token.Expiry) {
		if token.RefreshToken == "" {
			return "", errors.New("refresh token not available")
		}

		newAccessToken, newRefreshToken, expiresIn, err := refreshAccessToken(ctx, token.RefreshToken)
		if err != nil {
			return "", fmt.Errorf("failed to refresh access token: %w", err)
		}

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

func GetAccessToken(ctx context.Context, db *gorm.DB, userID uint) (string, error) {
	return getAccessToken(ctx, db, userID)
}

func ListRepositories(ctx context.Context, db *gorm.DB, userID uint) ([]Repository, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	var result []Repository
	nextURL := apiBaseURL + "/repositories?role=member&pagelen=100"
	for nextURL != "" {
		var payload struct {
			Next   string `json:"next"`
			Values []struct {
				Name      string `json:"name"`
				FullName  string `json:"full_name"`
				Slug      string `json:"slug"`
				Workspace struct {
					Slug string `json:"slug"`
				} `json:"workspace"`
				MainBranch struct {
					Name string `json:"name"`
				} `json:"mainbranch"`
			} `json:"values"`
		}

		if err := doJSON(ctx, accessToken, nextURL, &payload); err != nil {
			return nil, err
		}

		for _, repo := range payload.Values {
			result = append(result, Repository{
				Name:      repo.Name,
				FullName:  repo.FullName,
				Slug:      repo.Slug,
				Workspace: repo.Workspace.Slug,
				MainBranch: struct {
					Name string `json:"name"`
				}{Name: repo.MainBranch.Name},
			})
		}

		nextURL = payload.Next
	}

	return result, nil
}

func ListBranches(ctx context.Context, db *gorm.DB, userID uint, repoPath string) ([]Branch, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return nil, err
	}

	var result []Branch
	nextURL := fmt.Sprintf("%s/repositories/%s/%s/refs/branches?pagelen=100", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug))
	for nextURL != "" {
		var payload struct {
			Next   string `json:"next"`
			Values []struct {
				Name string `json:"name"`
			} `json:"values"`
		}

		if err := doJSON(ctx, accessToken, nextURL, &payload); err != nil {
			return nil, err
		}

		for _, branch := range payload.Values {
			result = append(result, Branch{Name: branch.Name})
		}

		nextURL = payload.Next
	}

	return result, nil
}

func GetLatestCommit(ctx context.Context, db *gorm.DB, userID uint, repoPath, branch string) (*Commit, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/repositories/%s/%s/commits/%s?pagelen=1", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug), url.PathEscape(normalizeBranch(branch)))
	var payload struct {
		Values []struct {
			Hash    string    `json:"hash"`
			Message string    `json:"message"`
			Date    time.Time `json:"date"`
			Author  struct {
				User struct {
					DisplayName string `json:"display_name"`
					Nickname    string `json:"nickname"`
				} `json:"user"`
				Raw string `json:"raw"`
			} `json:"author"`
		} `json:"values"`
	}

	if err := doJSON(ctx, accessToken, endpoint, &payload); err != nil {
		return nil, err
	}
	if len(payload.Values) == 0 {
		return nil, errors.New("no commits found")
	}

	commit := payload.Values[0]
	return &Commit{
		ID:      commit.Hash,
		Message: commit.Message,
		Author:  commitAuthor(commit.Author.User.DisplayName, commit.Author.User.Nickname, commit.Author.Raw),
		Date:    commit.Date,
	}, nil
}

func ListFilesFromRoot(ctx context.Context, db *gorm.DB, userID uint, repoPath, branch, folderPath string) ([]RepoFile, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/repositories/%s/%s/src/%s", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug), url.PathEscape(normalizeBranch(branch)))
	trimmedPath := strings.Trim(folderPath, "/")
	if trimmedPath != "" {
		endpoint += "/" + escapeBitbucketPath(trimmedPath)
	}
	endpoint += "?pagelen=100"

	var result []RepoFile
	nextURL := endpoint
	for nextURL != "" {
		var payload struct {
			Next   string `json:"next"`
			Values []struct {
				Path string `json:"path"`
				Type string `json:"type"`
			} `json:"values"`
		}

		if err := doJSON(ctx, accessToken, nextURL, &payload); err != nil {
			return nil, err
		}

		for _, item := range payload.Values {
			result = append(result, RepoFile{Path: item.Path, Type: item.Type})
		}

		nextURL = payload.Next
	}

	return result, nil
}

func DownloadFile(ctx context.Context, db *gorm.DB, userID uint, repoPath, branch, filePath string) ([]byte, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/repositories/%s/%s/src/%s/%s", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug), url.PathEscape(normalizeBranch(branch)), escapeBitbucketPath(strings.Trim(filePath, "/")))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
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

	return io.ReadAll(resp.Body)
}

func parseRepoPath(repo string) (string, string, error) {
	parts := strings.Split(strings.Trim(normalizeRepoPath(repo), "/"), "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid bitbucket repo path: %s", repo)
	}
	return parts[0], parts[1], nil
}

func normalizeRepoPath(repo string) string {
	repo = strings.TrimSpace(repo)
	repo = strings.TrimSuffix(repo, ".git")

	if strings.HasPrefix(repo, "git@") {
		if idx := strings.Index(repo, ":"); idx >= 0 {
			return strings.TrimPrefix(repo[idx+1:], "/")
		}
	}

	if strings.Contains(repo, "://") {
		if parsed, err := url.Parse(repo); err == nil {
			return strings.Trim(parsed.Path, "/")
		}
	}

	return strings.Trim(repo, "/")
}

func normalizeBranch(branch string) string {
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return "main"
	}
	return branch
}

func escapeBitbucketPath(filePath string) string {
	parts := strings.Split(filePath, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func doJSON(ctx context.Context, accessToken, endpoint string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		if msg := strings.TrimSpace(string(body)); msg != "" {
			return fmt.Errorf("bitbucket request failed: %s", msg)
		}
		return fmt.Errorf("bitbucket request failed: %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(dest)
}

func providerUsername(user *BitbucketUser) string {
	switch {
	case user.Nickname != "":
		return user.Nickname
	case user.Username != "":
		return user.Username
	case user.DisplayName != "":
		return user.DisplayName
	case user.UUID != "":
		return user.UUID
	default:
		return user.AccountID
	}
}

func stableNumericID(value string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(value))
	return int64(h.Sum64() & 0x7fffffffffffffff)
}

func commitAuthor(displayName, nickname, raw string) string {
	switch {
	case displayName != "":
		return displayName
	case nickname != "":
		return nickname
	default:
		return raw
	}
}
