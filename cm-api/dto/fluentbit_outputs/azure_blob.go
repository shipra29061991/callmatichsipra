package fluentbitoutputs

type AzureBlobOutput struct {
	Match         string `json:"match,omitempty"`
	MatchRegex    string `json:"matchRegex,omitempty"`
	Alias         string `json:"alias,omitempty"`
	AccountName   string `json:"accountName,omitempty"`
	AccountKey    string `json:"accountKey,omitempty"`
	ContainerName string `json:"containerName,omitempty"`
	Path          string `json:"path,omitempty"`
	BlobType      string `json:"blobType,omitempty"`
}
