package auth

import (
	"errors"
	"net/mail"
	"os"
	"time"

	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"cm-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var users = map[string]User{}

var jwtSecret = []byte(utils.GetEnv("JWT_SIGNING_SECRET", "supersecret"))

type AuthHandler struct {
	repo                  *repository.UserRepository
	emailVerificationRepo *repository.EmailVerificationRepository
	inviteRepo            *repository.CompanyUserInviteRepository
	companyUserRepo       *repository.CompanyUserRepository
	emailService          *utils.EmailService
	db                    *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {

	emailService := utils.NewEmailService(utils.EmailConfig{})

	return &AuthHandler{
		repo:                  repository.NewUserRepo(db),
		emailVerificationRepo: repository.NewEmailVerificationRepo(db),
		inviteRepo:            repository.NewCompanyUserInviteRepository(db),
		companyUserRepo:       repository.NewCompanyUserRepository(db),
		emailService:          emailService,
		db:                    db,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {

	var body struct {
		Email    string
		Password string
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	users[body.Email] = User{
		Email:    body.Email,
		Password: string(hash),
	}

	c.JSON(200, gin.H{"message": "registered"})
}

func (h *AuthHandler) Login(c *gin.Context) {

	var body struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		InviteToken string `json:"inviteToken,omitempty"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	user, _ := h.repo.FindByEmail(body.Email)
	if user == nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	if body.Password == "" {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	if err := utils.CheckPassword(user.Password, body.Password); err != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	if body.InviteToken != "" {
		if err := h.acceptInvite(body.Email, body.InviteToken, user.ID); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": user.ID,
		"email":  body.Email,
		"exp":    time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, _ := token.SignedString(jwtSecret)

	c.JSON(200, gin.H{"token": tokenString})
}

// Signup initiates the signup process by sending a verification email
func (h *AuthHandler) Signup(c *gin.Context) {

	var body struct {
		Email       string `json:"email" binding:"required"`
		Password    string `json:"password" binding:"required"`
		InviteToken string `json:"inviteToken,omitempty"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	// Validate email format
	if !isValidEmail(body.Email) {
		c.JSON(400, gin.H{"error": "invalid email format"})
		return
	}

	// Validate password length
	if len(body.Password) < 6 {
		c.JSON(400, gin.H{"error": "password must be at least 6 characters"})
		return
	}

	var invite *models.CompanyUserInvite
	if body.InviteToken != "" {
		var err error
		invite, err = h.inviteRepo.FindByToken(body.InviteToken)
		if err != nil {
			c.JSON(500, gin.H{"error": "database error"})
			return
		}
		if invite == nil {
			c.JSON(400, gin.H{"error": "invalid invitation token"})
			return
		}
		if time.Now().After(invite.ExpiresAt) {
			c.JSON(400, gin.H{"error": "invitation token expired"})
			return
		}
		if invite.Email != body.Email {
			c.JSON(400, gin.H{"error": "invitation email does not match"})
			return
		}
	}

	// Check if user already exists
	existingUser, _ := h.repo.FindByEmail(body.Email)
	if existingUser != nil {
		c.JSON(409, gin.H{"error": "email already registered"})
		return
	}

	// Check if verification already pending
	existingVerification, _ := h.emailVerificationRepo.FindByEmail(body.Email)
	if existingVerification != nil {
		// Delete old verification record
		h.emailVerificationRepo.Delete(existingVerification.Token)
	}

	// Generate verification token
	token, err := utils.GenerateEmailVerificationToken()
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to generate verification token"})
		return
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to process password"})
		return
	}

	// Create email verification record
	ev := &models.EmailVerification{
		Email:        body.Email,
		Token:        token,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		Verified:     false,
		PasswordHash: string(hash),
		InviteToken:  body.InviteToken,
	}

	if err := h.emailVerificationRepo.Create(ev); err != nil {
		c.JSON(500, gin.H{"error": "failed to create verification record"})
		return
	}

	// Send verification email
	verifyURL := os.Getenv("FRONTEND_URL") + "/verify-email"
	if verifyURL == "/verify-email" { // FRONTEND_URL not set, use default
		verifyURL = "http://localhost:5173/verify-email"
	}

	if err := h.emailService.SendVerificationEmail(body.Email, token, verifyURL); err != nil {
		c.JSON(500, gin.H{"error": "failed to send verification email"})
		return
	}

	c.JSON(200, gin.H{
		"message": "verification email sent",
		"email":   body.Email,
	})
}

// VerifyEmail verifies an email and creates the user account
func (h *AuthHandler) VerifyEmail(c *gin.Context) {

	var body struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	// Find verification record
	ev, err := h.emailVerificationRepo.FindByToken(body.Token)
	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}

	if ev == nil {
		c.JSON(404, gin.H{"error": "invalid or expired verification token"})
		return
	}

	// Check if token has expired
	if time.Now().After(ev.ExpiresAt) {
		h.emailVerificationRepo.Delete(body.Token)
		c.JSON(410, gin.H{"error": "verification token expired"})
		return
	}

	var user *models.User
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repository.NewUserRepo(tx)
		emailVerificationRepo := repository.NewEmailVerificationRepo(tx)
		companyUserRepo := repository.NewCompanyUserRepository(tx)
		inviteRepo := repository.NewCompanyUserInviteRepository(tx)

		user = &models.User{
			Email:    ev.Email,
			Password: ev.PasswordHash,
		}

		if err := userRepo.Create(user); err != nil {
			return err
		}

		if ev.InviteToken != "" {
			if err := acceptInviteWithRepos(inviteRepo, companyUserRepo, ev.Email, ev.InviteToken, user.ID); err != nil {
				return err
			}
		}

		if err := emailVerificationRepo.MarkAsVerified(body.Token); err != nil {
			return err
		}
		if err := emailVerificationRepo.Delete(body.Token); err != nil {
			return err
		}
		return nil
	}); err != nil {
		c.JSON(500, gin.H{"error": "failed to create user account"})
		return
	}

	// Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userId": user.ID,
		"email":  user.Email,
		"exp":    time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, _ := token.SignedString(jwtSecret)
	c.JSON(200, gin.H{
		"message": "email verified successfully",
		"token":   tokenString,
	})

}

func (h *AuthHandler) AppInit(c *gin.Context) {

	cmclient, err := kube.GetKubeClient(c)

	if err != nil {
		c.JSON(500, gin.H{"error": "error getting kube client"})
	}

	exists, _ := cmclient.CheckAuthCredConfigMap(c, kube.CmNamespace)

	c.JSON(200, gin.H{"init": exists})

}

func (h *AuthHandler) Me(c *gin.Context) {
	email, _ := c.Get("user")
	c.JSON(200, gin.H{"email": email})
}

func (h *AuthHandler) acceptInvite(email string, inviteToken string, userID uint) error {
	return h.db.Transaction(func(tx *gorm.DB) error {
		inviteRepo := repository.NewCompanyUserInviteRepository(tx)
		companyUserRepo := repository.NewCompanyUserRepository(tx)
		return acceptInviteWithRepos(inviteRepo, companyUserRepo, email, inviteToken, userID)
	})
}

func acceptInviteWithRepos(
	inviteRepo *repository.CompanyUserInviteRepository,
	companyUserRepo *repository.CompanyUserRepository,
	email string,
	inviteToken string,
	userID uint,
) error {
	invite, err := inviteRepo.FindByToken(inviteToken)
	if err != nil {
		return err
	}
	if invite == nil {
		return errors.New("invalid invitation token")
	}
	if invite.Email != email {
		return errors.New("invitation email does not match")
	}
	if invite.AcceptedAt != nil {
		return nil
	}
	if time.Now().After(invite.ExpiresAt) {
		return errors.New("invitation token expired")
	}

	if err := companyUserRepo.Upsert(invite.ProjectID, userID, invite.Permission); err != nil {
		return err
	}

	return inviteRepo.MarkAccepted(invite.Token)
}

// isValidEmail validates email format
func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
