package fluentbitoutputs

type StackdriverOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	ProjectID  string `json:"projectId,omitempty"`
	Resource   string `json:"resource,omitempty"`
}
