package bitbucket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"gorm.io/gorm"
)

type RepositoryWebhook struct {
	UUID        string   `json:"uuid"`
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Active      bool     `json:"active"`
	Events      []string `json:"events"`
}

type createRepositoryWebhookRequest struct {
	Description string   `json:"description"`
	URL         string   `json:"url"`
	Active      bool     `json:"active"`
	Secret      string   `json:"secret,omitempty"`
	Events      []string `json:"events"`
}

func ListRepositoryWebhooks(ctx context.Context, db *gorm.DB, userID uint, repoPath string) ([]RepositoryWebhook, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return nil, err
	}

	var result []RepositoryWebhook
	nextURL := fmt.Sprintf("%s/repositories/%s/%s/hooks", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug))
	for nextURL != "" {
		var payload struct {
			Next   string              `json:"next"`
			Values []RepositoryWebhook `json:"values"`
		}

		if err := doJSON(ctx, accessToken, nextURL, &payload); err != nil {
			return nil, err
		}

		result = append(result, payload.Values...)
		nextURL = payload.Next
	}

	return result, nil
}

func CreateRepositoryWebhook(ctx context.Context, db *gorm.DB, userID uint, repoPath, webhookURL, secret string) (*RepositoryWebhook, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return nil, err
	}

	payload := createRepositoryWebhookRequest{
		Description: "Callmatic auto deploy",
		URL:         webhookURL,
		Active:      true,
		Events:      []string{"repo:push"},
	}
	if strings.TrimSpace(secret) != "" {
		payload.Secret = strings.TrimSpace(secret)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/repositories/%s/%s/hooks", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug)), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create bitbucket repository webhook: %s", strings.TrimSpace(string(respBody)))
	}

	var hook RepositoryWebhook
	if err := json.NewDecoder(resp.Body).Decode(&hook); err != nil {
		return nil, err
	}

	return &hook, nil
}

func DeleteRepositoryWebhook(ctx context.Context, db *gorm.DB, userID uint, repoPath, webhookUUID string) error {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return err
	}

	workspace, repoSlug, err := parseRepoPath(repoPath)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fmt.Sprintf("%s/repositories/%s/%s/hooks/%s", apiBaseURL, url.PathEscape(workspace), url.PathEscape(repoSlug), url.PathEscape(webhookUUID)), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if resp.StatusCode >= http.StatusBadRequest {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete bitbucket repository webhook: %s", strings.TrimSpace(string(respBody)))
	}

	return nil
}
