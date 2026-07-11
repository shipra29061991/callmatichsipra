package utils

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// GenerateEmailVerificationToken generates a random token for email verification
func GenerateEmailVerificationToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// EmailConfig holds email service configuration
type EmailConfig struct {
	MailjetAPIKey    string
	MailjetSecretKey string
	FromEmail        string
	FromName         string
}

// EmailService handles sending emails
type EmailService struct {
	config EmailConfig
}

// NewEmailService creates a new email service
func NewEmailService(config EmailConfig) *EmailService {
	// If config is empty, try to load from environment
	if config.MailjetAPIKey == "" {
		config.MailjetAPIKey = os.Getenv("MAILJET_API_KEY")
	}
	if config.MailjetSecretKey == "" {
		config.MailjetSecretKey = os.Getenv("MAILJET_SECRET_KEY")
	}
	if config.FromEmail == "" {
		config.FromEmail = os.Getenv("MAILJET_FROM_EMAIL")
		if config.FromEmail == "" {
			config.FromEmail = "noreply@yourapp.com" // fallback
		}
	}
	if config.FromName == "" {
		config.FromName = os.Getenv("MAILJET_FROM_NAME")
		if config.FromName == "" {
			config.FromName = "Deploymate" // fallback
		}
	}

	return &EmailService{config: config}
}

// MailjetMessage represents a Mailjet email message
type MailjetMessage struct {
	From     MailjetEmail   `json:"From"`
	To       []MailjetEmail `json:"To"`
	Subject  string         `json:"Subject"`
	TextPart string         `json:"TextPart"`
	HTMLPart string         `json:"HTMLPart,omitempty"`
}

type MailjetEmail struct {
	Email string `json:"Email"`
	Name  string `json:"Name,omitempty"`
}

type MailjetSendRequest struct {
	Messages []MailjetMessage `json:"Messages"`
}

func (e *EmailService) SendEmail(to []string, subject string, textPart string, htmlPart string) error {
	recipients := make([]MailjetEmail, 0, len(to))
	for _, email := range to {
		email = strings.TrimSpace(email)
		if email == "" {
			continue
		}
		recipients = append(recipients, MailjetEmail{Email: email})
	}
	if len(recipients) == 0 {
		return fmt.Errorf("at least one recipient email is required")
	}

	message := MailjetMessage{
		From: MailjetEmail{
			Email: e.config.FromEmail,
			Name:  e.config.FromName,
		},
		To:       recipients,
		Subject:  subject,
		TextPart: textPart,
		HTMLPart: htmlPart,
	}

	return e.sendMailjetMessage(message)
}

// SendVerificationEmail sends a verification email using Mailjet API
func (e *EmailService) SendVerificationEmail(to string, token string, verifyURL string) error {
	// Create the verification link
	verificationLink := fmt.Sprintf("%s?token=%s", verifyURL, url.QueryEscape(token))

	// Create email message
	message := MailjetMessage{
		From: MailjetEmail{
			Email: e.config.FromEmail,
			Name:  e.config.FromName,
		},
		To: []MailjetEmail{
			{
				Email: to,
			},
		},
		Subject: "Verify Your Email Address",
		TextPart: fmt.Sprintf(`Welcome! Please verify your email address by clicking the link below:

%s

This link will expire in 24 hours.

If you didn't request this verification, please ignore this email.`, verificationLink),
		HTMLPart: fmt.Sprintf(`<div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
	<h2>Welcome!</h2>
	<p>Please verify your email address by clicking the button below:</p>
	<div style="text-align: center; margin: 30px 0;">
		<a href="%s" style="background-color: #4F46E5; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; display: inline-block;">Verify Email Address</a>
	</div>
	<p style="color: #666; font-size: 14px;">This link will expire in 24 hours.</p>
	<p style="color: #666; font-size: 14px;">If you didn't request this verification, please ignore this email.</p>
</div>`, verificationLink),
	}

	return e.sendMailjetMessage(message)
}

func (e *EmailService) SendProjectInviteEmail(to string, projectName string, permission string, signupURL string, loginURL string) error {
	subject := fmt.Sprintf("You've been invited to %s", projectName)
	message := MailjetMessage{
		From: MailjetEmail{
			Email: e.config.FromEmail,
			Name:  e.config.FromName,
		},
		To:      []MailjetEmail{{Email: to}},
		Subject: subject,
		TextPart: fmt.Sprintf(`You have been invited to join %s with %s access.

If you do not have an account yet, sign up here:
%s

If you already have an account, log in here:
%s

If you were not expecting this invitation, you can ignore this email.`, projectName, permission, signupURL, loginURL),
		HTMLPart: fmt.Sprintf(`<div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
	<h2>You've been invited to %s</h2>
	<p>You have been granted <strong>%s</strong> access.</p>
	<div style="margin: 24px 0;">
		<p><a href="%s" style="background-color: #4F46E5; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; display: inline-block;">Create an account</a></p>
		<p><a href="%s" style="background-color: #111827; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; display: inline-block;">Log in</a></p>
	</div>
	<p style="color: #666; font-size: 14px;">If you were not expecting this invitation, you can ignore this email.</p>
</div>`, projectName, permission, signupURL, loginURL),
	}

	return e.sendMailjetMessage(message)
}

func (e *EmailService) sendMailjetMessage(message MailjetMessage) error {
	requestBody := MailjetSendRequest{
		Messages: []MailjetMessage{message},
	}

	// Convert to JSON
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal email data: %w", err)
	}

	// Create HTTP request
	url := "https://api.mailjet.com/v3.1/send"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(e.config.MailjetAPIKey, e.config.MailjetSecretKey)

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mailjet API error (status %d): %s", resp.StatusCode, string(body))
	}
	return nil
}
