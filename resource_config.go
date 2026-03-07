package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// ConfigResource provides methods for configuration endpoints.
type ConfigResource struct {
	client *HTTPClient
}

// GetProviders retrieves all provider configurations.
func (r *ConfigResource) GetProviders(ctx context.Context) (*ProviderConfig, error) {
	raw, err := r.client.Get(ctx, "/v1/config/providers", nil)
	if err != nil {
		return nil, err
	}
	var out ProviderConfig
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetProvider retrieves a single provider type configuration.
func (r *ConfigResource) GetProvider(ctx context.Context, providerType string) (json.RawMessage, error) {
	return r.client.Get(ctx, fmt.Sprintf("/v1/config/providers/%s", providerType), nil)
}

// GetDefaults retrieves default model/provider settings.
func (r *ConfigResource) GetDefaults(ctx context.Context) (json.RawMessage, error) {
	return r.client.Get(ctx, "/v1/config/defaults", nil)
}

// GetLanguages retrieves supported languages.
func (r *ConfigResource) GetLanguages(ctx context.Context) (json.RawMessage, error) {
	return r.client.Get(ctx, "/v1/config/languages", nil)
}
