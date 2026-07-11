package fluentbitoutputs

type VivoExporterOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Endpoint   string `json:"endpoint,omitempty"`
}
