package dto

import "time"

type ServiceStatusEventResponseDTO struct {
	ID          uint      `json:"id"`
	ServiceID   uint      `json:"service_id"`
	Category    string    `json:"category"`
	Type        string    `json:"type"`
	Message     string    `json:"message,omitempty"`
	Commit      string    `json:"commit,omitempty"`
	ShortCommit string    `json:"shortCommit,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type DeploymentEventDTO struct {
	ID          uint      `json:"id"`
	ServiceId   uint      `json:"service_id"`
	Status      string    `json:"status"`
	Title       string    `json:"title"`
	Message     string    `json:"message"`
	Time        time.Time `json:"time"`
	Version     uint      `json:"version"`
	Commit      string    `json:"commit,omitempty"`
	ShortCommit string    `json:"shortCommit,omitempty"`
}
