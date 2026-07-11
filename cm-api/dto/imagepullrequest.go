package dto

type ImagePullSecretRequest struct {
	Name      string
	Namespace string
	Registry  string
	Username  string
	Password  string
}
