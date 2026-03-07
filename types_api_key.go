package bessai

// APIKey represents an API key.
type APIKey struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	KeyPrefix       string   `json:"key_prefix"`
	Scopes          []string `json:"scopes"`
	RateLimitTier   string   `json:"rate_limit_tier"`
	IPAllowlist     []string `json:"ip_allowlist"`
	IsActive        bool     `json:"is_active"`
	UsageCount      int      `json:"usage_count"`
	LastUsedAt      string   `json:"last_used_at,omitempty"`
	LastUsedIP      string   `json:"last_used_ip,omitempty"`
	ExpiresAt       string   `json:"expires_at,omitempty"`
	GracePeriodEndsAt string `json:"grace_period_ends_at,omitempty"`
	CreatedBy       string   `json:"created_by,omitempty"`
	CreatedAt       string   `json:"created_at,omitempty"`
	UpdatedAt       string   `json:"updated_at,omitempty"`
}

// APIKeyCreated is returned when a key is created (includes the full key).
type APIKeyCreated struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Key           string   `json:"key"`
	KeyPrefix     string   `json:"key_prefix"`
	Scopes        []string `json:"scopes"`
	RateLimitTier string   `json:"rate_limit_tier"`
	IPAllowlist   []string `json:"ip_allowlist"`
	IsActive      bool     `json:"is_active"`
	ExpiresAt     string   `json:"expires_at,omitempty"`
	CreatedAt     string   `json:"created_at,omitempty"`
	Message       string   `json:"message"`
}

// APIKeyCreateParams creates an API key.
type APIKeyCreateParams struct {
	Name          string   `json:"name"`
	Scopes        []string `json:"scopes,omitempty"`
	ExpiresInDays *int     `json:"expires_in_days,omitempty"`
	RateLimitTier string   `json:"rate_limit_tier,omitempty"`
	IPAllowlist   []string `json:"ip_allowlist,omitempty"`
}

// APIKeyUpdateParams updates an API key.
type APIKeyUpdateParams struct {
	Name          string   `json:"name,omitempty"`
	Scopes        []string `json:"scopes,omitempty"`
	RateLimitTier string   `json:"rate_limit_tier,omitempty"`
	IPAllowlist   []string `json:"ip_allowlist,omitempty"`
	IsActive      *bool    `json:"is_active,omitempty"`
}

// APIKeyUsage contains usage statistics for an API key.
type APIKeyUsage struct {
	KeyID         string                 `json:"key_id"`
	KeyName       string                 `json:"key_name"`
	KeyPrefix     string                 `json:"key_prefix"`
	TotalRequests int                    `json:"total_requests"`
	LastUsedAt    string                 `json:"last_used_at,omitempty"`
	LastUsedIP    string                 `json:"last_used_ip,omitempty"`
	RateLimitTier string                 `json:"rate_limit_tier"`
	RateLimits    map[string]interface{} `json:"rate_limits"`
	IsActive      bool                   `json:"is_active"`
	ExpiresAt     string                 `json:"expires_at,omitempty"`
}
