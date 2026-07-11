package auth

import (
	"cm-api/models"
	"cm-api/repository"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

type providerOAuthAuthHandler struct {
	db                 *gorm.DB
	userRepo           *repository.UserRepository
	providerKey        string
	providerName       string
	loginFlow          string
	signupFlow         string
	getConfig          func(flowType string) *oauth2.Config
	fetchIdentity      func(client *http.Client) (providerIdentity, error)
	saveSignupProvider func(db *gorm.DB, userID uint, identity providerIdentity) error
}

type providerIdentity struct {
	Email      string
	Username   string
	ProviderID int64
}

func newProviderOAuthAuthHandler(
	db *gorm.DB,
	providerKey string,
	providerName string,
	loginFlow string,
	signupFlow string,
	getConfig func(flowType string) *oauth2.Config,
	fetchIdentity func(client *http.Client) (providerIdentity, error),
	saveSignupProvider func(db *gorm.DB, userID uint, identity providerIdentity) error,
) *providerOAuthAuthHandler {
	return &providerOAuthAuthHandler{
		db:                 db,
		userRepo:           repository.NewUserRepo(db),
		providerKey:        providerKey,
		providerName:       providerName,
		loginFlow:          loginFlow,
		signupFlow:         signupFlow,
		getConfig:          getConfig,
		fetchIdentity:      fetchIdentity,
		saveSignupProvider: saveSignupProvider,
	}
}

func (h *providerOAuthAuthHandler) register(api *gin.RouterGroup) {
	group := api.Group("/auth/" + h.providerKey)
	group.GET("/redirect/login", h.redirectForLogin)
	group.GET("/redirect/signup", h.redirectForSignup)
	group.GET("/callback/login", h.callbackLogin)
	group.GET("/callback/signup", h.callbackSignup)
}

func (h *providerOAuthAuthHandler) redirectForLogin(c *gin.Context) {
	h.redirect(c, h.loginFlow)
}

func (h *providerOAuthAuthHandler) redirectForSignup(c *gin.Context) {
	h.redirect(c, h.signupFlow)
}

func (h *providerOAuthAuthHandler) redirect(c *gin.Context, flowType string) {
	state := fmt.Sprintf("%s_%d", flowType, time.Now().UnixNano())
	oauthState := models.OAuthState{
		State:       state,
		Provider:    h.providerKey,
		RequestType: flowType,
		ExpiresAt:   time.Now().Add(10 * time.Minute),
	}

	if err := h.db.Create(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to create oauth state"})
		return
	}

	cfg := h.getConfig(flowType)
	redirectURL := AuthCodeURLWithRawRedirect(cfg, state)
	c.Redirect(http.StatusFound, redirectURL)
}

func (h *providerOAuthAuthHandler) callbackLogin(c *gin.Context) {
	h.handleCallback(c, h.loginFlow)
}

func (h *providerOAuthAuthHandler) callbackSignup(c *gin.Context) {
	h.handleCallback(c, h.signupFlow)
}

func (h *providerOAuthAuthHandler) handleCallback(c *gin.Context, expectedFlow string) {
	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing code or state"})
		return
	}

	var oauthState models.OAuthState
	if err := h.db.
		Where("state = ? AND provider = ? AND request_type = ?", state, h.providerKey, expectedFlow).
		First(&oauthState).Error; err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid oauth state"})
		return
	}
	defer h.db.Delete(&oauthState)

	if time.Now().After(oauthState.ExpiresAt) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "oauth state expired"})
		return
	}

	cfg := h.getConfig(expectedFlow)
	token, err := cfg.Exchange(c.Request.Context(), code)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to exchange code"})
		return
	}

	client := cfg.Client(c.Request.Context(), token)
	identity, err := h.fetchIdentity(client)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to fetch %s user", h.providerName)})
		return
	}

	loginRedirect := resolveLoginRedirectURL()
	signupRedirect := resolveSignupRedirectURL()

	existingUser, err := h.userRepo.FindByEmail(identity.Email)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if expectedFlow == h.loginFlow {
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

	newUser := &models.User{Email: identity.Email}
	if err := h.userRepo.Create(newUser); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	if h.saveSignupProvider != nil {
		if err := h.saveSignupProvider(h.db, newUser.ID, identity); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to save %s provider", h.providerName)})
			return
		}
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

func saveSignupProviderRecord(db *gorm.DB, userID uint, providerName, appSlug, username string, installationID int64) error {
	var count int64
	if err := db.Model(&models.Provider{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return err
	}

	provider := models.Provider{
		UserID:         userID,
		Name:           providerName,
		Username:       username,
		InstallationID: installationID,
		AppSlug:        appSlug,
		Default:        count == 0,
	}

	return db.Create(&provider).Error
}
