package fluentbitoutputs

type NATSOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Server     string `json:"server,omitempty"`
	Subject    string `json:"subject,omitempty"`
}
