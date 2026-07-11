package dto

import "cm-api/models"

type CreateServiceRequest struct {
	Name               string                `json:"name" binding:"required,min=3,max=50"`
	GitCreds           string                `json:"gitCreds" binding:"required"`
	GitRepo            string                `json:"gitRepo" binding:"required"`
	GitBranch          string                `json:"gitBranch" binding:"required"`
	ContainerType      string                `json:"containerType" binding:"required"`
	BuildCmd           string                `json:"buildCmd"`
	RunCmd             string                `json:"runCmd"`
	DockerFile         string                `json:"dockerFile"`
	InstanceRequestsID uint                  `json:"instanceRequests" binding:"required"`
	InstanceLimitsID   uint                  `json:"instanceLimits" binding:"required"`
	ServiceType        models.ServiceType    `json:"serviceType" binding:"required"`
	Variables          []CreateEnvVarRequest `json:"envs"`
	ServicePort        int                   `json:"servicePort" binding:"required"`
	SourceRanges       []string              `json:"sourceRanges" binding:"required"`
	HealthEndPoint     string                `json:"health" binding:"required"`
	CronSchedule       string                `json:"cronSchedule"`
	ProjectID          *string               `json:"projectId,omitempty"`
	Secrets            []Secret              `json:"secret,omitempty"`
	MaxConnections     int                   `json:"maxConnections,omitempty"`
}

type CreateRedisServiceRequest struct {
	Name               string             `json:"name" binding:"required,min=3,max=50"`
	InstanceRequestsID uint               `json:"instanceRequests" binding:"required"`
	InstanceLimitsID   uint               `json:"instanceLimits" binding:"required"`
	ProjectID          *string            `json:"projectId,omitempty"`
	ServiceType        models.ServiceType `json:"serviceType"`
}
