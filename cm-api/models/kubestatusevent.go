package models

import "time"

type KubernetesEvent struct {
	BaseModel

	// 🔗 Service association
	ServiceID uint    `gorm:"not null;uniqueIndex:idx_k8s_event_unique"`
	Service   Service `gorm:"foreignKey:ServiceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	Kind string `gorm:"size:50;not null;uniqueIndex:idx_k8s_event_unique"` // Deployment, Pod, ReplicaSet

	Name string `gorm:"size:50; not null; uniqueIndex:idx_k8s_event_unique"`
	// Versioning (core dedupe key)
	ResourceVersion string `gorm:"size:100;not null;uniqueIndex:idx_k8s_event_unique"`

	// Source

	// Timestamps from k8s

	// Raw payload
	Raw JSONMap `gorm:"type:json"`

	OccurredAt time.Time `gorm:"not null;index"`
}
