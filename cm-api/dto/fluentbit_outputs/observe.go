package fluentbitoutputs

type ObserveOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Endpoint   string `json:"endpoint,omitempty"`
	APIKey     string `json:"apiKey,omitempty"`
}
