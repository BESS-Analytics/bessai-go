package bessai

// SIPConnectionResponse represents a SIP trunk connection.
type SIPConnectionResponse struct {
	SIPConnectionID string `json:"sip_connection_id"`
	PhoneNumberID   string `json:"phone_number_id"`
	TerminationURI  string `json:"termination_uri"`
	Username        string `json:"username,omitempty"`
	Nickname        string `json:"nickname,omitempty"`
	ConnectionType  string `json:"connection_type"`
	Transport       string `json:"transport"`
	LivekitTrunkID  string `json:"livekit_trunk_id,omitempty"`
	SyncStatus      string `json:"sync_status"`
	SyncError       string `json:"sync_error,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
	UpdatedAt       string `json:"updated_at,omitempty"`
}

// SIPConnectionCreateParams creates a SIP connection.
type SIPConnectionCreateParams struct {
	TerminationURI string `json:"termination_uri"`
	Username       string `json:"username,omitempty"`
	Password       string `json:"password,omitempty"`
	Nickname       string `json:"nickname,omitempty"`
	ConnectionType string `json:"connection_type,omitempty"`
	Transport      string `json:"transport,omitempty"`
}

// SIPConnectionUpdateParams updates a SIP connection.
type SIPConnectionUpdateParams struct {
	TerminationURI string `json:"termination_uri,omitempty"`
	Username       string `json:"username,omitempty"`
	Password       string `json:"password,omitempty"`
	Nickname       string `json:"nickname,omitempty"`
	ConnectionType string `json:"connection_type,omitempty"`
	Transport      string `json:"transport,omitempty"`
}

// SIPDispatchRuleResponse represents a SIP dispatch rule.
type SIPDispatchRuleResponse struct {
	DispatchRuleID     string `json:"dispatch_rule_id"`
	Name               string `json:"name"`
	Description        string `json:"description,omitempty"`
	RuleType           string `json:"rule_type"`
	RoomName           string `json:"room_name,omitempty"`
	RoomPrefix         string `json:"room_prefix,omitempty"`
	AgentID            string `json:"agent_id,omitempty"`
	HidePhoneNumber    bool   `json:"hide_phone_number"`
	AutoAnswer         bool   `json:"auto_answer"`
	RingTimeoutSeconds int    `json:"ring_timeout_seconds"`
	Priority           int    `json:"priority"`
	LivekitRuleID      string `json:"livekit_rule_id,omitempty"`
	LivekitSyncStatus  string `json:"livekit_sync_status"`
	LivekitSyncError   string `json:"livekit_sync_error,omitempty"`
	Status             string `json:"status,omitempty"`
	CreatedAt          string `json:"created_at,omitempty"`
	UpdatedAt          string `json:"updated_at,omitempty"`
}

// PhoneNumberResponse is a compact phone number record.
type PhoneNumberResponse struct {
	PhoneNumberID  string `json:"phone_number_id"`
	PhoneNumber    string `json:"phone_number"`
	Nickname       string `json:"nickname,omitempty"`
	Provider       string `json:"provider"`
	InboundAgentID string `json:"inbound_agent_id,omitempty"`
	OutboundAgentID string `json:"outbound_agent_id,omitempty"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at,omitempty"`
}

// PhoneNumberDetailResponse is a detailed phone number record with SIP data.
type PhoneNumberDetailResponse struct {
	PhoneNumberID          string                    `json:"phone_number_id"`
	PhoneNumber            string                    `json:"phone_number"`
	Nickname               string                    `json:"nickname,omitempty"`
	Provider               string                    `json:"provider"`
	InboundAgentID         string                    `json:"inbound_agent_id,omitempty"`
	InboundAgentName       string                    `json:"inbound_agent_name,omitempty"`
	OutboundAgentID        string                    `json:"outbound_agent_id,omitempty"`
	OutboundAgentName      string                    `json:"outbound_agent_name,omitempty"`
	AllowedInboundCountries  []string                `json:"allowed_inbound_countries"`
	AllowedOutboundCountries []string                `json:"allowed_outbound_countries"`
	InboundWebhookURL      string                    `json:"inbound_webhook_url,omitempty"`
	SIPConnections         []SIPConnectionResponse   `json:"sip_connections"`
	DispatchRules          []SIPDispatchRuleResponse `json:"dispatch_rules"`
	Status                 string                    `json:"status"`
	CreatedAt              string                    `json:"created_at,omitempty"`
	UpdatedAt              string                    `json:"updated_at,omitempty"`
}

// PhoneNumberCreateParams registers a phone number.
type PhoneNumberCreateParams struct {
	PhoneNumber              string   `json:"phone_number"`
	Nickname                 string   `json:"nickname,omitempty"`
	Provider                 string   `json:"provider,omitempty"`
	InboundAgentID           string   `json:"inbound_agent_id,omitempty"`
	OutboundAgentID          string   `json:"outbound_agent_id,omitempty"`
	AllowedInboundCountries  []string `json:"allowed_inbound_countries,omitempty"`
	AllowedOutboundCountries []string `json:"allowed_outbound_countries,omitempty"`
	InboundWebhookURL        string   `json:"inbound_webhook_url,omitempty"`
}

// PhoneNumberUpdateParams updates a phone number.
type PhoneNumberUpdateParams struct {
	Nickname                 string   `json:"nickname,omitempty"`
	Provider                 string   `json:"provider,omitempty"`
	InboundAgentID           string   `json:"inbound_agent_id,omitempty"`
	OutboundAgentID          string   `json:"outbound_agent_id,omitempty"`
	AllowedInboundCountries  []string `json:"allowed_inbound_countries,omitempty"`
	AllowedOutboundCountries []string `json:"allowed_outbound_countries,omitempty"`
	InboundWebhookURL        string   `json:"inbound_webhook_url,omitempty"`
}

// PhoneNumberAgentUpdateParams updates agents on a phone number.
type PhoneNumberAgentUpdateParams struct {
	InboundAgentID  string `json:"inbound_agent_id,omitempty"`
	OutboundAgentID string `json:"outbound_agent_id,omitempty"`
}
