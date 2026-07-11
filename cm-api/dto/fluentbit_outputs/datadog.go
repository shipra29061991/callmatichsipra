package fluentbitoutputs

type DatadogOutput struct {
	Match         string   `json:"match,omitempty"`
	MatchRegex    string   `json:"matchRegex,omitempty"`
	Alias         string   `json:"alias,omitempty"`
	APIKey        string   `json:"apiKey,omitempty"`
	Compress      bool     `json:"compress,omitempty" default:"false"`
	DDHostname    string   `json:"ddHostname,omitempty"`
	DDMessageKey  string   `json:"ddMessageKey,omitempty" default:"log"`
	DDService     string   `json:"ddService,omitempty"`
	DDSource      string   `json:"ddSource,omitempty"`
	DDTags        string   `json:"ddTags,omitempty"`
	Header        []string `json:"header,omitempty"`
	Host          string   `json:"host,omitempty" default:"http-intake.logs.datadoghq.com"`
	IncludeTagKey bool     `json:"includeTagKey,omitempty" default:"false"`
	JSONDateKey   string   `json:"jsonDateKey,omitempty" default:"timestamp"`
	Provider      string   `json:"provider,omitempty"`
	Proxy         string   `json:"proxy,omitempty"`
	TagKey        string   `json:"tagKey,omitempty" default:"tagkey"`
	TLS           bool     `json:"tls,omitempty" default:"false"`
	Workers       int      `json:"workers,omitempty" default:"0"`
}
