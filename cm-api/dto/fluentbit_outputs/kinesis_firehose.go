package fluentbitoutputs

type KinesisFirehoseOutput struct {
	Match             string `json:"match,omitempty"`
	MatchRegex        string `json:"matchRegex,omitempty"`
	Alias             string `json:"alias,omitempty"`
	AutoRetryRequests bool   `json:"autoRetryRequests,omitempty" default:"true"`
	Compression       string `json:"compression,omitempty"`
	DeliveryStream    string `json:"deliveryStream,omitempty"`
	Endpoint          string `json:"endpoint,omitempty"`
	ExternalID        string `json:"externalId,omitempty"`
	LogKey            string `json:"logKey,omitempty"`
	Profile           string `json:"profile,omitempty"`
	Region            string `json:"region,omitempty"`
	RoleARN           string `json:"roleArn,omitempty"`
	SimpleAggregation bool   `json:"simpleAggregation,omitempty" default:"false"`
	STSEndpoint       string `json:"stsEndpoint,omitempty"`
	TimeKey           string `json:"timeKey,omitempty"`
	TimeKeyFormat     string `json:"timeKeyFormat,omitempty"`
	Workers           int    `json:"workers,omitempty" default:"1"`
}
