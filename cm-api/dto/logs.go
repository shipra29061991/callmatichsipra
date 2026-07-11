package dto

import "time"

type LogMessage struct {
	Pod       string `json:"pod"`
	Container string `json:"container,omitempty"`
	Message   string `json:"message"`
	Timestamp string `json:"time,omitempty"`
}

type LogsResponse struct {
	Logs     []LogMessage `json:"logs"`
	ScrollID string       `json:"scrollId,omitempty"`
}

type LogSearchParams struct {
	Labels    map[string][]string // label -> values
	StartTime *time.Time
	EndTime   *time.Time
	Message   string
	From      int
	Size      int
	ServiceId int
	Direction string
}

type LabelSearchParams struct {
	Label          string
	Size           int
	SelectedLabels map[string][]string
}

type ESQuery struct {
	Query ESQueryWrapper `json:"query"`
	Sort  []ESSort       `json:"sort,omitempty"`
	From  int32          `json:"from,omitempty"`
	Size  int32          `json:"size,omitempty"`
}

type ESQueryWrapper struct {
	Bool ESBoolQuery `json:"bool"`
}

type ESBoolQuery struct {
	Must   []MatchQuery `json:"must,omitempty"`
	Filter []any        `json:"filter,omitempty"`
}

type MatchQuery struct {
	Match map[string]string `json:"match"`
}

type TermsQuery struct {
	Terms map[string][]string `json:"terms"`
}

type RangeQuery struct {
	Range map[string]RangeCondition `json:"range"`
}

type RangeCondition struct {
	Gte string `json:"gt,omitempty"`
	Lte string `json:"lte,omitempty"`
}

type ESSort struct {
	Timestamp SortOrder `json:"@timestamp"`
}

type SortOrder struct {
	Order string `json:"order"`
}
