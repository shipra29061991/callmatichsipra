package fluentbitoutputs

type GoogleChronicleOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	CustomerID string `json:"customerId,omitempty"`
}
