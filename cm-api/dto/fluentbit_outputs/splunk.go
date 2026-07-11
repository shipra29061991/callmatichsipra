package fluentbitoutputs

type SplunkOutput struct {
	Match               string `json:"match,omitempty"`
	MatchRegex          string `json:"matchRegex,omitempty"`
	Alias               string `json:"alias,omitempty"`
	Channel             string `json:"channel,omitempty"`
	Compress            string `json:"compress,omitempty"`
	Host                string `json:"host,omitempty" default:"127.0.0.1"`
	HTTPBufferSize      string `json:"httpBufferSize,omitempty"`
	HTTPDebugBadRequest bool   `json:"httpDebugBadRequest,omitempty" default:"false"`
	HTTPPasswd          string `json:"httpPasswd,omitempty"`
	HTTPUser            string `json:"httpUser,omitempty"`
	Port                string `json:"port,omitempty" default:"8088"`
	Token               string `json:"token,omitempty"`
	SendRaw             bool   `json:"sendRaw,omitempty" default:"false"`
	Index               string `json:"index,omitempty"`
	Source              string `json:"source,omitempty"`
	SourceType          string `json:"sourceType,omitempty"`
	TLS                 bool   `json:"tls,omitempty" default:"false"`
	TLSVerify           bool   `json:"tlsVerify,omitempty" default:"true"`
	Workers             int    `json:"workers,omitempty" default:"2"`
}
