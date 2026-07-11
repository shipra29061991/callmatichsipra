package fluentbitoutputs

type TreasureDataOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	APIKey     string `json:"apiKey,omitempty"`
	Database   string `json:"database,omitempty"`
	Tag        string `json:"tag,omitempty"`
}
