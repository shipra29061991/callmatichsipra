package notification

import (
	"bytes"
	"cm-api/dto"
	"cm-api/models"
	"cm-api/utils"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Service struct {
	db           *gorm.DB
	emailService *utils.EmailService
	httpClient   *http.Client
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db:           db,
		emailService: utils.NewEmailService(utils.EmailConfig{}),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func AppDescriptors() []dto.NotificationAppDescriptor {
	return []dto.NotificationAppDescriptor{
		{App: models.NotificationAppEmail, DisplayName: "Email", DeliveryType: "email", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"recipientEmails"}, Notes: "Comma or newline separated recipient email addresses."},
		{App: models.NotificationAppSlack, DisplayName: "Slack", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppTeams, DisplayName: "Microsoft Teams", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}, Notes: "Uses an incoming webhook URL."},
		{App: models.NotificationAppGoogleChat, DisplayName: "Google Chat", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppDiscord, DisplayName: "Discord", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppMattermost, DisplayName: "Mattermost", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppZulip, DisplayName: "Zulip", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeBasic, SupportsOAuth: false, Fields: []string{"webhookUrl", "authUsername", "authToken", "stream", "topic"}, Notes: "Uses a Zulip bot/API endpoint plus stream and topic."},
		{App: models.NotificationAppRocketChat, DisplayName: "Rocket.Chat", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppElement, DisplayName: "Element", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeBearer, SupportsOAuth: false, Fields: []string{"webhookUrl", "authToken", "roomId"}, Notes: "Use a Matrix message endpoint and an access token."},
		{App: models.NotificationAppTwist, DisplayName: "Twist", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppChanty, DisplayName: "Chanty", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppPumble, DisplayName: "Pumble", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppRyver, DisplayName: "Ryver", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppZohoCliq, DisplayName: "Zoho Cliq", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppClickUp, DisplayName: "ClickUp", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppFlock, DisplayName: "Flock", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppClariti, DisplayName: "Clariti", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppWire, DisplayName: "Wire", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeBearer, SupportsOAuth: false, Fields: []string{"webhookUrl", "authToken"}},
		{App: models.NotificationAppExoPlatform, DisplayName: "eXo Platform", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
		{App: models.NotificationAppZenzap, DisplayName: "Zenzap", DeliveryType: "webhook", PreferredAuthMode: models.NotificationAuthModeWebhook, SupportsOAuth: false, Fields: []string{"webhookUrl"}},
	}
}

func PreferredAuthModeForApp(app models.NotificationApp) models.NotificationAuthMode {
	for _, item := range AppDescriptors() {
		if item.App == app {
			return item.PreferredAuthMode
		}
	}
	return models.NotificationAuthModeWebhook
}

type serviceEventEnvelope struct {
	Event       models.ServiceStatusEvent
	Service     models.Service
	ProjectName string
}

func (s *Service) DispatchServiceEvent(ctx context.Context, event models.ServiceStatusEvent) error {
	var service models.Service
	if err := s.db.WithContext(ctx).Preload("Project").First(&service, event.ServiceID).Error; err != nil {
		return err
	}

	var destinations []models.NotificationDestination
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", service.UserID).
		Where("enabled = ?", true).
		Order("created_at DESC").
		Find(&destinations).Error; err != nil {
		return err
	}

	envelope := serviceEventEnvelope{
		Event:   event,
		Service: service,
	}
	if service.Project != nil {
		envelope.ProjectName = service.Project.Name
	}

	for _, destination := range destinations {
		if err := s.sendToDestination(ctx, destination, envelope); err != nil {
			utils.Logger.Error("failed to send notification", "destinationId", destination.ID, "app", destination.App, "serviceId", event.ServiceID, "error", err.Error())
		}
	}

	return nil
}

func (s *Service) sendToDestination(ctx context.Context, destination models.NotificationDestination, envelope serviceEventEnvelope) error {
	if destination.App == models.NotificationAppEmail {
		return s.sendEmail(destination, envelope)
	}
	return s.sendWebhook(ctx, destination, envelope)
}

func (s *Service) sendEmail(destination models.NotificationDestination, envelope serviceEventEnvelope) error {
	recipients := readStringList(destination.Config, "recipientEmails")
	if len(recipients) == 0 {
		return fmt.Errorf("recipientEmails config is required")
	}

	subject, textBody, htmlBody := renderNotificationMessage(envelope)
	return s.emailService.SendEmail(recipients, subject, textBody, htmlBody)
}

func (s *Service) sendWebhook(ctx context.Context, destination models.NotificationDestination, envelope serviceEventEnvelope) error {
	payload, contentType, err := buildWebhookPayload(destination, envelope)
	if err != nil {
		return err
	}

	webhookURL := resolvedWebhookURL(destination)
	if webhookURL == "" {
		return fmt.Errorf("webhookUrl is required")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", contentType)
	applyAuthHeaders(req, destination)
	applyCustomHeaders(req, destination.Config)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	return nil
}

func applyAuthHeaders(req *http.Request, destination models.NotificationDestination) {
	switch destination.AuthMode {
	case models.NotificationAuthModeBasic:
		req.SetBasicAuth(destination.AuthUsername, destination.AuthToken)
	case models.NotificationAuthModeBearer:
		if strings.TrimSpace(destination.AuthToken) != "" {
			req.Header.Set("Authorization", "Bearer "+destination.AuthToken)
		}
	case models.NotificationAuthModeBotToken:
		if strings.TrimSpace(destination.AuthToken) != "" {
			req.Header.Set("Authorization", "Bot "+destination.AuthToken)
		}
	}
}

func applyCustomHeaders(req *http.Request, config models.JSONMap) {
	rawHeaders, ok := config["headers"]
	if !ok {
		return
	}
	headers, ok := rawHeaders.(map[string]any)
	if !ok {
		return
	}
	for key, value := range headers {
		headerValue := strings.TrimSpace(fmt.Sprintf("%v", value))
		if key != "" && headerValue != "" {
			req.Header.Set(key, headerValue)
		}
	}
}

func buildWebhookPayload(destination models.NotificationDestination, envelope serviceEventEnvelope) (map[string]any, string, error) {
	subject, textBody, _ := renderNotificationMessage(envelope)
	color := statusColor(envelope.Event.Type)

	switch destination.App {
	case models.NotificationAppSlack, models.NotificationAppMattermost, models.NotificationAppRocketChat, models.NotificationAppChanty, models.NotificationAppPumble, models.NotificationAppRyver, models.NotificationAppClickUp, models.NotificationAppFlock, models.NotificationAppClariti, models.NotificationAppExoPlatform, models.NotificationAppZenzap:
		return map[string]any{"text": "*" + subject + "*\n" + textBody}, "application/json", nil
	case models.NotificationAppGoogleChat:
		return map[string]any{"text": subject + "\n" + textBody}, "application/json", nil
	case models.NotificationAppDiscord:
		return map[string]any{"content": "**" + subject + "**\n" + textBody}, "application/json", nil
	case models.NotificationAppTeams:
		return map[string]any{
			"@type":      "MessageCard",
			"@context":   "https://schema.org/extensions",
			"themeColor": color,
			"summary":    subject,
			"title":      subject,
			"text":       strings.ReplaceAll(textBody, "\n", "<br/>"),
		}, "application/json", nil
	case models.NotificationAppZohoCliq:
		return map[string]any{"text": subject + "\n" + textBody}, "application/json", nil
	case models.NotificationAppTwist:
		return map[string]any{"title": subject, "content": textBody}, "application/json", nil
	case models.NotificationAppWire:
		return map[string]any{"text": subject + "\n" + textBody}, "application/json", nil
	case models.NotificationAppElement:
		roomID := readString(destination.Config, "roomId")
		if roomID == "" {
			return nil, "", fmt.Errorf("roomId config is required for Element")
		}
		return map[string]any{"msgtype": "m.text", "body": subject + "\n" + textBody}, "application/json", nil
	case models.NotificationAppZulip:
		stream := readString(destination.Config, "stream")
		topic := readString(destination.Config, "topic")
		if stream == "" || topic == "" {
			return nil, "", fmt.Errorf("stream and topic config are required for Zulip")
		}
		return map[string]any{
			"type":    "stream",
			"to":      stream,
			"topic":   topic,
			"content": "**" + subject + "**\n" + textBody,
		}, "application/json", nil
	default:
		return map[string]any{"text": subject + "\n" + textBody}, "application/json", nil
	}
}

func resolvedWebhookURL(destination models.NotificationDestination) string {
	webhookURL := strings.TrimSpace(destination.WebhookURL)
	if destination.App != models.NotificationAppElement || webhookURL == "" || strings.Contains(webhookURL, "/send/") {
		return webhookURL
	}

	roomID := readString(destination.Config, "roomId")
	if roomID == "" {
		return webhookURL
	}

	txnID := url.PathEscape(fmt.Sprintf("callmatic-%d", time.Now().UnixNano()))
	return strings.TrimRight(webhookURL, "/") + "/_matrix/client/v3/rooms/" + url.PathEscape(roomID) + "/send/m.room.message/" + txnID
}

func renderNotificationMessage(envelope serviceEventEnvelope) (string, string, string) {
	occurredAt := envelope.Event.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	serviceName := envelope.Service.Name
	projectName := envelope.ProjectName
	if projectName == "" {
		projectName = "Unassigned"
	}

	subject := fmt.Sprintf("[%s] %s", serviceName, envelope.Event.Type)
	textBody := strings.Join([]string{
		fmt.Sprintf("Service: %s", serviceName),
		fmt.Sprintf("Project: %s", projectName),
		fmt.Sprintf("Category: %s", envelope.Event.Category),
		fmt.Sprintf("Status Event: %s", envelope.Event.Type),
		fmt.Sprintf("Triggered By: %s", fallbackString(envelope.Event.TriggeredBy, "system")),
		fmt.Sprintf("Occurred At: %s", occurredAt.UTC().Format(time.RFC3339)),
		renderOptionalLine("Version", fmt.Sprintf("%d", envelope.Event.ImageTag)),
		renderOptionalLine("Commit", envelope.Event.Commit),
		renderOptionalLine("Message", envelope.Event.Message),
	}, "\n")

	htmlBody := fmt.Sprintf(
		"<div style=\"font-family:Arial,sans-serif;max-width:640px;margin:0 auto\"><h2>%s</h2><p><strong>Service:</strong> %s</p><p><strong>Project:</strong> %s</p><p><strong>Category:</strong> %s</p><p><strong>Status Event:</strong> %s</p><p><strong>Triggered By:</strong> %s</p><p><strong>Occurred At:</strong> %s</p>%s%s%s</div>",
		html.EscapeString(subject),
		html.EscapeString(serviceName),
		html.EscapeString(projectName),
		html.EscapeString(string(envelope.Event.Category)),
		html.EscapeString(string(envelope.Event.Type)),
		html.EscapeString(fallbackString(envelope.Event.TriggeredBy, "system")),
		html.EscapeString(occurredAt.UTC().Format(time.RFC3339)),
		renderOptionalHTML("Version", fmt.Sprintf("%d", envelope.Event.ImageTag)),
		renderOptionalHTML("Commit", envelope.Event.Commit),
		renderOptionalHTML("Message", envelope.Event.Message),
	)

	return subject, textBody, htmlBody
}

func renderOptionalLine(label string, value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "0" {
		return ""
	}
	return fmt.Sprintf("%s: %s", label, value)
}

func renderOptionalHTML(label string, value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "0" {
		return ""
	}
	return fmt.Sprintf("<p><strong>%s:</strong> %s</p>", html.EscapeString(label), html.EscapeString(value))
}

func readString(config models.JSONMap, key string) string {
	if config == nil {
		return ""
	}
	value, ok := config[key]
	if !ok || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprintf("%v", value))
}

func readStringList(config models.JSONMap, key string) []string {
	if config == nil {
		return nil
	}
	value, ok := config[key]
	if !ok || value == nil {
		return nil
	}

	switch v := value.(type) {
	case []string:
		return compactStrings(v)
	case []any:
		items := make([]string, 0, len(v))
		for _, item := range v {
			items = append(items, fmt.Sprintf("%v", item))
		}
		return compactStrings(items)
	case string:
		return splitList(v)
	default:
		return splitList(fmt.Sprintf("%v", v))
	}
}

func splitList(value string) []string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	})
	return compactStrings(parts)
}

func compactStrings(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func fallbackString(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func statusColor(eventType models.ServiceEventType) string {
	switch eventType {
	case models.BuildFailed, models.DeployFailed, models.ReplicaSetFailed, models.ImagePullFailed, models.InstanceFailed:
		return "D92D20"
	case models.BuildSucceeded, models.DeployLive, models.ServiceRecovered, models.ServiceResumed, models.ReplicaSetAvailable:
		return "12B76A"
	default:
		return "155EEF"
	}
}
