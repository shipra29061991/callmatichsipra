package models

type ReplicaSetStatus string

const (
	VersionLive     ReplicaSetStatus = "live"
	VersionFailed   ReplicaSetStatus = "failed"
	VersionUpcoming ReplicaSetStatus = "upcoming"
	VerionRollback  ReplicaSetStatus = "rollback"
	VersionInactive ReplicaSetStatus = "inactive"
	VersionAborted  ReplicaSetStatus = "aborted"
)

type ReplicaSet struct {
	BaseModel

	// Service reference
	ServiceID uint    `gorm:"not null;index"`
	Service   Service `gorm:"foreignKey:ServiceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	// Version of the replicaset (image tag)
	Version int `gorm:"not null"`

	// UniqueID combines deploymentID and imageTag for uniqueness
	UniqueID string `gorm:"uniqueIndex;size:255;not null"`

	// Labels from the kubernetes replicaset
	Labels map[string]string `gorm:"type:json;serializer:json"`

	// Status (secondary service status like "live", "upcoming", "inactive")
	Status ReplicaSetStatus `gorm:"size:225"`
}

// TableName specifies the table name for the ReplicaSet model
func (ReplicaSet) TableName() string {
	return "replicasets"
}
