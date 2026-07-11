package dto

type ServiceAccountDTO struct {
	Name      string
	Namespace string
	Labels    map[string]string

	AutomountServiceAccountToken *bool
}
