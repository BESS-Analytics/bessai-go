package bessai

// LatencyPercentiles holds latency values at different percentiles.
type LatencyPercentiles struct {
	P50 *float64 `json:"p50,omitempty"`
	P90 *float64 `json:"p90,omitempty"`
	P95 *float64 `json:"p95,omitempty"`
	P99 *float64 `json:"p99,omitempty"`
}

// LatencyMetrics holds latency data by component.
type LatencyMetrics struct {
	E2E *LatencyPercentiles `json:"e2e,omitempty"`
	STT *LatencyPercentiles `json:"stt,omitempty"`
	LLM *LatencyPercentiles `json:"llm,omitempty"`
	TTS *LatencyPercentiles `json:"tts,omitempty"`
}

// AnalyticsSummary is the aggregate analytics response.
type AnalyticsSummary struct {
	TotalCalls             int     `json:"total_calls"`
	CompletedCalls         int     `json:"completed_calls"`
	FailedCalls            int     `json:"failed_calls"`
	TotalDurationSeconds   float64 `json:"total_duration_seconds"`
	AverageDurationSeconds float64 `json:"average_duration_seconds"`
	SuccessRate            float64 `json:"success_rate"`
	FromDate               string  `json:"from_date,omitempty"`
	ToDate                 string  `json:"to_date,omitempty"`
}

// CallsByDay represents call count for a single day.
type CallsByDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
