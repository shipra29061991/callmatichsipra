package fluentbitoutputs

type CloudWatchOutput struct {
	Match                        string `json:"match,omitempty"`
	MatchRegex                   string `json:"matchRegex,omitempty"`
	Alias                        string `json:"alias,omitempty"`
	AddEntity                    bool   `json:"addEntity,omitempty" default:"false"`
	AutoCreateGroup              bool   `json:"autoCreateGroup,omitempty" default:"false"`
	AutoRetryRequests            bool   `json:"autoRetryRequests,omitempty" default:"true"`
	Endpoint                     string `json:"endpoint,omitempty"`
	ExternalID                   string `json:"externalId,omitempty"`
	ExtraUserAgent               string `json:"extraUserAgent,omitempty"`
	LogFormat                    string `json:"logFormat,omitempty"`
	LogGroupClass                string `json:"logGroupClass,omitempty" default:"STANDARD"`
	LogGroupName                 string `json:"logGroupName,omitempty"`
	LogGroupTemplate             string `json:"logGroupTemplate,omitempty"`
	LogKey                       string `json:"logKey,omitempty"`
	LogLevel                     string `json:"logLevel,omitempty" default:"info"`
	LogRetentionDays             int    `json:"logRetentionDays,omitempty" default:"0"`
	LogStreamName                string `json:"logStreamName,omitempty"`
	LogStreamPrefix              string `json:"logStreamPrefix,omitempty"`
	LogStreamTemplate            string `json:"logStreamTemplate,omitempty"`
	LogSuppressInterval          string `json:"logSuppressInterval,omitempty" default:"0"`
	MetricDimensions             string `json:"metricDimensions,omitempty"`
	MetricNamespace              string `json:"metricNamespace,omitempty"`
	Profile                      string `json:"profile,omitempty"`
	Region                       string `json:"region,omitempty"`
	RetryLimit                   string `json:"retryLimit,omitempty" default:"1"`
	RoleARN                      string `json:"roleArn,omitempty"`
	STSEndpoint                  string `json:"stsEndpoint,omitempty"`
	TLSWindowsCertStoreName      string `json:"tlsWindowsCertstoreName,omitempty"`
	TLSWindowsUseEnterpriseStore bool   `json:"tlsWindowsUseEnterpriseStore,omitempty"`
	Workers                      int    `json:"workers,omitempty" default:"1"`
}
