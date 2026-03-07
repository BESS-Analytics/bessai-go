package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// BillingResource provides methods for billing and usage.
type BillingResource struct {
	client *HTTPClient
}

// GetBalance retrieves the credit balance.
func (r *BillingResource) GetBalance(ctx context.Context) (*CreditBalanceResponse, error) {
	raw, err := r.client.Get(ctx, "/v1/billing/balance", nil)
	if err != nil {
		return nil, err
	}
	var out CreditBalanceResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CheckBalance checks if balance is sufficient.
func (r *BillingResource) CheckBalance(ctx context.Context, required float64) (*BalanceCheckResponse, error) {
	params := map[string]string{
		"required": fmt.Sprintf("%f", required),
	}
	raw, err := r.client.Get(ctx, "/v1/billing/balance/check", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out BalanceCheckResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListTransactions retrieves credit transactions.
func (r *BillingResource) ListTransactions(ctx context.Context, transactionType string, limit, offset int) (*TransactionListResponse, error) {
	params := map[string]string{
		"limit":  intToStr(limit),
		"offset": intToStr(offset),
	}
	if transactionType != "" {
		params["transaction_type"] = transactionType
	}
	raw, err := r.client.Get(ctx, "/v1/billing/transactions", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out TransactionListResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UsageListParams holds optional filters for listing usage events.
type UsageListParams struct {
	EventType   string
	ReferenceID string
	StartDate   string
	EndDate     string
	Limit       int
	Offset      int
}

// ListUsage retrieves usage events.
func (r *BillingResource) ListUsage(ctx context.Context, params UsageListParams) (*UsageListResponse, error) {
	qp := map[string]string{
		"limit":  intToStr(params.Limit),
		"offset": intToStr(params.Offset),
	}
	if params.EventType != "" {
		qp["event_type"] = params.EventType
	}
	if params.ReferenceID != "" {
		qp["reference_id"] = params.ReferenceID
	}
	if params.StartDate != "" {
		qp["start_date"] = params.StartDate
	}
	if params.EndDate != "" {
		qp["end_date"] = params.EndDate
	}
	raw, err := r.client.Get(ctx, "/v1/billing/usage", stripEmpty(qp))
	if err != nil {
		return nil, err
	}
	var out UsageListResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUsageSummary retrieves aggregate usage summary.
func (r *BillingResource) GetUsageSummary(ctx context.Context, startDate, endDate string) (*UsageSummaryResponse, error) {
	params := map[string]string{}
	if startDate != "" {
		params["start_date"] = startDate
	}
	if endDate != "" {
		params["end_date"] = endDate
	}
	raw, err := r.client.Get(ctx, "/v1/billing/usage/summary", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out UsageSummaryResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDailyUsage retrieves daily usage breakdown.
func (r *BillingResource) GetDailyUsage(ctx context.Context, days int) ([]DailyUsageItem, error) {
	params := map[string]string{
		"days": intToStr(days),
	}
	raw, err := r.client.Get(ctx, "/v1/billing/usage/daily", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []DailyUsageItem
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCallUsage retrieves usage breakdown for a single call.
func (r *BillingResource) GetCallUsage(ctx context.Context, callID string) (*CallUsageResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/billing/usage/call/%s", callID), nil)
	if err != nil {
		return nil, err
	}
	var out CallUsageResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPricing retrieves the pricing tables.
func (r *BillingResource) GetPricing(ctx context.Context) (*ServicePricingResponse, error) {
	raw, err := r.client.Get(ctx, "/v1/billing/pricing", nil)
	if err != nil {
		return nil, err
	}
	var out ServicePricingResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EstimatePricing estimates call cost for given providers/models.
func (r *BillingResource) EstimatePricing(ctx context.Context, params PricingEstimateParams) (*PricingEstimateResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/billing/pricing/estimate", params)
	if err != nil {
		return nil, err
	}
	var out PricingEstimateResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
