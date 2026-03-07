package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// CallResource provides methods for managing calls.
type CallResource struct {
	client *HTTPClient
}

// CreatePhoneCall initiates an outbound phone call.
func (r *CallResource) CreatePhoneCall(ctx context.Context, params PhoneCallCreateParams) (*CallResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/calls/phone", params)
	if err != nil {
		return nil, err
	}
	var out CallResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateWebCall initiates a web (browser) call.
func (r *CallResource) CreateWebCall(ctx context.Context, params WebCallCreateParams) (*CallResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/calls/web", params)
	if err != nil {
		return nil, err
	}
	var out CallResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTestCall initiates a test call.
func (r *CallResource) CreateTestCall(ctx context.Context, params TestCallCreateParams) (*CallResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/calls/test", params)
	if err != nil {
		return nil, err
	}
	var out CallResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve gets a single call by ID.
func (r *CallResource) Retrieve(ctx context.Context, callID string) (*CallResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/calls/%s", callID), nil)
	if err != nil {
		return nil, err
	}
	var out CallResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CallListParams holds optional filters for listing calls.
type CallListParams struct {
	Skip        int
	Limit       int
	AgentID     string
	Status      string
	CallType    string
	BatchCallID string
	FromDate    string
	ToDate      string
}

// List retrieves calls with optional filters.
func (r *CallResource) List(ctx context.Context, params CallListParams) ([]CallListItem, error) {
	qp := map[string]string{
		"skip":  intToStr(params.Skip),
		"limit": intToStr(params.Limit),
	}
	if params.AgentID != "" {
		qp["agent_id"] = params.AgentID
	}
	if params.Status != "" {
		qp["status"] = params.Status
	}
	if params.CallType != "" {
		qp["call_type"] = params.CallType
	}
	if params.BatchCallID != "" {
		qp["batch_call_id"] = params.BatchCallID
	}
	if params.FromDate != "" {
		qp["from_date"] = params.FromDate
	}
	if params.ToDate != "" {
		qp["to_date"] = params.ToDate
	}
	raw, err := r.client.Get(ctx, "/v1/calls", stripEmpty(qp))
	if err != nil {
		return nil, err
	}
	var out []CallListItem
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// End terminates an active call.
func (r *CallResource) End(ctx context.Context, callID string) (json.RawMessage, error) {
	return r.client.Post(ctx, fmt.Sprintf("/v1/calls/%s/end", callID), nil)
}

// Delete removes a call record.
func (r *CallResource) Delete(ctx context.Context, callID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/calls/%s", callID))
	return err
}

// GetRecording downloads the call recording audio file as raw bytes.
func (r *CallResource) GetRecording(ctx context.Context, callID string) ([]byte, error) {
	return r.client.GetBytes(ctx, fmt.Sprintf("/v1/calls/%s/recording", callID), nil)
}
