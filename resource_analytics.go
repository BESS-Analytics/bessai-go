package bessai

import (
	"context"
	"encoding/json"
)

// AnalyticsResource provides methods for retrieving analytics.
type AnalyticsResource struct {
	client *HTTPClient
}

// GetSummary retrieves aggregate call analytics.
func (r *AnalyticsResource) GetSummary(ctx context.Context, fromDate, toDate, agentID string) (*AnalyticsSummary, error) {
	params := map[string]string{}
	if fromDate != "" {
		params["from_date"] = fromDate
	}
	if toDate != "" {
		params["to_date"] = toDate
	}
	if agentID != "" {
		params["agent_id"] = agentID
	}
	raw, err := r.client.Get(ctx, "/v1/analytics/summary", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out AnalyticsSummary
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLatency retrieves latency metrics.
func (r *AnalyticsResource) GetLatency(ctx context.Context, fromDate, toDate, agentID string) (*LatencyMetrics, error) {
	params := map[string]string{}
	if fromDate != "" {
		params["from_date"] = fromDate
	}
	if toDate != "" {
		params["to_date"] = toDate
	}
	if agentID != "" {
		params["agent_id"] = agentID
	}
	raw, err := r.client.Get(ctx, "/v1/analytics/latency", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out LatencyMetrics
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCallsByDay retrieves daily call counts.
func (r *AnalyticsResource) GetCallsByDay(ctx context.Context, days int, agentID string) ([]CallsByDay, error) {
	params := map[string]string{
		"days": intToStr(days),
	}
	if agentID != "" {
		params["agent_id"] = agentID
	}
	raw, err := r.client.Get(ctx, "/v1/analytics/calls-by-day", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []CallsByDay
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
