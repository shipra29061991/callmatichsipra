package fluentbitoutputs

type AzureDataExplorerOutput struct {
	Match        string `json:"match,omitempty"`
	MatchRegex   string `json:"matchRegex,omitempty"`
	Alias        string `json:"alias,omitempty"`
	ClusterURI   string `json:"clusterUri,omitempty"`
	Database     string `json:"database,omitempty"`
	Table        string `json:"table,omitempty"`
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	TenantID     string `json:"tenantId,omitempty"`
}
