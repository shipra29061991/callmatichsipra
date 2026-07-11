package dto

type BuildJobRequest struct {
	JobName string
	// Env ConfigMap
	EnvConfigMapName string

	// Private key ConfigMap (volume)
	VolumeConfigMapName string

	Labels map[string]string

	PodLabels map[string]string

	Namespace string

	SvcConfigMapName string
	BuilderImage     string
}
