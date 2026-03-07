package bessai

// PaginatedResponse wraps a list of items with pagination metadata.
type PaginatedResponse[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Skip  int `json:"skip"`
	Limit int `json:"limit"`
}

// ErrorResponse represents an API error body.
type ErrorResponse struct {
	Detail     string `json:"detail"`
	StatusCode int    `json:"status_code,omitempty"`
}
