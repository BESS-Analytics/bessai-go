package bessai

// CreditBalanceResponse is the credit balance for an organization.
type CreditBalanceResponse struct {
	CurrentBalance    float64 `json:"current_balance"`
	TotalCreditsAdded float64 `json:"total_credits_added"`
	TotalCreditsUsed  float64 `json:"total_credits_used"`
	OrganizationID    string  `json:"organization_id"`
}

// BalanceCheckResponse indicates whether balance is sufficient.
type BalanceCheckResponse struct {
	Sufficient bool    `json:"sufficient"`
	Balance    float64 `json:"balance"`
	Required   float64 `json:"required"`
	MinBalance float64 `json:"min_balance"`
	Shortfall  float64 `json:"shortfall"`
}

// CreditLedgerEntry is a single credit transaction.
type CreditLedgerEntry struct {
	ID              string                 `json:"id"`
	OrganizationID  string                 `json:"organization_id"`
	TransactionType string                 `json:"transaction_type"`
	AmountUSD       float64                `json:"amount_usd"`
	BalanceBefore   float64                `json:"balance_before"`
	BalanceAfter    float64                `json:"balance_after"`
	Description     string                 `json:"description,omitempty"`
	ReferenceID     string                 `json:"reference_id,omitempty"`
	ReferenceType   string                 `json:"reference_type,omitempty"`
	Metadata        map[string]interface{} `json:"metadata"`
	CreatedAt       string                 `json:"created_at"`
}

// TransactionListResponse wraps a paginated list of ledger entries.
type TransactionListResponse struct {
	Entries []CreditLedgerEntry `json:"entries"`
	Total   int                 `json:"total"`
	Limit   int                 `json:"limit"`
	Offset  int                 `json:"offset"`
}

// UsageEvent represents a single usage event.
type UsageEvent struct {
	ID             string  `json:"id"`
	OrganizationID string  `json:"organization_id"`
	EventType      string  `json:"event_type"`
	ReferenceID    string  `json:"reference_id"`
	ReferenceType  string  `json:"reference_type"`
	Provider       string  `json:"provider,omitempty"`
	Model          string  `json:"model,omitempty"`
	PriceUSD       float64 `json:"price_usd"`
	CreatedAt      string  `json:"created_at"`
}

// UsageListResponse wraps a paginated list of usage events.
type UsageListResponse struct {
	Events []UsageEvent `json:"events"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// UsageSummaryResponse is an aggregate usage summary.
type UsageSummaryResponse struct {
	OrganizationID string                 `json:"organization_id"`
	Period         map[string]string      `json:"period"`
	TotalEvents    int                    `json:"total_events"`
	TotalPriceUSD  float64                `json:"total_price_usd"`
	Breakdown      map[string]interface{} `json:"breakdown"`
}

// DailyUsageItem is usage for a single day.
type DailyUsageItem struct {
	Date          string  `json:"date"`
	EventCount    int     `json:"event_count"`
	TotalPriceUSD float64 `json:"total_price_usd"`
}

// CallUsageResponse is usage breakdown for a single call.
type CallUsageResponse struct {
	CallID        string       `json:"call_id"`
	Events        []UsageEvent `json:"events"`
	TotalPriceUSD float64      `json:"total_price_usd"`
}

// ServicePricingResponse contains pricing tables.
type ServicePricingResponse struct {
	VoiceCallPricing map[string]interface{} `json:"voice_call_pricing"`
	ServicePricing   map[string]interface{} `json:"service_pricing"`
	CreditConfig     map[string]interface{} `json:"credit_config"`
}

// PricingEstimateParams requests a cost estimate.
type PricingEstimateParams struct {
	AgentType        string `json:"agent_type,omitempty"`
	STTProvider      string `json:"stt_provider,omitempty"`
	STTModel         string `json:"stt_model,omitempty"`
	LLMProvider      string `json:"llm_provider,omitempty"`
	LLMModel         string `json:"llm_model,omitempty"`
	VoiceProvider    string `json:"voice_provider,omitempty"`
	RealtimeProvider string `json:"realtime_provider,omitempty"`
	RealtimeModel    string `json:"realtime_model,omitempty"`
}

// PricingEstimateResponse is the cost estimate result.
type PricingEstimateResponse struct {
	TotalPerMinute                float64            `json:"total_per_minute"`
	PricingType                   string             `json:"pricing_type"`
	Components                    map[string]float64 `json:"components"`
	PostCallAnalyticsPerExecution *float64           `json:"post_call_analytics_per_execution,omitempty"`
}
