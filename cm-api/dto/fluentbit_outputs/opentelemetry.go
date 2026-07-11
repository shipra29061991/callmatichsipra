package fluentbitoutputs

type OpenTelemetryOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Host       string `json:"host,omitempty"`
	Port       string `json:"port,omitempty"`
	URI        string `json:"uri,omitempty"`
	TLS        bool   `json:"tls,omitempty"`
}
