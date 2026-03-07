package bessai

import (
	"fmt"
	"os"
)

const (
	DefaultBaseURL    = "https://api.bess-ai.com"
	DefaultTimeout    = 30 // seconds
	DefaultMaxRetries = 3

	EnvAPIKey  = "BESSAI_API_KEY"
	EnvBaseURL = "BESSAI_BASE_URL"
)

// ClientConfig holds resolved configuration for the BESS AI client.
type ClientConfig struct {
	APIKey     string
	BaseURL    string
	Timeout    int // seconds
	MaxRetries int
	Headers    map[string]string
}

// Option configures the client.
type Option func(*ClientConfig)

// WithAPIKey sets the API key.
func WithAPIKey(key string) Option {
	return func(c *ClientConfig) { c.APIKey = key }
}

// WithBaseURL overrides the base URL.
func WithBaseURL(url string) Option {
	return func(c *ClientConfig) { c.BaseURL = url }
}

// WithTimeout sets the HTTP timeout in seconds.
func WithTimeout(seconds int) Option {
	return func(c *ClientConfig) { c.Timeout = seconds }
}

// WithMaxRetries sets the maximum number of retries for 429/5xx responses.
func WithMaxRetries(n int) Option {
	return func(c *ClientConfig) { c.MaxRetries = n }
}

// WithHeaders adds custom headers to every request.
func WithHeaders(h map[string]string) Option {
	return func(c *ClientConfig) { c.Headers = h }
}

// resolveConfig builds a ClientConfig from options + environment variables.
func resolveConfig(opts ...Option) (*ClientConfig, error) {
	cfg := &ClientConfig{
		BaseURL:    DefaultBaseURL,
		Timeout:    DefaultTimeout,
		MaxRetries: DefaultMaxRetries,
		Headers:    make(map[string]string),
	}

	for _, o := range opts {
		o(cfg)
	}

	if cfg.APIKey == "" {
		cfg.APIKey = os.Getenv(EnvAPIKey)
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is required: pass WithAPIKey() or set %s environment variable", EnvAPIKey)
	}

	if cfg.BaseURL == DefaultBaseURL {
		if env := os.Getenv(EnvBaseURL); env != "" {
			cfg.BaseURL = env
		}
	}

	// Strip trailing slashes
	for len(cfg.BaseURL) > 0 && cfg.BaseURL[len(cfg.BaseURL)-1] == '/' {
		cfg.BaseURL = cfg.BaseURL[:len(cfg.BaseURL)-1]
	}

	return cfg, nil
}
