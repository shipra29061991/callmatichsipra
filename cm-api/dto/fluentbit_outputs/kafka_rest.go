package fluentbitoutputs

type KafkaRESTProxyOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Host       string `json:"host,omitempty"`
	Port       string `json:"port,omitempty"`
	Topic      string `json:"topic,omitempty"`
	Workers    int    `json:"workers,omitempty" default:"0"`
}
