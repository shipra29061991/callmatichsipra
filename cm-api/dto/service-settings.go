package dto

import "cm-api/models"

type ServiceSettingsDTO struct {
	Name             string             `json:"name"`
	GitCreds         uint               `json:"gitCreds"`
	GitRepo          string             `json:"gitRepo"`
	GitBranch        string             `json:"gitBranch"`
	ContainerType    string             `json:"containerType"`
	BuildCmd         string             `json:"buildCmd"`
	RunCmd           string             `json:"runCmd"`
	InstanceRequests uint               `json:"instanceRequests"`
	InstanceLimits   uint               `json:"instanceLimits"`
	ServicePort      int                `json:"servicePort"`
	ServiceType      models.ServiceType `json:"serviceType"`
	SourceRanges     []string           `json:"sourceRanges"`
	Health           string             `json:"health"`
	DockerFile       string             `json:"dockerFile"`
	MaxConnections   int                `json:"maxConnections"`
	AutoScaling      bool               `json:"autoScaling"`
	AutoDeploy       bool               `json:"autoDeploy"`
	PRPreviews       bool               `json:"prPreviews"`
	Notifications    bool               `json:"notifications"`
}

type UpdateServiceDTO struct {
	Name              string               `json:"name"`
	GitHubRepository  string               `json:"gitRepo"`
	Branch            string               `json:"gitBranch"`
	Commit            string               `json:"commit"`
	BuildCmd          string               `json:"buildCmd"`
	RunCmd            string               `json:"runCmd"`
	SourceProvider    uint                 `json:"gitCreds"`
	ContainerType     models.ContainerType `json:"containerType"`
	ServicePort       int                  `json:"servicePort"`
	ServiceType       models.ServiceType   `json:"serviceType"`
	InstanceRequestID uint                 `json:"instanceRequests"`
	InstanceLimitID   uint                 `json:"instanceLimits"`
	HealthEndPoint    string               `json:"health"`
	SourceRanges      []string             `json:"sourceRanges"`
	DockerFile        string               `json:"dockerFile"`
	MaxConnections    int                  `json:"maxConnections"`
	AutoScaling       bool                 `json:"autoScaling"`
	AutoDeploy        bool                 `json:"autoDeploy"`
	PRPreviews        bool                 `json:"prPreviews"`
	Notifications     bool                 `json:"notifications"`
}
