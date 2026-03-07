package bessai

// BatchCallContact is a single contact in a batch call.
type BatchCallContact struct {
	PhoneNumber      string                 `json:"phone_number"`
	DynamicVariables map[string]interface{} `json:"dynamic_variables,omitempty"`
}

// BatchCallCreateParams creates a batch call campaign.
type BatchCallCreateParams struct {
	AgentID            string             `json:"agent_id"`
	FromNumber         string             `json:"from_number"`
	Contacts           []BatchCallContact `json:"contacts"`
	MaxConcurrentCalls *int               `json:"max_concurrent_calls,omitempty"`
	RetryAttempts      *int               `json:"retry_attempts,omitempty"`
	Name               string             `json:"name,omitempty"`
}

// BatchCallResponse is the API response for a batch call.
type BatchCallResponse struct {
	BatchCallID    string   `json:"batch_call_id"`
	Name           string   `json:"name"`
	AgentID        string   `json:"agent_id"`
	FromNumber     string   `json:"from_number"`
	TotalCount     int      `json:"total_count"`
	CompletedCount int      `json:"completed_count"`
	FailedCount    int      `json:"failed_count"`
	MaxConcurrent  int      `json:"max_concurrent"`
	RetryAttempts  int      `json:"retry_attempts"`
	Status         string   `json:"status"`
	ProgressPercent float64 `json:"progress_percent"`
	StartedAt      string   `json:"started_at,omitempty"`
	CompletedAt    string   `json:"completed_at,omitempty"`
	CreatedAt      string   `json:"created_at,omitempty"`
}

// BatchCallStatusResponse provides detailed batch call status.
type BatchCallStatusResponse struct {
	BatchCallID     string         `json:"batch_call_id"`
	Name            string         `json:"name,omitempty"`
	Status          string         `json:"status"`
	Total           int            `json:"total"`
	Pending         int            `json:"pending"`
	Active          int            `json:"active"`
	Completed       int            `json:"completed"`
	Failed          int            `json:"failed"`
	Processed       int            `json:"processed"`
	Counts          map[string]int `json:"counts"`
	ProgressPercent float64        `json:"progress_percent"`
	StartedAt       string         `json:"started_at,omitempty"`
	CompletedAt     string         `json:"completed_at,omitempty"`
}

// BatchCallItemResponse represents a single item in a batch call.
type BatchCallItemResponse struct {
	ItemID       string `json:"item_id"`
	PhoneNumber  string `json:"phone_number"`
	Status       string `json:"status"`
	AttemptCount int    `json:"attempt_count"`
	CallID       string `json:"call_id,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
	StartedAt    string `json:"started_at,omitempty"`
	CompletedAt  string `json:"completed_at,omitempty"`
}
