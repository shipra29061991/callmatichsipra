package fluentbitoutputs

type GoogleCloudBigQueryOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	ProjectID  string `json:"projectId,omitempty"`
	DatasetID  string `json:"datasetId,omitempty"`
	TableID    string `json:"tableId,omitempty"`
}
