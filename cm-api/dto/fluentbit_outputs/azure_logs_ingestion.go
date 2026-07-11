package fluentbitoutputs

type AzureLogsIngestionOutput struct {
	Match          string `json:"match,omitempty"`
	MatchRegex     string `json:"matchRegex,omitempty"`
	Alias          string `json:"alias,omitempty"`
	DCE            string `json:"dce,omitempty"`
	DCRImmutableID string `json:"dcrImmutableId,omitempty"`
	LogType        string `json:"logType,omitempty"`
}
