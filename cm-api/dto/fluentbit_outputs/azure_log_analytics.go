package fluentbitoutputs

type AzureLogAnalyticsOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	CustomerID string `json:"customerId,omitempty"`
	SharedKey  string `json:"sharedKey,omitempty"`
	LogType    string `json:"logType,omitempty"`
	TimeKey    string `json:"timeKey,omitempty"`
}
