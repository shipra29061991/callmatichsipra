package fluentbitoutputs

type ForwardOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Host       string `json:"host,omitempty"`
	Port       string `json:"port,omitempty"`
	TLS        bool   `json:"tls,omitempty"`
	Workers    int    `json:"workers,omitempty" default:"2"`
}
