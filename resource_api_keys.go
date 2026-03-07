package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// APIKeysResource provides methods for API key management.
type APIKeysResource struct {
	client *HTTPClient
}

// Create creates a new API key.
func (r *APIKeysResource) Create(ctx context.Context, params APIKeyCreateParams) (*APIKeyCreated, error) {
	raw, err := r.client.Post(ctx, "/v1/api-keys", params)
	if err != nil {
		return nil, err
	}
	var out APIKeyCreated
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List retrieves API keys with optional pagination.
func (r *APIKeysResource) List(ctx context.Context, skip, limit int, includeInactive bool) ([]APIKey, error) {
	params := map[string]string{
		"skip":  intToStr(skip),
		"limit": intToStr(limit),
	}
	if includeInactive {
		params["include_inactive"] = "true"
	}
	raw, err := r.client.Get(ctx, "/v1/api-keys", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []APIKey
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get retrieves a single API key by ID.
func (r *APIKeysResource) Get(ctx context.Context, keyID string) (*APIKey, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/api-keys/%s", keyID), nil)
	if err != nil {
		return nil, err
	}
	var out APIKey
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches an API key.
func (r *APIKeysResource) Update(ctx context.Context, keyID string, params APIKeyUpdateParams) (*APIKey, error) {
	raw, err := r.client.Patch(ctx, fmt.Sprintf("/v1/api-keys/%s", keyID), params)
	if err != nil {
		return nil, err
	}
	var out APIKey
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes an API key.
func (r *APIKeysResource) Delete(ctx context.Context, keyID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/api-keys/%s", keyID))
	return err
}

// Rotate rotates an API key with a grace period.
func (r *APIKeysResource) Rotate(ctx context.Context, keyID string, gracePeriodHours int) (*APIKeyCreated, error) {
	body := map[string]interface{}{
		"grace_period_hours": gracePeriodHours,
	}
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/api-keys/%s/rotate", keyID), body)
	if err != nil {
		return nil, err
	}
	var out APIKeyCreated
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetUsage retrieves usage statistics for an API key.
func (r *APIKeysResource) GetUsage(ctx context.Context, keyID string) (*APIKeyUsage, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/api-keys/%s/usage", keyID), nil)
	if err != nil {
		return nil, err
	}
	var out APIKeyUsage
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
