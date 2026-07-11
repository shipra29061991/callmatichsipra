package routes

import (
	"cm-api/gitlab"
	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"cm-api/utils"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type gitLabWebhookHandler struct {
	db                    *gorm.DB
	serviceRepo           repository.ServiceRepository
	repositoryWebhookRepo repository.RepositoryWebhookRepository
}

type gitLabPushEventPayload struct {
	ObjectKind  string `json:"object_kind"`
	EventName   string `json:"event_name"`
	Ref         string `json:"ref"`
	Before      string `json:"before"`
	After       string `json:"after"`
	CheckoutSHA string `json:"checkout_sha"`
	Project     struct {
		ID                int64  `json:"id"`
		PathWithNamespace string `json:"path_with_namespace"`
	} `json:"project"`
}

func RegisterGitLabWebhookRoutes(urgroup *gin.RouterGroup, db *gorm.DB) {
	handler := &gitLabWebhookHandler{
		db:                    db,
		serviceRepo:           repository.NewServiceRepository(db),
		repositoryWebhookRepo: repository.NewRepositoryWebhookRepository(db),
	}

	public := urgroup.Group("/gitlab")
	public.POST("/webhook", handler.HandleWebhook)
}

func verifyGitLabWebhookToken(provided string) bool {
	expected := strings.TrimSpace(os.Getenv("GITLAB_WEBHOOK_SECRET"))
	if expected == "" {
		return true
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(provided)) == 1
}

func normalizeGitLabRepoPath(repo string) string {
	repo = strings.TrimSpace(repo)
	repo = strings.TrimSuffix(repo, ".git")
	repo = strings.TrimPrefix(repo, "https://gitlab.com/")
	repo = strings.TrimPrefix(repo, "http://gitlab.com/")
	repo = strings.TrimPrefix(repo, "git@gitlab.com:")
	repo = strings.Trim(repo, "/")
	return repo
}

func gitLabRepoLookupCandidates(repoPath string) []string {
	repoPath = normalizeGitLabRepoPath(repoPath)
	if repoPath == "" {
		return nil
	}

	candidateSet := map[string]struct{}{}
	addCandidate := func(value string) {
		value = strings.ToLower(normalizeGitLabRepoPath(value))
		if value != "" {
			candidateSet[value] = struct{}{}
		}
	}

	addCandidate(repoPath)
	addCandidate("https://gitlab.com/" + repoPath)
	addCandidate("http://gitlab.com/" + repoPath)
	addCandidate("git@gitlab.com:" + repoPath)

	candidates := make([]string, 0, len(candidateSet))
	for candidate := range candidateSet {
		candidates = append(candidates, candidate)
	}
	return candidates
}

func gitProviderKind(provider *models.Provider) string {
	name := strings.ToLower(strings.TrimSpace(provider.Name))
	switch name {
	case "github", "gitlab", "bitbucket", "ssh":
		return name
	default:
		return strings.ToLower(strings.TrimSpace(provider.AppSlug))
	}
}

func gitLabWebhookURL() (string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_API_URL")), "/")
	if baseURL == "" {
		return "", errors.New("PUBLIC_API_URL is not configured")
	}
	return baseURL + "/gitlab/webhook", nil
}

func countOtherGitLabAutoDeployServices(ctx context.Context, db *gorm.DB, repoPath string, excludeServiceID uint) (int64, error) {
	repoCandidates := gitLabRepoLookupCandidates(repoPath)
	if len(repoCandidates) == 0 {
		return 0, nil
	}

	var count int64
	err := db.WithContext(ctx).
		Model(&models.Service{}).
		Joins("JOIN service_settings ON service_settings.service_id = services.id").
		Joins("JOIN providers ON providers.id = services.source_provider").
		Where("service_settings.auto_deploy = ?", true).
		Where("services.id <> ?", excludeServiceID).
		Where("(LOWER(providers.name) = ? OR LOWER(providers.app_slug) = ?)", "gitlab", "gitlab").
		Where("LOWER(services.git_hub_repository) IN ?", repoCandidates).
		Count(&count).Error

	return count, err
}

func ensureGitLabProjectWebhook(ctx context.Context, db *gorm.DB, service *models.Service) error {

	repoPath := normalizeGitLabRepoPath(service.GitHubRepository)

	if repoPath == "" {
		return errors.New("gitlab repository path is empty")
	}

	webhookURL, err := gitLabWebhookURL()

	if err != nil {
		return err
	}

	repoWebhookRepo := repository.NewRepositoryWebhookRepository(db)

	if _, err := repoWebhookRepo.GetByProviderAndRepoPath(ctx, "gitlab", repoPath); err == nil {
		return nil
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	hooks, err := gitlab.ListProjectWebhooks(ctx, db, service.UserID, repoPath)

	if err != nil {
		return err
	}

	for _, hook := range hooks {
		if strings.EqualFold(strings.TrimSpace(hook.URL), webhookURL) && hook.PushEvents {
			return repoWebhookRepo.Save(ctx, &models.RepositoryWebhook{
				Provider: "gitlab",
				RepoPath: repoPath,
				HookID:   hook.ID,
				URL:      hook.URL,
			})
		}
	}

	hook, err := gitlab.CreateProjectWebhook(ctx, db, service.UserID, repoPath, webhookURL, strings.TrimSpace(os.Getenv("GITLAB_WEBHOOK_SECRET")))
	if err != nil {
		return err
	}

	return repoWebhookRepo.Save(ctx, &models.RepositoryWebhook{
		Provider: "gitlab",
		RepoPath: repoPath,
		HookID:   hook.ID,
		URL:      hook.URL,
	})
}

func removeGitLabProjectWebhookIfUnused(ctx context.Context, db *gorm.DB, service *models.Service) error {
	
	repoPath := normalizeGitLabRepoPath(service.GitHubRepository)
	
	if repoPath == "" {
		return nil
	}

	remaining, err := countOtherGitLabAutoDeployServices(ctx, db, repoPath, service.ID)
	
	if err != nil {
		return err
	}
	
	if remaining > 0 {
		return nil
	}

	repoWebhookRepo := repository.NewRepositoryWebhookRepository(db)
	
	webhook, err := repoWebhookRepo.GetByProviderAndRepoPath(ctx, "gitlab", repoPath)
	
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}

	if err := gitlab.DeleteProjectWebhook(ctx, db, service.UserID, repoPath, webhook.HookID); err != nil {
		return err
	}

	return repoWebhookRepo.DeleteByProviderAndRepoPath(ctx, "gitlab", repoPath)
}

func reconcileGitLabWebhookTransition(ctx context.Context, db *gorm.DB, before *models.Service, beforeAutoDeploy bool, after *models.Service, afterAutoDeploy bool) error {

	beforeProviderRepo := repository.NewProviderRepo(db)

	beforeIsGitLab := false
	
	if before != nil {
		provider, err := beforeProviderRepo.GetByID(before.SourceProvider)
		if err != nil {
			return err
		}
		beforeIsGitLab = gitProviderKind(provider) == "gitlab"
	}

	afterIsGitLab := false
	
	if after != nil {
		provider, err := beforeProviderRepo.GetByID(after.SourceProvider)
		if err != nil {
			return err
		}
		afterIsGitLab = gitProviderKind(provider) == "gitlab"
	}

	beforeRepoPath := ""
	
	if before != nil {
		beforeRepoPath = normalizeGitLabRepoPath(before.GitHubRepository)
	}
	
	afterRepoPath := ""
	
	if after != nil {
		afterRepoPath = normalizeGitLabRepoPath(after.GitHubRepository)
	}

	if before != nil && beforeIsGitLab && beforeAutoDeploy {
		needsRemove := !afterAutoDeploy || !afterIsGitLab || !strings.EqualFold(beforeRepoPath, afterRepoPath)
		if needsRemove {
			if err := removeGitLabProjectWebhookIfUnused(ctx, db, before); err != nil {
				return err
			}
		}
	}

	if after != nil && afterIsGitLab && afterAutoDeploy {
		needsEnsure := !beforeAutoDeploy || !beforeIsGitLab || !strings.EqualFold(beforeRepoPath, afterRepoPath)
		if needsEnsure {
			if err := ensureGitLabProjectWebhook(ctx, db, after); err != nil {
				return err
			}
		}
	}

	return nil
}

func (h *gitLabWebhookHandler) HandleWebhook(c *gin.Context) {

	if c.GetHeader("X-Gitlab-Event") == "System Hook" {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	if !verifyGitLabWebhookToken(c.GetHeader("X-Gitlab-Token")) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid webhook token"})
		return
	}

	var payload gitLabPushEventPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid webhook payload"})
		return
	}

	if payload.ObjectKind != "push" || payload.Project.PathWithNamespace == "" || payload.After == "" {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	branch := strings.TrimPrefix(payload.Ref, "refs/heads/")

	if branch == "" || branch == payload.Ref {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	services, err := h.serviceRepo.FindGitLabAutoDeployServices(c.Request.Context(), gitLabRepoLookupCandidates(payload.Project.PathWithNamespace), branch)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(services) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true, "matched": 0, "triggered": 0})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	matched := len(services)
	triggered := 0

	for _, service := range services {
		if service.Commit != "" && payload.Before != "" && service.Commit != payload.Before {
			continue
		}

		if _, err := kubeClient.DeployCommitWithTrigger(c.Request.Context(), service.ID, "gitlab_webhook"); err != nil {
			utils.Logger.Error("gitlab webhook auto deploy failed", "serviceId", service.ID, "error", err.Error())
			continue
		}
		triggered++
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":        true,
		"matched":   matched,
		"triggered": triggered,
	})
}
