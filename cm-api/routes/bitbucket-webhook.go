package routes

import (
	"cm-api/bitbucket"
	"cm-api/kube"
	"cm-api/models"
	"cm-api/repository"
	"cm-api/utils"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type bitbucketWebhookHandler struct {
	db                    *gorm.DB
	serviceRepo           repository.ServiceRepository
	repositoryWebhookRepo repository.RepositoryWebhookRepository
}

type bitbucketPushEventPayload struct {
	Push struct {
		Changes []struct {
			Old struct {
				Type   string `json:"type"`
				Target struct {
					Hash string `json:"hash"`
				} `json:"target"`
			} `json:"old"`
			New struct {
				Type   string `json:"type"`
				Name   string `json:"name"`
				Target struct {
					Hash string `json:"hash"`
				} `json:"target"`
			} `json:"new"`
		} `json:"changes"`
	} `json:"push"`
	Repository struct {
		FullName  string `json:"full_name"`
		Name      string `json:"name"`
		Slug      string `json:"slug"`
		Workspace struct {
			Slug string `json:"slug"`
		} `json:"workspace"`
	} `json:"repository"`
}

func RegisterBitbucketWebhookRoutes(urgroup *gin.RouterGroup, db *gorm.DB) {
	handler := &bitbucketWebhookHandler{
		db:                    db,
		serviceRepo:           repository.NewServiceRepository(db),
		repositoryWebhookRepo: repository.NewRepositoryWebhookRepository(db),
	}

	public := urgroup.Group("/bitbucket")
	public.POST("/webhook", handler.HandleWebhook)
}

func verifyBitbucketWebhookSignature(body []byte, signatureHeader string) bool {
	expected := strings.TrimSpace(os.Getenv("BITBUCKET_WEBHOOK_SECRET"))
	if expected == "" {
		return true
	}

	provided := strings.TrimSpace(signatureHeader)
	if provided == "" {
		return false
	}

	if idx := strings.Index(provided, "="); idx >= 0 {
		provided = provided[idx+1:]
	}

	mac := hmac.New(sha256.New, []byte(expected))
	mac.Write(body)
	actual := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(actual), []byte(strings.ToLower(provided)))
}

func normalizeBitbucketRepoPath(repo string) string {
	repo = strings.TrimSpace(repo)
	repo = strings.TrimSuffix(repo, ".git")
	repo = strings.TrimPrefix(repo, "https://bitbucket.org/")
	repo = strings.TrimPrefix(repo, "http://bitbucket.org/")
	repo = strings.TrimPrefix(repo, "git@bitbucket.org:")
	repo = strings.TrimPrefix(repo, "ssh://git@bitbucket.org/")
	repo = strings.TrimPrefix(repo, "ssh://bitbucket.org/")
	repo = strings.Trim(repo, "/")
	return repo
}

func bitbucketRepoLookupCandidates(repoPath string) []string {
	repoPath = normalizeBitbucketRepoPath(repoPath)
	if repoPath == "" {
		return nil
	}

	candidateSet := map[string]struct{}{}
	addCandidate := func(value string) {
		value = strings.ToLower(normalizeBitbucketRepoPath(value))
		if value != "" {
			candidateSet[value] = struct{}{}
		}
	}

	addCandidate(repoPath)
	addCandidate("https://bitbucket.org/" + repoPath)
	addCandidate("http://bitbucket.org/" + repoPath)
	addCandidate("git@bitbucket.org:" + repoPath)

	candidates := make([]string, 0, len(candidateSet))
	for candidate := range candidateSet {
		candidates = append(candidates, candidate)
	}

	return candidates
}

func bitbucketWebhookURL() (string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_API_URL")), "/")
	if baseURL == "" {
		return "", errors.New("PUBLIC_API_URL is not configured")
	}
	return baseURL + "/bitbucket/webhook", nil
}

func countOtherBitbucketAutoDeployServices(ctx context.Context, db *gorm.DB, repoPath string, excludeServiceID uint) (int64, error) {
	repoCandidates := bitbucketRepoLookupCandidates(repoPath)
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
		Where("(LOWER(providers.name) = ? OR LOWER(providers.app_slug) = ?)", "bitbucket", "bitbucket").
		Where("LOWER(services.git_hub_repository) IN ?", repoCandidates).
		Count(&count).Error

	return count, err
}

func ensureBitbucketRepositoryWebhook(ctx context.Context, db *gorm.DB, service *models.Service) error {
	repoPath := normalizeBitbucketRepoPath(service.GitHubRepository)
	if repoPath == "" {
		return errors.New("bitbucket repository path is empty")
	}

	webhookURL, err := bitbucketWebhookURL()
	if err != nil {
		return err
	}

	repoWebhookRepo := repository.NewRepositoryWebhookRepository(db)
	if _, err := repoWebhookRepo.GetByProviderAndRepoPath(ctx, "bitbucket", repoPath); err == nil {
		return nil
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	hooks, err := bitbucket.ListRepositoryWebhooks(ctx, db, service.UserID, repoPath)
	if err != nil {
		return err
	}

	for _, hook := range hooks {
		if strings.EqualFold(strings.TrimSpace(hook.URL), webhookURL) && hook.Active && containsString(hook.Events, "repo:push") {
			return repoWebhookRepo.Save(ctx, &models.RepositoryWebhook{
				Provider: "bitbucket",
				RepoPath: repoPath,
				URL:      hook.URL,
				HookUUID: hook.UUID,
			})
		}
	}

	createdHook, err := bitbucket.CreateRepositoryWebhook(ctx, db, service.UserID, repoPath, webhookURL, strings.TrimSpace(os.Getenv("BITBUCKET_WEBHOOK_SECRET")))
	if err != nil {
		return err
	}

	return repoWebhookRepo.Save(ctx, &models.RepositoryWebhook{
		Provider: "bitbucket",
		RepoPath: repoPath,
		URL:      createdHook.URL,
		HookUUID: createdHook.UUID,
	})
}

func removeBitbucketRepositoryWebhookIfUnused(ctx context.Context, db *gorm.DB, service *models.Service) error {
	repoPath := normalizeBitbucketRepoPath(service.GitHubRepository)
	if repoPath == "" {
		return nil
	}

	remaining, err := countOtherBitbucketAutoDeployServices(ctx, db, repoPath, service.ID)
	if err != nil {
		return err
	}
	if remaining > 0 {
		return nil
	}

	repoWebhookRepo := repository.NewRepositoryWebhookRepository(db)
	webhook, err := repoWebhookRepo.GetByProviderAndRepoPath(ctx, "bitbucket", repoPath)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}

	if strings.TrimSpace(webhook.HookUUID) == "" {
		return repoWebhookRepo.DeleteByProviderAndRepoPath(ctx, "bitbucket", repoPath)
	}

	if err := bitbucket.DeleteRepositoryWebhook(ctx, db, service.UserID, repoPath, webhook.HookUUID); err != nil {
		return err
	}

	return repoWebhookRepo.DeleteByProviderAndRepoPath(ctx, "bitbucket", repoPath)
}

func reconcileBitbucketWebhookTransition(ctx context.Context, db *gorm.DB, before *models.Service, beforeAutoDeploy bool, after *models.Service, afterAutoDeploy bool) error {
	beforeProviderRepo := repository.NewProviderRepo(db)

	beforeIsBitbucket := false
	if before != nil {
		provider, err := beforeProviderRepo.GetByID(before.SourceProvider)
		if err != nil {
			return err
		}
		beforeIsBitbucket = gitProviderKind(provider) == "bitbucket"
	}

	afterIsBitbucket := false
	if after != nil {
		provider, err := beforeProviderRepo.GetByID(after.SourceProvider)
		if err != nil {
			return err
		}
		afterIsBitbucket = gitProviderKind(provider) == "bitbucket"
	}

	beforeRepoPath := ""
	if before != nil {
		beforeRepoPath = normalizeBitbucketRepoPath(before.GitHubRepository)
	}

	afterRepoPath := ""
	if after != nil {
		afterRepoPath = normalizeBitbucketRepoPath(after.GitHubRepository)
	}

	if before != nil && beforeIsBitbucket && beforeAutoDeploy {
		needsRemove := !afterAutoDeploy || !afterIsBitbucket || !strings.EqualFold(beforeRepoPath, afterRepoPath)
		if needsRemove {
			if err := removeBitbucketRepositoryWebhookIfUnused(ctx, db, before); err != nil {
				return err
			}
		}
	}

	if after != nil && afterIsBitbucket && afterAutoDeploy {
		needsEnsure := !beforeAutoDeploy || !beforeIsBitbucket || !strings.EqualFold(beforeRepoPath, afterRepoPath)
		if needsEnsure {
			if err := ensureBitbucketRepositoryWebhook(ctx, db, after); err != nil {
				return err
			}
		}
	}

	return nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), target) {
			return true
		}
	}
	return false
}

func (h *bitbucketWebhookHandler) HandleWebhook(c *gin.Context) {
	if c.GetHeader("X-Event-Key") != "repo:push" {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	if !verifyBitbucketWebhookSignature(body, c.GetHeader("X-Hub-Signature")) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid webhook signature"})
		return
	}

	var payload bitbucketPushEventPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid webhook payload"})
		return
	}

	repoPath := payload.Repository.FullName
	if repoPath == "" {
		repoPath = strings.Trim(payload.Repository.Workspace.Slug+"/"+payload.Repository.Slug, "/")
	}

	if repoPath == "" || len(payload.Push.Changes) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	matchedServices := map[uint]models.Service{}
	ctx := c.Request.Context()

	for _, change := range payload.Push.Changes {
		if change.New.Type != "branch" || change.New.Name == "" || change.New.Target.Hash == "" {
			continue
		}

		services, err := h.serviceRepo.FindBitbucketAutoDeployServices(ctx, bitbucketRepoLookupCandidates(repoPath), change.New.Name)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		for _, service := range services {
			if service.Commit != "" && change.Old.Target.Hash != "" && !strings.EqualFold(service.Commit, change.Old.Target.Hash) {
				continue
			}
			matchedServices[service.ID] = service
		}
	}

	if len(matchedServices) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true, "matched": 0, "triggered": 0})
		return
	}

	kubeClient, err := kube.GetKubeClient(c)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	triggered := 0
	for _, service := range matchedServices {
		if _, err := kubeClient.DeployCommitWithTrigger(ctx, service.ID, "bitbucket_webhook"); err != nil {
			utils.Logger.Error("bitbucket webhook auto deploy failed", "serviceId", service.ID, "error", err.Error())
			continue
		}
		triggered++
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":        true,
		"matched":   len(matchedServices),
		"triggered": triggered,
	})
}
