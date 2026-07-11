package fluentbitoutputs

type SyslogOutput struct {
	Match       string `json:"match,omitempty"`
	MatchRegex  string `json:"matchRegex,omitempty"`
	Alias       string `json:"alias,omitempty"`
	Host        string `json:"host,omitempty"`
	Port        string `json:"port,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Facility    string `json:"facility,omitempty"`
	SeverityKey string `json:"severityKey,omitempty"`
}
