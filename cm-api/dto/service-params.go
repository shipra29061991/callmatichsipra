package dto

type ServiceParams struct {
	Name      string
	Namespace string
	Labels    map[string]string
	Selector  map[string]string

	Type       string // ClusterIP | NodePort | LoadBalancer
	Port       int32
	TargetPort int32

	// LoadBalancer specific
	Subnets      *string  // comma separated
	SourceRanges []string // optional
}
