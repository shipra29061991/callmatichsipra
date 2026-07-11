package fluentbitoutputs

type PlotOutput struct {
	Match      string `json:"match,omitempty"`
	MatchRegex string `json:"matchRegex,omitempty"`
	Alias      string `json:"alias,omitempty"`
	Title      string `json:"title,omitempty"`
}
