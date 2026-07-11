package fluentbitoutputs

type DynatraceOutput struct {
	Match                  string   `json:"match,omitempty"`
	MatchRegex             string   `json:"matchRegex,omitempty"`
	Alias                  string   `json:"alias,omitempty"`
	AllowDuplicatedHeaders bool     `json:"allowDuplicatedHeaders,omitempty" default:"false"`
	Format                 string   `json:"format,omitempty" default:"json"`
	Header                 []string `json:"header,omitempty"`
	Host                   string   `json:"host,omitempty"`
	APIToken               string   `json:"apiToken,omitempty"`
	JSONDateFormat         string   `json:"jsonDateFormat,omitempty" default:"iso8601"`
	JSONDateKey            string   `json:"jsonDateKey,omitempty" default:"timestamp"`
	Port                   string   `json:"port,omitempty" default:"443"`
	TLS                    bool     `json:"tls,omitempty" default:"true"`
	TLSVerify              bool     `json:"tlsVerify,omitempty" default:"true"`
	URI                    string   `json:"uri,omitempty" default:"/api/v2/logs/ingest"`
}
