package dto

import corev1 "k8s.io/api/core/v1"

type DeploymentValues struct {
	// Metadata
	Name           string
	Namespace      string
	Labels         map[string]string
	SelectorLabels map[string]string
	Annotations    map[string]string

	// Replica
	Replicas int32

	// Image
	ImageRepository string
	ImagePullPolicy string
	ImagePullSecret string

	// Service account
	ServiceAccountName string

	// Container
	ContainerName string
	ContainerPort int32
	EnvConfigMap  string
	PortName      string
	Command       []string
	Args          []string

	// Resources
	Resources ResourceValues

	// Probes
	LivenessProbe  *HTTPProbe
	ReadinessProbe *HTTPProbe

	// Scheduling
	NodeSelector      map[string]string
	Tolerations       []Toleration
	Affinity          any
	Secrets           []corev1.Secret
	ExtraVolumes      []corev1.Volume
	ExtraVolumeMounts []corev1.VolumeMount
}

type CronJobValues struct {
	Name              string
	Namespace         string
	Labels            map[string]string
	SelectorLabels    map[string]string
	Annotations       map[string]string
	Schedule          string
	ConcurrencyPolicy string

	ImageRepository    string
	ImagePullPolicy    string
	ImagePullSecret    string
	ServiceAccountName string
	ContainerName      string
	ContainerPort      int32
	EnvConfigMap       string
	Resources          ResourceValues
	LivenessProbe      *HTTPProbe
	ReadinessProbe     *HTTPProbe
	NodeSelector       map[string]string
	Tolerations        []Toleration
	Affinity           any
	Secrets            []corev1.Secret
}

type ResourceValues struct {
	Requests ResourceSpec
	Limits   ResourceSpec
}

type ResourceSpec struct {
	CPU    string
	Memory string
}

type HTTPProbe struct {
	Path string
	Port int32
}

type Toleration struct {
	Key      string
	Operator string
	Value    string
	Effect   string
}
