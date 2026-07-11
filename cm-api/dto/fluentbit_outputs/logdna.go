package fluentbitoutputs

type LogDNAOutput struct {
	Match          string `json:"match,omitempty"`
	MatchRegex     string `json:"matchRegex,omitempty"`
	Alias          string `json:"alias,omitempty"`
	ApiKey         string `json:"apiKey,omitempty"`
	App            string `json:"app,omitempty" default:"Fluent Bit"`
	File           string `json:"file,omitempty"`
	Hostname       string `json:"hostname,omitempty"`
	IP             string `json:"ip,omitempty"`
	LogDNAEndpoint string `json:"logdnaEndpoint,omitempty" default:"/logs/ingest"`
	LogDNAHost     string `json:"logdnaHost,omitempty" default:"logs.logdna.com"`
	LogDNAPort     string `json:"logdnaPort,omitempty" default:"443"`
	MAC            string `json:"mac,omitempty"`
	Tags           string `json:"tags,omitempty"`
	Workers        int    `json:"workers,omitempty" default:"0"`
}
