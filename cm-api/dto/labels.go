package dto

type CmLabelsInput struct {
	Chart            string
	AppName          string
	Instance         string
	Version          string
	ManagedBy        string
	ServiceId        string
	TriggeredBy      string
	PodLogLabel      string
	BuildVersionTag  string
	Commit           string
	NamespaceLabel   string
	ServiceNameLabel string
	ClientId         string
}

type CmSelectorLabelsInput struct {
	AppName  string
	Instance string
}
