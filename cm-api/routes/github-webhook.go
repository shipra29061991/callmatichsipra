package routes

import (
	"cm-api/github"
	"cm-api/kube"
	"cm-api/repository"
	"cm-api/utils"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type gitHubWebhookHandler struct {
	db          *gorm.DB
	serviceRepo repository.ServiceRepository
}

type pushEventPayload struct {
	Ref        string `json:"ref"`
	Before     string `json:"before"`
	After      string `json:"after"`
	Deleted    bool   `json:"deleted"`
	Repository struct {
		Name     string `json:"name"`
		FullName string `json:"full_name"`
	} `json:"repository"`
	Installation struct {
		ID int64 `json:"id"`
	} `json:"installation"`
}

func RegisterGitHubWebhookRoutes(urgroup *gin.RouterGroup, db *gorm.DB) {
	handler := &gitHubWebhookHandler{
		db:          db,
		serviceRepo: repository.NewServiceRepository(db),
	}

	public := urgroup.Group("/github")
	public.POST("/webhook", handler.HandleWebhook)
}

func verifyGitHubWebhookSignature(body []byte, signatureHeader string) bool {
	secret := os.Getenv("GITHUB_WEBHOOK_SECRET")
	if secret == "" {
		return true
	}

	if !strings.HasPrefix(signatureHeader, "sha256=") {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	provided := strings.TrimPrefix(signatureHeader, "sha256=")

	return hmac.Equal([]byte(expected), []byte(provided))
}

func normalizeGitHubRepoPath(repo string) string {
	repo = strings.TrimSpace(strings.ToLower(repo))
	repo = strings.TrimPrefix(repo, "https://github.com/")
	repo = strings.TrimPrefix(repo, "http://github.com/")
	repo = strings.TrimPrefix(repo, "git@github.com:")
	repo = strings.TrimSuffix(repo, ".git")
	repo = strings.Trim(repo, "/")
	return repo
}

func githubRepoLookupCandidates(repoName string, owner string) []string {
	repoName = normalizeGitHubRepoPath(repoName)
	if repoName == "" {
		return nil
	}

	normalizedOwner := strings.TrimSpace(strings.ToLower(owner))
	candidateSet := map[string]struct{}{}
	addCandidate := func(value string) {
		value = normalizeGitHubRepoPath(value)
		if value != "" {
			candidateSet[value] = struct{}{}
		}
	}

	addCandidate(repoName)
	if normalizedOwner != "" {
		ownerRepo := normalizedOwner + "/" + repoName
		addCandidate(ownerRepo)
		addCandidate("https://github.com/" + ownerRepo)
		addCandidate("http://github.com/" + ownerRepo)
		addCandidate("git@github.com:" + ownerRepo)
	}

	candidates := make([]string, 0, len(candidateSet))
	for candidate := range candidateSet {
		candidates = append(candidates, candidate)
	}

	return candidates
}

func (h *gitHubWebhookHandler) HandleWebhook(c *gin.Context) {
	eventType := c.GetHeader("X-GitHub-Event")
	if eventType == "ping" {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}

	if eventType != "push" {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	if !verifyGitHubWebhookSignature(body, c.GetHeader("X-Hub-Signature-256")) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid webhook signature"})
		return
	}

	var payload pushEventPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid webhook payload"})
		return
	}

	if payload.Deleted || payload.Repository.Name == "" || payload.Installation.ID == 0 || payload.After == "" {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	branch := strings.TrimPrefix(payload.Ref, "refs/heads/")
	if branch == "" || branch == payload.Ref {
		c.JSON(http.StatusOK, gin.H{"ok": true, "ignored": true})
		return
	}

	installation, err := github.GetGitHubInstallationByInstallationID(h.db, payload.Installation.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{"ok": true, "matched": 0, "triggered": 0})
			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	repoCandidates := githubRepoLookupCandidates(payload.Repository.Name, installation.Username)
	if len(repoCandidates) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": true, "matched": 0, "triggered": 0})
		return
	}

	services, err := h.serviceRepo.FindGitHubAutoDeployServices(
		c.Request.Context(),
		installation.Username,
		repoCandidates,
		branch,
	)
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
		// In the current model, a service is considered to be following "latest"
		// when its recorded deployed SHA matches the branch tip before this push.
		if service.Commit != "" && payload.Before != "" && service.Commit != payload.Before {
			continue
		}

		if _, err := kubeClient.DeployCommitWithTrigger(c.Request.Context(), service.ID, "github_webhook"); err != nil {
			utils.Logger.Error("github webhook auto deploy failed", "serviceId", service.ID, "error", err.Error())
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
