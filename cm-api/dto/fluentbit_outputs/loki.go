package fluentbitoutputs

type LokiOutput struct {
	Match                     string            `json:"match,omitempty"`
	MatchRegex                string            `json:"matchRegex,omitempty"`
	Alias                     string            `json:"alias,omitempty"`
	Host                      string            `json:"host,omitempty" default:"127.0.0.1"`
	Port                      string            `json:"port,omitempty" default:"3100"`
	URI                       string            `json:"uri,omitempty" default:"/loki/api/v1/push"`
	TLS                       bool              `json:"tls,omitempty" default:"false"`
	HTTPUser                  string            `json:"httpUser,omitempty" default:""`
	HTTPPassword              string            `json:"httpPassword,omitempty" default:""`
	BearerToken               string            `json:"bearerToken,omitempty" default:""`
	TenantID                  string            `json:"tenantId,omitempty" default:""`
	Labels                    map[string]string `json:"labels,omitempty" default:"job=fluent-bit"`
	LabelKeys                 []string          `json:"labelKeys,omitempty" default:""`
	LabelMapPath              string            `json:"labelMapPath,omitempty" default:""`
	StructuredMetadata        map[string]string `json:"structuredMetadata,omitempty" default:""`
	StructuredMetadataMapKeys []string          `json:"structuredMetadataMapKeys,omitempty" default:""`
	RemoveKeys                []string          `json:"removeKeys,omitempty" default:""`
	DropSingleKey             string            `json:"dropSingleKey,omitempty" default:""`
	LineFormat                string            `json:"lineFormat,omitempty" default:"json"`
	AutoKubernetesLabels      bool              `json:"autoKubernetesLabels,omitempty" default:"false"`
	BufferSize                string            `json:"bufferSize,omitempty" default:"512KB"`
	Compress                  string            `json:"compress,omitempty" default:""`
	Workers                   int               `json:"workers,omitempty" default:"0"`
}
