package fluentbitoutputs

type NewRelicOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	LicenseKey string `json:"licenseKey,omitempty"`
	Region     string `json:"region,omitempty"`
}
