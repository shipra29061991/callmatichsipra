package fluentbitoutputs

type PrometheusRemoteWriteOutput struct {
	Match              string   `json:"match,omitempty"`
	MatchRegex         string   `json:"matchRegex,omitempty"`
	Alias              string   `json:"alias,omitempty"`
	AddLabel           []string `json:"addLabel,omitempty"`
	AWSAuth            bool     `json:"awsAuth,omitempty" default:"false"`
	AWSExternalID      string   `json:"awsExternalId,omitempty"`
	AWSProfile         string   `json:"awsProfile,omitempty"`
	AWSRegion          string   `json:"awsRegion,omitempty"`
	AWSRoleARN         string   `json:"awsRoleArn,omitempty"`
	AWSService         string   `json:"awsService,omitempty"`
	Header             []string `json:"header,omitempty"`
	Host               string   `json:"host,omitempty"`
	LogResponsePayload bool     `json:"logResponsePayload,omitempty" default:"false"`
	HTTPUser           string   `json:"httpUser,omitempty"`
	HTTPPassword       string   `json:"httpPassword,omitempty"`
	Port               string   `json:"port,omitempty"`
	URI                string   `json:"uri,omitempty"`
	TLS                bool     `json:"tls,omitempty" default:"false"`
	TLSVerify          bool     `json:"tlsVerify,omitempty" default:"true"`
	Workers            int      `json:"workers,omitempty" default:"0"`
}
