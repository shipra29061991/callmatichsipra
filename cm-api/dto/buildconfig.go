package dto

type BuilderConfigMap struct {
	Namespace string
	Name      string

	ECRRepo     string
	ECRRegistry string

	RepoURL  string
	Commit   string
	Branch   string
	GitToken string
	RepoRef  string

	BuildCmd string
	RunCmd   string

	ContainerType string
	GitKeyName    string

	ImageTag string

	BuilderKey string
	DockerFile string
}
