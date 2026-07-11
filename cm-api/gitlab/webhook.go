package gitlab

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

type ProjectWebhook struct {
	ID                     int64  `json:"id"`
	URL                    string `json:"url"`
	PushEvents             bool   `json:"push_events"`
	PushEventsBranchFilter string `json:"push_events_branch_filter"`
}

type createProjectWebhookRequest struct {
	URL                    string `json:"url"`
	PushEvents             bool   `json:"push_events"`
	PushEventsBranchFilter string `json:"push_events_branch_filter,omitempty"`
	Token                  string `json:"token,omitempty"`
	Description            string `json:"description,omitempty"`
}

func ListProjectWebhooks(ctx context.Context, db *gorm.DB, userID uint, projectID string) ([]ProjectWebhook, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/hooks", url.PathEscape(projectID)), nil)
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
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to list gitlab project webhooks: %s", strings.TrimSpace(string(body)))
	}

	var hooks []ProjectWebhook
	if err := json.NewDecoder(resp.Body).Decode(&hooks); err != nil {
		return nil, err
	}

	return hooks, nil
}

func CreateProjectWebhook(ctx context.Context, db *gorm.DB, userID uint, projectID string, webhookURL string, secretToken string) (*ProjectWebhook, error) {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return nil, err
	}

	payload := createProjectWebhookRequest{
		URL:         webhookURL,
		PushEvents:  true,
		Description: "Callmatic auto deploy",
	}
	if secretToken != "" {
		payload.Token = secretToken
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/hooks", url.PathEscape(projectID)), bytes.NewReader(body))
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
		return nil, fmt.Errorf("failed to create gitlab project webhook: %s", strings.TrimSpace(string(respBody)))
	}

	var hook ProjectWebhook
	if err := json.NewDecoder(resp.Body).Decode(&hook); err != nil {
		return nil, err
	}

	return &hook, nil
}

func DeleteProjectWebhook(ctx context.Context, db *gorm.DB, userID uint, projectID string, hookID int64) error {
	accessToken, err := getAccessToken(ctx, db, userID)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/hooks/%d", url.PathEscape(projectID), hookID), nil)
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
		return fmt.Errorf("failed to delete gitlab project webhook: %s", strings.TrimSpace(string(respBody)))
	}

	return nil
}
