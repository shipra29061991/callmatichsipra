package fluentbitoutputs

type PrometheusExporterOutput struct {
	Match        string   `json:"match,omitempty"`
	MatchRegex   string   `json:"matchRegex,omitempty"`
	Alias        string   `json:"alias,omitempty"`
	AddLabel     []string `json:"addLabel,omitempty"`
	AddTimestamp bool     `json:"addTimestamp,omitempty" default:"false"`
	Host         string   `json:"host,omitempty" default:"0.0.0.0"`
	Port         string   `json:"port,omitempty" default:"2021"`
	Workers      int      `json:"workers,omitempty" default:"0"`
}
