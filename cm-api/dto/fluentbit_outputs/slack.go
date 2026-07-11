package fluentbitoutputs

type SlackOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	WebhookURL string `json:"webhookUrl,omitempty"`
	Workers    int    `json:"workers,omitempty" default:"0"`
}
