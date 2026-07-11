package fluentbitoutputs

type FileOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Path       string `json:"path,omitempty"`
	Format     string `json:"format,omitempty"`
}
