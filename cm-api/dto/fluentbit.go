package dto

import corev1 "k8s.io/api/core/v1"

type FluentBitSection struct {
	Name    string            `json:"name"`
	Options map[string]string `json:"options,omitempty"`
}

type FluentBitConfig struct {
	Service    map[string]string  `json:"service,omitempty"`
	Inputs     []FluentBitSection `json:"inputs,omitempty"`
	Filters    []FluentBitSection `json:"filters,omitempty"`
	Outputs    []FluentBitSection `json:"outputs,omitempty"`
	ExtraFiles map[string]string  `json:"extraFiles,omitempty"`
	LogFields  map[string]string  `json:"logFields,omitempty"`
}

type FluentBitDeploymentValues struct {
	Name           string
	Namespace      string
	Labels         map[string]string
	SelectorLabels map[string]string
	Annotations    map[string]string
	Replicas       int32

	ImageRepository string
	ImagePullPolicy string
	ImagePullSecret string

	ServiceAccountName string
	ContainerName      string
	ConfigMapName      string

	Config FluentBitConfig

	Resources         ResourceValues
	NodeSelector      map[string]string
	Tolerations       []Toleration
	Affinity          any
	ExtraVolumes      []corev1.Volume
	ExtraVolumeMounts []corev1.VolumeMount
}
