package dto

type OutputEndpointUpsertRequest struct {
	Name    string         `json:"name" binding:"required"`
	Plugin  string         `json:"plugin" binding:"required"`
	Enabled *bool          `json:"enabled"`
	Config  map[string]any `json:"config"`
}

type OutputEndpointResponse struct {
	ID        uint           `json:"id"`
	Name      string         `json:"name"`
	Plugin    string         `json:"plugin"`
	Enabled   bool           `json:"enabled"`
	Config    map[string]any `json:"config,omitempty"`
	CreatedAt string         `json:"createdAt"`
	UpdatedAt string         `json:"updatedAt"`
}

type OutputEndpointFieldDescriptor struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	Type         string `json:"type"`
	DefaultValue any    `json:"defaultValue,omitempty"`
}

type OutputEndpointPluginDescriptor struct {
	Plugin      string                          `json:"plugin"`
	DisplayName string                          `json:"displayName"`
	Fields      []OutputEndpointFieldDescriptor `json:"fields"`
	Prefill     map[string]any                  `json:"prefill"`
}
