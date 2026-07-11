package dto

type HPAParams struct {
	Name      string
	Namespace string
	Labels    map[string]string

	// Target
	DeploymentName string

	// Replicas
	MinReplicas int32
	MaxReplicas int32

	// Optional metrics
	TargetCPUUtilization    *int32
	TargetMemoryUtilization *int32
}
