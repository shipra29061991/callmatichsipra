package fluentbitoutputs

type KafkaProducerOutput struct {
	Match               string   `json:"match,omitempty"`
	MatchRegex          string   `json:"matchRegex,omitempty"`
	Alias               string   `json:"alias,omitempty"`
	AWSMSKIAM           bool     `json:"awsMskIam,omitempty" default:"false"`
	AWSMSKIAMClusterARN string   `json:"awsMskIamClusterArn,omitempty"`
	Brokers             []string `json:"brokers,omitempty"`
	ClientID            string   `json:"clientId,omitempty"`
	Format              string   `json:"format,omitempty" default:"json"`
	MessageKeyField     string   `json:"messageKeyField,omitempty"`
	RawLogKey           string   `json:"rawLogKey,omitempty"`
	SchemaID            string   `json:"schemaId,omitempty"`
	SchemaStr           string   `json:"schemaStr,omitempty"`
	Topic               string   `json:"topic,omitempty"`
	Topics              []string `json:"topics,omitempty" default:"fluent-bit"`
	Workers             int      `json:"workers,omitempty" default:"0"`
}
