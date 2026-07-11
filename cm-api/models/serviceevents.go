package models

import (
	"strings"
	"time"
)

type ServiceEventCategory string
type ServiceEventType string

const (
	CategoryDeploy          ServiceEventCategory = "DEPLOY"
	CategoryService         ServiceEventCategory = "SERVICE"
	CategoryScaling         ServiceEventCategory = "SCALING"
	CategoryMaintenance     ServiceEventCategory = "MAINTENANCE"
	CategoryMaintenanceMode ServiceEventCategory = "MAINTENANCE_MODE"
	CategoryEdgeCache       ServiceEventCategory = "EDGE_CACHE"
)

const (
	DeployStarted            ServiceEventType = "SERVICE_STARTED"
	CmDeployFailed           ServiceEventType = "ERROR_CREATING_VERSION"
	ReplicaSetCreated        ServiceEventType = "VERSION_CREATED"
	ReplicaSetFailed         ServiceEventType = "VERSION_FAILED"
	ReplicaSetAvailable      ServiceEventType = "VERSION_AVAILABLE"
	DeployLive               ServiceEventType = "SERVICE_LIVE"
	DeployFailed             ServiceEventType = "SERVICE_FAILED"
	BuildStarted             ServiceEventType = "BUILD_STARTED"
	BuildSucceeded           ServiceEventType = "BUILD_SUCCEEDED"
	BuildFailed              ServiceEventType = "BUILD_FAILED"
	ImagePullFailed          ServiceEventType = "IMAGE_PULL_FAILED"
	InitialDeployHookStarted ServiceEventType = "INITIAL_DEPLOY_HOOK_STARTED"
	InitialDeployHookEnded   ServiceEventType = "INITIAL_DEPLOY_HOOK_ENDED"
	PipelineMinutesExhausted ServiceEventType = "PIPELINE_MINUTES_EXHAUSTED"
	WorkflowDeployStarted    ServiceEventType = "WORKFLOW_DEPLOY_STARTED"
	WorkflowDeployEnded      ServiceEventType = "WORKFLOW_DEPLOY_ENDED"
)

const (
	ServiceResumed   ServiceEventType = "SERVICE_RESUMED"
	ServiceSuspended ServiceEventType = "SERVICE_SUSPENDED"
	ServiceRecovered ServiceEventType = "SERVICE_RECOVERED"
	InstanceFailed   ServiceEventType = "INSTANCE_FAILED"
	ServerRestarted  ServiceEventType = "SERVER_RESTARTED"
)

const (
	AutoscalingStarted       ServiceEventType = "AUTOSCALING_STARTED"
	AutoscalingEnded         ServiceEventType = "AUTOSCALING_ENDED"
	AutoscalingConfigChanged ServiceEventType = "AUTOSCALING_CONFIG_CHANGED"
	InstanceCountChanged     ServiceEventType = "INSTANCE_COUNT_CHANGED"
	InstanceTypeChanged      ServiceEventType = "INSTANCE_TYPE_CHANGED"
	BranchChanged            ServiceEventType = "BRANCH_CHANGED"
	CommitIgnored            ServiceEventType = "COMMIT_IGNORED"
)

const (
	MaintenanceStarted        ServiceEventType = "MAINTENANCE_STARTED"
	MaintenanceEnded          ServiceEventType = "MAINTENANCE_ENDED"
	MaintenanceDeployStarted  ServiceEventType = "MAINTENANCE_DEPLOY_STARTED"
	MaintenanceDeployFinished ServiceEventType = "MAINTENANCE_DEPLOY_FINISHED"
)

const (
	MaintenanceModeConfigChanged ServiceEventType = "MAINTENANCE_MODE_CONFIG_CHANGED"
	MaintenanceModeURIUpdated    ServiceEventType = "MAINTENANCE_MODE_URI_UPDATED"
)

type ServiceStatusEvent struct {
	BaseModel

	ServiceID uint `gorm:"not null;index"`

	// Categorization
	Category ServiceEventCategory `gorm:"size:50;not null;index"`
	Type     ServiceEventType     `gorm:"size:100;not null;index"`

	ImageTag int `gorm:"type:int;default:null"`

	Commit string `gorm:"size:200"`
	// ShortCommit is derived from Commit for UI/API consumers.
	ShortCommit string `gorm:"-" json:"shortCommit,omitempty"`

	// Human readable message (optional but useful)
	Message string `gorm:"type:text"`

	// Optional metadata (scaling counts, old/new values, error messages, etc.)
	Metadata JSONMap `gorm:"type:json"` // use datatypes.JSON if not using custom type

	// Actor info (optional)
	TriggeredBy string `gorm:"size:100"` // system, user, pipeline, autoscaler

	// Correlation
	DeploymentID string `gorm:"size:100;index"`
	WorkflowID   string `gorm:"size:100;index"`

	// Timestamp override (useful for backfilled events)
	OccurredAt time.Time `gorm:"not null;index"`
}

func ShortCommitSHA(commit string) string {
	commit = strings.TrimSpace(commit)
	if commit == "" {
		return ""
	}
	if len(commit) <= 7 {
		return commit
	}
	return commit[:7]
}

func (e *ServiceStatusEvent) PopulateDerivedFields() {
	if e == nil {
		return
	}
	e.ShortCommit = ShortCommitSHA(e.Commit)
}
