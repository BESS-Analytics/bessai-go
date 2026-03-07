package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// BatchCallResource provides methods for managing batch calls.
type BatchCallResource struct {
	client *HTTPClient
}

// Create creates a new batch call campaign.
func (r *BatchCallResource) Create(ctx context.Context, params BatchCallCreateParams) (*BatchCallStatusResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/batch-calls", params)
	if err != nil {
		return nil, err
	}
	var out BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve gets a batch call by ID.
func (r *BatchCallResource) Retrieve(ctx context.Context, batchCallID string) (*BatchCallStatusResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/batch-calls/%s", batchCallID), nil)
	if err != nil {
		return nil, err
	}
	var out BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List retrieves batch calls with optional pagination and status filter.
func (r *BatchCallResource) List(ctx context.Context, skip, limit int, status string) ([]BatchCallResponse, error) {
	params := map[string]string{
		"skip":  intToStr(skip),
		"limit": intToStr(limit),
	}
	if status != "" {
		params["status"] = status
	}
	raw, err := r.client.Get(ctx, "/v1/batch-calls", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []BatchCallResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListActive retrieves active batch calls.
func (r *BatchCallResource) ListActive(ctx context.Context) ([]BatchCallStatusResponse, error) {
	raw, err := r.client.Get(ctx, "/v1/batch-calls/active", nil)
	if err != nil {
		return nil, err
	}
	var out []BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListItems retrieves items for a batch call.
func (r *BatchCallResource) ListItems(ctx context.Context, batchCallID string, status string, limit int) ([]BatchCallItemResponse, error) {
	params := map[string]string{
		"limit": intToStr(limit),
	}
	if status != "" {
		params["status"] = status
	}
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/batch-calls/%s/items", batchCallID), stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []BatchCallItemResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a batch call.
func (r *BatchCallResource) Delete(ctx context.Context, batchCallID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/batch-calls/%s", batchCallID))
	return err
}

// Start begins processing a batch call.
func (r *BatchCallResource) Start(ctx context.Context, batchCallID string) (*BatchCallStatusResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/batch-calls/%s/start", batchCallID), nil)
	if err != nil {
		return nil, err
	}
	var out BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Pause pauses a batch call.
func (r *BatchCallResource) Pause(ctx context.Context, batchCallID string) (*BatchCallStatusResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/batch-calls/%s/pause", batchCallID), nil)
	if err != nil {
		return nil, err
	}
	var out BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resume resumes a paused batch call.
func (r *BatchCallResource) Resume(ctx context.Context, batchCallID string) (*BatchCallStatusResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/batch-calls/%s/resume", batchCallID), nil)
	if err != nil {
		return nil, err
	}
	var out BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel cancels a batch call.
func (r *BatchCallResource) Cancel(ctx context.Context, batchCallID string) (*BatchCallStatusResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/batch-calls/%s/cancel", batchCallID), nil)
	if err != nil {
		return nil, err
	}
	var out BatchCallStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
