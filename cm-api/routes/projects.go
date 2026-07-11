package routes

import (
	"cm-api/dto"
	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"cm-api/utils"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProjectHandler struct {
	repo         *repository.ProjectRepository
	accessRepo   *repository.CompanyUserRepository
	userRepo     *repository.UserRepository
	inviteRepo   *repository.CompanyUserInviteRepository
	emailService *utils.EmailService
}

func NewProjectHandler(db *gorm.DB) *ProjectHandler {
	return &ProjectHandler{
		repo:         repository.NewProjectRepository(db),
		accessRepo:   repository.NewCompanyUserRepository(db),
		userRepo:     repository.NewUserRepo(db),
		inviteRepo:   repository.NewCompanyUserInviteRepository(db),
		emailService: utils.NewEmailService(utils.EmailConfig{}),
	}
}

func projectNamespace(project *models.Project) string {
	return utils.SanitizeK8sName(strings.ToLower(project.Name)) + "-" + strconv.FormatUint(uint64(project.ID), 10)
}

func (h *ProjectHandler) Create(c *gin.Context) {
	var req dto.CreateProjectDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project := models.Project{
		Name:   req.Name,
		UserID: c.GetUint("userId"),
	}

	if err := h.repo.Create(&project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	cmclient, err := kube.GetKubeClient(c)
	if err != nil {
		_ = h.repo.Delete(project.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error getting kube client"})
		return
	}

	namespace := projectNamespace(&project)
	if err := cmclient.EnsureNamespaceExists(c, namespace); err != nil {
		_ = h.repo.Delete(project.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error creating namespace"})
		return
	}

	if err := h.accessRepo.Upsert(project.ID, c.GetUint("userId"), models.ProjectPermissionDeploy); err != nil {
		_ = h.repo.Delete(project.ID)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (h *ProjectHandler) List(c *gin.Context) {
	projects, err := h.repo.FindAll(c.GetUint("userId"))
	logger.Info("Getting projects", "number", len(projects))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []dto.ProjectResponseDTO
	resp = []dto.ProjectResponseDTO{}
	for _, p := range projects {
		resp = append(resp, dto.ProjectResponseDTO{
			ID:   p.ID,
			Name: p.Name,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ProjectHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), project.ID, models.ProjectPermissionView)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return
	}

	c.JSON(http.StatusOK, dto.ProjectResponseDTO{
		ID:   project.ID,
		Name: project.Name,
	})
}

func (h *ProjectHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.UpdateProjectDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), project.ID, models.ProjectPermissionDeploy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return
	}

	project.Name = req.Name

	if err := h.repo.Update(project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *ProjectHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), project.ID, models.ProjectPermissionDeploy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return
	}

	if err := h.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *ProjectHandler) GrantAccess(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.GrantProjectAccessDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target, err := h.userRepo.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if target == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if req.Permission.Rank() == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project permission"})
		return
	}

	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), project.ID, models.ProjectPermissionDeploy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return
	}

	if err := h.accessRepo.Upsert(uint(id), target.ID, req.Permission); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"projectId":  uint(id),
		"userId":     target.ID,
		"email":      target.Email,
		"permission": req.Permission,
	})
}

func (h *ProjectHandler) ListAccess(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), project.ID, models.ProjectPermissionView)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return
	}

	members, err := h.accessRepo.ListByProjectID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	resp := make([]dto.ProjectAccessDTO, 0, len(members))
	for _, member := range members {
		resp = append(resp, dto.ProjectAccessDTO{
			UserID:     member.UserID,
			Email:      member.User.Email,
			Permission: member.Permission,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ProjectHandler) InviteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	project, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	allowed, err := h.accessRepo.HasPermission(c.GetUint("userId"), project.ID, models.ProjectPermissionDeploy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient project permission"})
		return
	}

	var req dto.GrantProjectAccessDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Permission.Rank() == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project permission"})
		return
	}

	existingUser, err := h.userRepo.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if existingUser != nil {
		if member, err := h.accessRepo.FindByProjectAndUser(project.ID, existingUser.ID); err == nil && member != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "user already has project access"})
			return
		}
	}

	token, err := utils.GenerateEmailVerificationToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate invite token"})
		return
	}

	active, err := h.inviteRepo.FindActiveByProjectAndEmail(project.ID, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	invite := &models.CompanyUserInvite{
		ProjectID:       project.ID,
		Email:           req.Email,
		Permission:      req.Permission,
		Token:           token,
		ExpiresAt:       time.Now().Add(7 * 24 * time.Hour),
		CreatedByUserID: c.GetUint("userId"),
	}

	if active != nil {
		active.Permission = req.Permission
		active.Token = token
		active.ExpiresAt = invite.ExpiresAt
		active.CreatedByUserID = c.GetUint("userId")
		active.AcceptedAt = nil
		invite = active
		if err := h.inviteRepo.Save(invite); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else if err := h.inviteRepo.Create(invite); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	signupURL := utils.GetEnv("FRONTEND_URL", "http://localhost:5173") + "/signup?inviteToken=" + url.QueryEscape(invite.Token)
	loginURL := utils.GetEnv("FRONTEND_URL", "http://localhost:5173") + "/login?inviteToken=" + url.QueryEscape(invite.Token)

	if err := h.emailService.SendProjectInviteEmail(req.Email, project.Name, string(req.Permission), signupURL, loginURL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send invite email"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"projectId":  project.ID,
		"email":      req.Email,
		"permission": req.Permission,
	})
}

func RegisterProjectRoutes(r *gin.RouterGroup, db *gorm.DB) {
	handler := NewProjectHandler(db)

	projects := r.Group("/projects")

	{
		projects.POST("", handler.Create)
		projects.GET("", handler.List)
		projects.GET("/:id", handler.Get)
		projects.PUT("/:id", handler.Update)
		projects.DELETE("/:id", handler.Delete)
		projects.POST("/:id/invites", handler.InviteUser)
		projects.POST("/:id/access", handler.GrantAccess)
		projects.GET("/:id/access", handler.ListAccess)
	}
}
