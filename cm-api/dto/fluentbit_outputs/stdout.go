package fluentbitoutputs

type StdoutOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Format     string `json:"format,omitempty"`
}
