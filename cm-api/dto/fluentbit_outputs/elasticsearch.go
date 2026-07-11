package fluentbitoutputs

type ElasticsearchOutput struct {
	Match            string `json:"match,omitempty"`
	MatchRegex       string `json:"matchRegex,omitempty"`
	Alias            string `json:"alias,omitempty"`
	Host             string `json:"host,omitempty" default:"127.0.0.1"`
	Port             string `json:"port,omitempty" default:"9200"`
	Index            string `json:"index,omitempty"`
	Type             string `json:"type,omitempty"`
	TLS              bool   `json:"tls,omitempty" default:"false"`
	TLSVerify        bool   `json:"tlsVerify,omitempty" default:"true"`
	AWSAuth          bool   `json:"awsAuth,omitempty" default:"false"`
	AWSRegion        string `json:"awsRegion,omitempty"`
	CloudID          string `json:"cloudId,omitempty"`
	CloudAuth        string `json:"cloudAuth,omitempty"`
	HTTPUser         string `json:"httpUser,omitempty"`
	HTTPPassword     string `json:"httpPassword,omitempty"`
	APIKey           string `json:"apiKey,omitempty"`
	LogstashFormat   bool   `json:"logstashFormat,omitempty"`
	GenerateID       bool   `json:"generateId,omitempty" default:"false"`
	SuppressTypeName bool   `json:"suppressTypeName,omitempty" default:"true"`
}
