package models

type ContainerType string

type ServiceType string

const (
	WebService     ServiceType = "web"
	PrivateService ServiceType = "private"
	CronJob        ServiceType = "cronjob"
	Job            ServiceType = "job"
	RedisService   ServiceType = "redis"
)

const (
	ContainerTypeDocker     ContainerType = "docker"
	ContainerTypePython     ContainerType = "python"
	ContainerTypeJavaScript ContainerType = "javascript"
)

type ServiceStatus string

type ServiceSecondaryStatus string

const (
	ServiceStatusEmpty     ServiceStatus = ""
	ServiceStatusRunning   ServiceStatus = "running"
	ServiceStatusSuspended ServiceStatus = "suspended"
	ServiceStatusFailed    ServiceStatus = "failed"
)

const (
	ServiceStatusBuilding          ServiceSecondaryStatus = "building"
	ServiceStatusBuildSucceeded    ServiceSecondaryStatus = "build_succeeded"
	ServiceStatusBuildFailed       ServiceSecondaryStatus = "build_failed"
	ServiceStatusReplicaSetCreated ServiceSecondaryStatus = "replicaset_created"
	ServiceStatusReplicaSetFailed  ServiceSecondaryStatus = "replicaset_failed"
	ServiceStatusReplicaSetAvl     ServiceSecondaryStatus = "replicaset_available"
	ServiceStatusReplicaSetUnavl   ServiceSecondaryStatus = "replicaset_unavailable"
	ServiceStatusRollback          ServiceSecondaryStatus = "rollback"
)

type Service struct {
	BaseModel

	// Owner (required)
	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	// Optional Project
	ProjectID *uint
	Project   *Project `gorm:"foreignKey:ProjectID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	// Identity
	Name      string `gorm:"size:100;not null;"`
	Namespace string `gorm:"size:100;not null;"`

	// Source control
	GitHubRepository string `gorm:"size:255;not null"`
	Branch           string `gorm:"size:100;not null;default:main"`
	Commit           string `gorm:"size:255"`
	BuildCmd         string `gorm:"size:255"`
	RunCmd           string `gorm:"size:255"`
	DockerFilePath   string `gorm:"size:255"`
	SourceProvider   uint   `gorm:"not null; index"`

	// Runtime
	ContainerType ContainerType `gorm:"size:20;not null"`
	ServicePort   int           `gorm:"size:255"`

	// Resources
	InstanceRequestID uint
	InstanceRequest   InstanceType `gorm:"foreignKey:InstanceRequestID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	InstanceLimitID uint
	InstanceLimit   InstanceType `gorm:"foreignKey:InstanceLimitID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`

	HealthEndPoint string `gorm:"size:100"`
	CronSchedule   string `gorm:"size:100"`

	// Visibility
	ServiceType     ServiceType            `gorm:"size:100"`
	IsPublic        bool                   `gorm:"not null;default:false"`
	PublicUrl       string                 `gorm:"size:255"`
	PrivateUrl      string                 `gorm:"size:255"`
	ServiceStatus   ServiceStatus          `gorm:"size:255"`
	SecondaryStatus ServiceSecondaryStatus `gorm:"size:225"`

	CmId                string `gorm:"size:255"`
	ActiveTag           int
	ImageTag            int
	MinReplicas         int
	RunningReplicas     int
	KubeResourceVersion string `gorm:"size:50"`
	MaxConnections      int    `gorm:"default:0"`
}
