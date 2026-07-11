package fluentbitoutputs

type SkyWalkingOutput struct {
	Match       string `json:"match,omitempty"`
	MatchRegex  string `json:"matchRegex,omitempty"`
	Alias       string `json:"alias,omitempty"`
	Host        string `json:"host,omitempty"`
	Port        string `json:"port,omitempty"`
	ServiceName string `json:"serviceName,omitempty"`
}
