package fluentbitoutputs

type HTTPOutput struct {
	Match                    string `json:"match,omitempty"`
	MatchRegex               string `json:"matchRegex,omitempty"`
	Alias                    string `json:"alias,omitempty"`
	Host                     string `json:"host,omitempty" default:"127.0.0.1"`
	Port                     string `json:"port,omitempty" default:"80"`
	URI                      string `json:"uri,omitempty" default:"/"`
	AllowDuplicatedHeaders   bool   `json:"allowDuplicatedHeaders,omitempty" default:"true"`
	AWSAuth                  bool   `json:"awsAuth,omitempty" default:"false"`
	Compress                 string `json:"compress,omitempty" default:""`
	Format                   string `json:"format,omitempty" default:"json"`
	HTTPMethod               string `json:"httpMethod,omitempty" default:"POST"`
	HTTPUser                 string `json:"httpUser,omitempty" default:""`
	HTTPPassword             string `json:"httpPassword,omitempty" default:""`
	BearerToken              string `json:"bearerToken,omitempty" default:""`
	JSONDateKey              string `json:"jsonDateKey,omitempty" default:"date"`
	JSONDateFormat           string `json:"jsonDateFormat,omitempty" default:""`
	LogResponsePayload       bool   `json:"logResponsePayload,omitempty" default:"true"`
	ReadIdleTimeout          string `json:"readIdleTimeout,omitempty" default:"0s"`
	ResponseTimeout          string `json:"responseTimeout,omitempty" default:"60s"`
	OAuth2Enable             bool   `json:"oauth2Enable,omitempty" default:"false"`
	OAuth2AuthMethod         string `json:"oauth2AuthMethod,omitempty" default:"basic"`
	OAuth2JWTHeader          string `json:"oauth2JwtHeader,omitempty" default:"kid"`
	OAuth2JWTTTLSeconds      int    `json:"oauth2JwtTtlSeconds,omitempty" default:"300"`
	OAuth2RefreshSkewSeconds int    `json:"oauth2RefreshSkewSeconds,omitempty" default:"60"`
	Workers                  int    `json:"workers,omitempty" default:"0"`
}
