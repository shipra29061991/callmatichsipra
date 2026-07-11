package dto

type JobFailureInfo struct {
	Reason    string
	Message   string
	ExitCode  *int32
	Container string
	PodName   string
	Source    string // Job | Pod | Container | Event
}
