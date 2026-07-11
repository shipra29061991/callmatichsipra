package dto

type ServiceListItemDTO struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	Updated       string `json:"updated"`
	ContainerType string `json:"container_type"`
	LimitCpu      string `json:"limit_cpu"`
	LimitMemory   string `json:"limit_memory"`
	RequestCpu    string `json:"request_cpu"`
	RequestMemory string `json:"request_memory"`
}

type ServiceGetResponseDTO struct {
	ID              uint   `json:"id"`
	Name            string `json:"name"`
	Repo            string `json:"repo"`
	Branch          string `json:"branch"`
	Type            string `json:"type"`
	IsPublic        string `json:"isPublic"`
	PublicURL       string `json:"public_url,omitempty"`
	PrivateURL      string `json:"private_url,omitempty"`
	DeploymentName  string `json:"deployment_name,omitempty"`
	Version         int    `json:"version,omitempty"`
	ServiceStatus   string `json:"service_status,omitempty"`
	SecondaryStatus string `json:"secondary_status,omitempty"`
	ContainerType   string `json:"container_type,omitempty"`
	LimitCpu        string `json:"limit_cpu,omitempty"`
	LimitMemory     string `json:"limit_memory,omitempty"`
	RequestCpu      string `json:"request_cpu,omitempty"`
	RequestMemory   string `json:"request_memory,omitempty"`
	MaxConnections  int    `json:"max_connections,omitempty"`
}
