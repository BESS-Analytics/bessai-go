package bessai

// WorkflowExecutionSummary is a compact execution summary returned with calls.
type WorkflowExecutionSummary struct {
	ID              string `json:"id"`
	WorkflowID      string `json:"workflow_id"`
	WorkflowName    string `json:"workflow_name,omitempty"`
	Status          string `json:"status"`
	TriggerType     string `json:"trigger_type"`
	TriggerSource   string `json:"trigger_source,omitempty"`
	ExecutionTimeMs *int   `json:"execution_time_ms,omitempty"`
	ErrorMessage    string `json:"error_message,omitempty"`
	StartedAt       string `json:"started_at,omitempty"`
	CompletedAt     string `json:"completed_at,omitempty"`
}

// CallResponse is the full API response for a call.
type CallResponse struct {
	CallID             string                          `json:"call_id"`
	CallType           string                          `json:"call_type"`
	Status             string                          `json:"status"`
	AgentID            string                          `json:"agent_id"`
	FromNumber         string                          `json:"from_number,omitempty"`
	ToNumber           string                          `json:"to_number,omitempty"`
	AccessToken        string                          `json:"access_token,omitempty"`
	RoomName           string                          `json:"room_name,omitempty"`
	RoomURL            string                          `json:"room_url,omitempty"`
	StartTime          string                          `json:"start_time,omitempty"`
	EndTime            string                          `json:"end_time,omitempty"`
	DurationSeconds    *float64                        `json:"duration_seconds,omitempty"`
	Transcript         []map[string]interface{}         `json:"transcript,omitempty"`
	RecordingURL       string                          `json:"recording_url,omitempty"`
	CallAnalysis       map[string]interface{}           `json:"call_analysis,omitempty"`
	CallSummary        map[string]interface{}           `json:"call_summary,omitempty"`
	CallSentiment      map[string]interface{}           `json:"call_sentiment,omitempty"`
	CallCost           map[string]interface{}           `json:"call_cost,omitempty"`
	LatencyMetrics     map[string]interface{}           `json:"latency_metrics,omitempty"`
	ProcessingStatus   string                          `json:"processing_status,omitempty"`
	WorkflowExecutions []WorkflowExecutionSummary       `json:"workflow_executions,omitempty"`
	CreatedAt          string                          `json:"created_at"`
}

// CallListItem is a compact call record for list responses.
type CallListItem struct {
	CallID          string   `json:"call_id"`
	CallType        string   `json:"call_type"`
	Status          string   `json:"status"`
	AgentID         string   `json:"agent_id,omitempty"`
	AgentName       string   `json:"agent_name,omitempty"`
	FromNumber      string   `json:"from_number,omitempty"`
	ToNumber        string   `json:"to_number,omitempty"`
	DurationSeconds *float64 `json:"duration_seconds,omitempty"`
	StartTime       string   `json:"start_time,omitempty"`
	CreatedAt       string   `json:"created_at"`
}

// PhoneCallCreateParams creates an outbound phone call.
type PhoneCallCreateParams struct {
	AgentID          string                 `json:"agent_id"`
	FromNumber       string                 `json:"from_number"`
	ToNumber         string                 `json:"to_number"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	DynamicVariables map[string]string      `json:"dynamic_variables,omitempty"`
	BatchCallID      string                 `json:"batch_call_id,omitempty"`
}

// WebCallCreateParams creates a web (browser) call.
type WebCallCreateParams struct {
	AgentID          string                 `json:"agent_id"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
	DynamicVariables map[string]string      `json:"dynamic_variables,omitempty"`
}

// TestCallCreateParams creates a test call.
type TestCallCreateParams struct {
	AgentID          string                 `json:"agent_id"`
	TempConfig       map[string]interface{} `json:"temp_config,omitempty"`
	DynamicVariables map[string]string      `json:"dynamic_variables,omitempty"`
}
