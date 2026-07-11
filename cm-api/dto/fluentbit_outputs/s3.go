package fluentbitoutputs

type S3Output struct {
	Match          string `json:"match,omitempty"`
	MatchRegex     string `json:"matchRegex,omitempty"`
	Alias          string `json:"alias,omitempty"`
	Bucket         string `json:"bucket,omitempty"`
	Region         string `json:"region,omitempty"`
	Endpoint       string `json:"endpoint,omitempty"`
	StoreDir       string `json:"storeDir,omitempty"`
	TotalFileSize  string `json:"totalFileSize,omitempty" default:"50M"`
	UsePutObject   bool   `json:"usePutObject,omitempty" default:"false"`
	Compression    string `json:"compression,omitempty" default:"gzip"`
	S3KeyFormat    string `json:"s3KeyFormat,omitempty"`
	StaticFilePath bool   `json:"staticFilePath,omitempty" default:"true"`
	UploadTimeout  string `json:"uploadTimeout,omitempty"`
	Workers        int    `json:"workers,omitempty" default:"0"`
}
