package fluentbitoutputs

type PostgreSQLOutput struct {
	Match             string `json:"match,omitempty"`
	MatchRegex        string `json:"matchRegex,omitempty"`
	Alias             string `json:"alias,omitempty"`
	Async             bool   `json:"async,omitempty" default:"false"`
	CockroachDB       bool   `json:"cockroachdb,omitempty" default:"false"`
	ConnectionOptions string `json:"connectionOptions,omitempty"`
	Database          string `json:"database,omitempty" default:"fluentbit"`
	Host              string `json:"host,omitempty"`
	Port              string `json:"port,omitempty"`
	TimestampKey      string `json:"timestampKey,omitempty"`
	User              string `json:"user,omitempty"`
	Password          string `json:"password,omitempty"`
	Table             string `json:"table,omitempty"`
}
