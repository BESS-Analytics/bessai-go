package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// PhoneNumberResource provides methods for managing phone numbers.
type PhoneNumberResource struct {
	client *HTTPClient
}

// Create registers a new phone number.
func (r *PhoneNumberResource) Create(ctx context.Context, params PhoneNumberCreateParams) (*PhoneNumberResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/phone-numbers", params)
	if err != nil {
		return nil, err
	}
	var out PhoneNumberResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve gets a phone number with full SIP details.
func (r *PhoneNumberResource) Retrieve(ctx context.Context, phoneNumberID string) (*PhoneNumberDetailResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/phone-numbers/%s", phoneNumberID), nil)
	if err != nil {
		return nil, err
	}
	var out PhoneNumberDetailResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List retrieves phone numbers with pagination.
func (r *PhoneNumberResource) List(ctx context.Context, skip, limit int) ([]PhoneNumberResponse, error) {
	params := map[string]string{
		"skip":  intToStr(skip),
		"limit": intToStr(limit),
	}
	raw, err := r.client.Get(ctx, "/v1/phone-numbers", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []PhoneNumberResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update patches a phone number.
func (r *PhoneNumberResource) Update(ctx context.Context, phoneNumberID string, params PhoneNumberUpdateParams) (*PhoneNumberResponse, error) {
	raw, err := r.client.Patch(ctx, fmt.Sprintf("/v1/phone-numbers/%s", phoneNumberID), params)
	if err != nil {
		return nil, err
	}
	var out PhoneNumberResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a phone number.
func (r *PhoneNumberResource) Delete(ctx context.Context, phoneNumberID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/phone-numbers/%s", phoneNumberID))
	return err
}

// UpdateAgents updates inbound/outbound agents on a phone number.
func (r *PhoneNumberResource) UpdateAgents(ctx context.Context, phoneNumberID string, params PhoneNumberAgentUpdateParams) (*PhoneNumberResponse, error) {
	raw, err := r.client.Put(ctx, fmt.Sprintf("/v1/phone-numbers/%s/agents", phoneNumberID), params)
	if err != nil {
		return nil, err
	}
	var out PhoneNumberResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateSIPConnection creates a SIP connection for a phone number.
func (r *PhoneNumberResource) CreateSIPConnection(ctx context.Context, phoneNumberID string, params SIPConnectionCreateParams) (*SIPConnectionResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/phone-numbers/%s/sip-connections", phoneNumberID), params)
	if err != nil {
		return nil, err
	}
	var out SIPConnectionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSIPConnections lists SIP connections for a phone number.
func (r *PhoneNumberResource) ListSIPConnections(ctx context.Context, phoneNumberID string) ([]SIPConnectionResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/phone-numbers/%s/sip-connections", phoneNumberID), nil)
	if err != nil {
		return nil, err
	}
	var out []SIPConnectionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// RetrieveSIPConnection gets a single SIP connection.
func (r *PhoneNumberResource) RetrieveSIPConnection(ctx context.Context, phoneNumberID, connectionID string) (*SIPConnectionResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/phone-numbers/%s/sip-connections/%s", phoneNumberID, connectionID), nil)
	if err != nil {
		return nil, err
	}
	var out SIPConnectionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateSIPConnection patches a SIP connection.
func (r *PhoneNumberResource) UpdateSIPConnection(ctx context.Context, phoneNumberID, connectionID string, params SIPConnectionUpdateParams) (*SIPConnectionResponse, error) {
	raw, err := r.client.Patch(ctx, fmt.Sprintf("/v1/phone-numbers/%s/sip-connections/%s", phoneNumberID, connectionID), params)
	if err != nil {
		return nil, err
	}
	var out SIPConnectionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSIPConnection removes a SIP connection.
func (r *PhoneNumberResource) DeleteSIPConnection(ctx context.Context, phoneNumberID, connectionID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/phone-numbers/%s/sip-connections/%s", phoneNumberID, connectionID))
	return err
}

// SyncSIPConnection syncs a SIP connection with LiveKit.
func (r *PhoneNumberResource) SyncSIPConnection(ctx context.Context, phoneNumberID, connectionID string) (*SIPConnectionResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/phone-numbers/%s/sip-connections/%s/sync", phoneNumberID, connectionID), nil)
	if err != nil {
		return nil, err
	}
	var out SIPConnectionResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
