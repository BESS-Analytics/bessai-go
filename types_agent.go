package bessai

// AgentVersion represents a single version snapshot of an agent.
type AgentVersion struct {
	Version               int                    `json:"version"`
	AgentType             string                 `json:"agent_type,omitempty"`
	AgentMode             string                 `json:"agent_mode,omitempty"`
	SystemPrompt          string                 `json:"system_prompt,omitempty"`
	GreetingMessage       string                 `json:"greeting_message,omitempty"`
	LLMProvider           string                 `json:"llm_provider,omitempty"`
	LLMModel              string                 `json:"llm_model,omitempty"`
	LLMBaseURL            string                 `json:"llm_base_url,omitempty"`
	Temperature           *float64               `json:"temperature,omitempty"`
	MaxCompletionTokens   *int                   `json:"max_completion_tokens,omitempty"`
	VoiceProvider         string                 `json:"voice_provider,omitempty"`
	VoiceID               string                 `json:"voice_id,omitempty"`
	VoiceSpeed            *float64               `json:"voice_speed,omitempty"`
	VoiceStability        *float64               `json:"voice_stability,omitempty"`
	TTSModel              string                 `json:"tts_model,omitempty"`
	Volume                *float64               `json:"volume,omitempty"`
	Emotion               string                 `json:"emotion,omitempty"`
	TTSBaseURL            string                 `json:"tts_base_url,omitempty"`
	TTSSampleRate         *int                   `json:"tts_sample_rate,omitempty"`
	TTSUseWebSocket       *bool                  `json:"tts_use_websocket,omitempty"`
	STTProvider           string                 `json:"stt_provider,omitempty"`
	STTModel              string                 `json:"stt_model,omitempty"`
	STTBaseURL            string                 `json:"stt_base_url,omitempty"`
	STTMultilingual       *bool                  `json:"stt_multilingual,omitempty"`
	RealtimeProvider      string                 `json:"realtime_provider,omitempty"`
	RealtimeModel         string                 `json:"realtime_model,omitempty"`
	RealtimeVoice         string                 `json:"realtime_voice,omitempty"`
	Language              string                 `json:"language,omitempty"`
	Responsiveness        *float64               `json:"responsiveness,omitempty"`
	EndpointingMs         *int                   `json:"endpointing_ms,omitempty"`
	InterruptionSensitivity *float64             `json:"interruption_sensitivity,omitempty"`
	EnableBackchannel     *bool                  `json:"enable_backchannel,omitempty"`
	ResponseDelayMs       *int                   `json:"response_delay_ms,omitempty"`
	EndCallAfterSilenceMs *int                   `json:"end_call_after_silence_ms,omitempty"`
	MaxCallDurationMs     *int                   `json:"max_call_duration_ms,omitempty"`
	ReminderTriggerMs     *int                   `json:"reminder_trigger_ms,omitempty"`
	ReminderMaxCount      *int                   `json:"reminder_max_count,omitempty"`
	BackgroundSound       string                 `json:"background_sound,omitempty"`
	AnalyticsPrompt       string                 `json:"analytics_prompt,omitempty"`
	AnalyticsModelProvider string                `json:"analytics_model_provider,omitempty"`
	AnalyticsModel        string                 `json:"analytics_model,omitempty"`
	EnableSentimentAnalysis *bool                `json:"enable_sentiment_analysis,omitempty"`
	EnableSummaryGeneration *bool                `json:"enable_summary_generation,omitempty"`
	KnowledgeBaseIDs      []string               `json:"knowledge_base_ids,omitempty"`
	MCPConfig             map[string]interface{} `json:"mcp_config,omitempty"`
	AnalyticsMCPConfig    map[string]interface{} `json:"analytics_mcp_config,omitempty"`
	NativeToolsConfig     map[string]interface{} `json:"native_tools_config,omitempty"`
	CreatedAt             string                 `json:"created_at,omitempty"`
}

// LinkedWorkflow represents a workflow linked to an agent.
type LinkedWorkflow struct {
	WorkflowID                  string `json:"workflow_id"`
	WorkflowName                string `json:"workflow_name,omitempty"`
	TriggerConditionDescription string `json:"trigger_condition_description,omitempty"`
	Priority                    int    `json:"priority"`
	IsEnabled                   bool   `json:"is_enabled"`
	ExecutionModeOverride       string `json:"execution_mode_override,omitempty"`
}

// AgentResponse is the API response for an agent.
type AgentResponse struct {
	AgentID          string           `json:"id"`
	AgentName        string           `json:"name"`
	Description      string           `json:"description,omitempty"`
	IsPublished      bool             `json:"is_published"`
	PublishedVersion *int             `json:"published_version,omitempty"`
	AgentType        string           `json:"agent_type,omitempty"`
	AgentMode        string           `json:"agent_mode,omitempty"`
	CreatedAt        string           `json:"created_at,omitempty"`
	UpdatedAt        string           `json:"updated_at,omitempty"`
	Versions         []AgentVersion   `json:"versions,omitempty"`
	LinkedWorkflows  []LinkedWorkflow `json:"linked_workflows,omitempty"`
}

// AgentCreateParams contains fields for creating a new agent.
type AgentCreateParams struct {
	Name                    string                 `json:"name"`
	Description             string                 `json:"description,omitempty"`
	AgentType               string                 `json:"agent_type,omitempty"`
	AgentMode               string                 `json:"agent_mode,omitempty"`
	VersionDescription      string                 `json:"version_description,omitempty"`
	LLMProvider             string                 `json:"llm_provider,omitempty"`
	LLMModel                string                 `json:"llm_model,omitempty"`
	LLMBaseURL              string                 `json:"llm_base_url,omitempty"`
	LLMAPIKey               string                 `json:"llm_api_key,omitempty"`
	SystemPrompt            string                 `json:"system_prompt,omitempty"`
	GreetingMessage         string                 `json:"greeting_message,omitempty"`
	Temperature             *float64               `json:"temperature,omitempty"`
	MaxCompletionTokens     *int                   `json:"max_completion_tokens,omitempty"`
	VoiceProvider           string                 `json:"voice_provider,omitempty"`
	VoiceID                 string                 `json:"voice_id,omitempty"`
	VoiceSpeed              *float64               `json:"voice_speed,omitempty"`
	VoiceStability          *float64               `json:"voice_stability,omitempty"`
	TTSModel                string                 `json:"tts_model,omitempty"`
	Volume                  *float64               `json:"volume,omitempty"`
	Emotion                 string                 `json:"emotion,omitempty"`
	TTSBaseURL              string                 `json:"tts_base_url,omitempty"`
	TTSSampleRate           *int                   `json:"tts_sample_rate,omitempty"`
	TTSUseWebSocket         *bool                  `json:"tts_use_websocket,omitempty"`
	STTProvider             string                 `json:"stt_provider,omitempty"`
	STTModel                string                 `json:"stt_model,omitempty"`
	STTBaseURL              string                 `json:"stt_base_url,omitempty"`
	STTAPIKey               string                 `json:"stt_api_key,omitempty"`
	STTMultilingual         *bool                  `json:"stt_multilingual,omitempty"`
	RealtimeProvider        string                 `json:"realtime_provider,omitempty"`
	RealtimeModel           string                 `json:"realtime_model,omitempty"`
	RealtimeVoice           string                 `json:"realtime_voice,omitempty"`
	Language                string                 `json:"language,omitempty"`
	Responsiveness          *float64               `json:"responsiveness,omitempty"`
	EndpointingMs           *int                   `json:"endpointing_ms,omitempty"`
	InterruptionSensitivity *float64               `json:"interruption_sensitivity,omitempty"`
	EnableBackchannel       *bool                  `json:"enable_backchannel,omitempty"`
	ResponseDelayMs         *int                   `json:"response_delay_ms,omitempty"`
	EndCallAfterSilenceMs   *int                   `json:"end_call_after_silence_ms,omitempty"`
	MaxCallDurationMs       *int                   `json:"max_call_duration_ms,omitempty"`
	ReminderTriggerMs       *int                   `json:"reminder_trigger_ms,omitempty"`
	ReminderMaxCount        *int                   `json:"reminder_max_count,omitempty"`
	BackgroundSound         string                 `json:"background_sound,omitempty"`
	AnalyticsPrompt         string                 `json:"analytics_prompt,omitempty"`
	AnalyticsModelProvider  string                 `json:"analytics_model_provider,omitempty"`
	AnalyticsModel          string                 `json:"analytics_model,omitempty"`
	EnableSentimentAnalysis *bool                  `json:"enable_sentiment_analysis,omitempty"`
	EnableSummaryGeneration *bool                  `json:"enable_summary_generation,omitempty"`
	KnowledgeBaseIDs        []string               `json:"knowledge_base_ids,omitempty"`
	WebhookURL              string                 `json:"webhook_url,omitempty"`
	MCPConfig               map[string]interface{} `json:"mcp_config,omitempty"`
	AnalyticsMCPConfig      map[string]interface{} `json:"analytics_mcp_config,omitempty"`
	NativeToolsConfig       map[string]interface{} `json:"native_tools_config,omitempty"`
	PostCallAnalysisConfig  map[string]interface{} `json:"post_call_analysis_config,omitempty"`
}

// AgentUpdateParams contains fields for updating an agent.
type AgentUpdateParams struct {
	Name                    string                 `json:"name,omitempty"`
	Description             string                 `json:"description,omitempty"`
	AgentType               string                 `json:"agent_type,omitempty"`
	AgentMode               string                 `json:"agent_mode,omitempty"`
	VersionDescription      string                 `json:"version_description,omitempty"`
	LLMProvider             string                 `json:"llm_provider,omitempty"`
	LLMModel                string                 `json:"llm_model,omitempty"`
	LLMBaseURL              string                 `json:"llm_base_url,omitempty"`
	LLMAPIKey               string                 `json:"llm_api_key,omitempty"`
	SystemPrompt            string                 `json:"system_prompt,omitempty"`
	GreetingMessage         string                 `json:"greeting_message,omitempty"`
	Temperature             *float64               `json:"temperature,omitempty"`
	MaxCompletionTokens     *int                   `json:"max_completion_tokens,omitempty"`
	VoiceProvider           string                 `json:"voice_provider,omitempty"`
	VoiceID                 string                 `json:"voice_id,omitempty"`
	VoiceSpeed              *float64               `json:"voice_speed,omitempty"`
	VoiceStability          *float64               `json:"voice_stability,omitempty"`
	TTSModel                string                 `json:"tts_model,omitempty"`
	Volume                  *float64               `json:"volume,omitempty"`
	Emotion                 string                 `json:"emotion,omitempty"`
	TTSBaseURL              string                 `json:"tts_base_url,omitempty"`
	TTSSampleRate           *int                   `json:"tts_sample_rate,omitempty"`
	TTSUseWebSocket         *bool                  `json:"tts_use_websocket,omitempty"`
	STTProvider             string                 `json:"stt_provider,omitempty"`
	STTModel                string                 `json:"stt_model,omitempty"`
	STTBaseURL              string                 `json:"stt_base_url,omitempty"`
	STTAPIKey               string                 `json:"stt_api_key,omitempty"`
	STTMultilingual         *bool                  `json:"stt_multilingual,omitempty"`
	RealtimeProvider        string                 `json:"realtime_provider,omitempty"`
	RealtimeModel           string                 `json:"realtime_model,omitempty"`
	RealtimeVoice           string                 `json:"realtime_voice,omitempty"`
	Language                string                 `json:"language,omitempty"`
	Responsiveness          *float64               `json:"responsiveness,omitempty"`
	EndpointingMs           *int                   `json:"endpointing_ms,omitempty"`
	InterruptionSensitivity *float64               `json:"interruption_sensitivity,omitempty"`
	EnableBackchannel       *bool                  `json:"enable_backchannel,omitempty"`
	ResponseDelayMs         *int                   `json:"response_delay_ms,omitempty"`
	EndCallAfterSilenceMs   *int                   `json:"end_call_after_silence_ms,omitempty"`
	MaxCallDurationMs       *int                   `json:"max_call_duration_ms,omitempty"`
	ReminderTriggerMs       *int                   `json:"reminder_trigger_ms,omitempty"`
	ReminderMaxCount        *int                   `json:"reminder_max_count,omitempty"`
	BackgroundSound         string                 `json:"background_sound,omitempty"`
	AnalyticsPrompt         string                 `json:"analytics_prompt,omitempty"`
	AnalyticsModelProvider  string                 `json:"analytics_model_provider,omitempty"`
	AnalyticsModel          string                 `json:"analytics_model,omitempty"`
	EnableSentimentAnalysis *bool                  `json:"enable_sentiment_analysis,omitempty"`
	EnableSummaryGeneration *bool                  `json:"enable_summary_generation,omitempty"`
	KnowledgeBaseIDs        []string               `json:"knowledge_base_ids,omitempty"`
	WebhookURL              string                 `json:"webhook_url,omitempty"`
	MCPConfig               map[string]interface{} `json:"mcp_config,omitempty"`
	AnalyticsMCPConfig      map[string]interface{} `json:"analytics_mcp_config,omitempty"`
	NativeToolsConfig       map[string]interface{} `json:"native_tools_config,omitempty"`
	PostCallAnalysisConfig  map[string]interface{} `json:"post_call_analysis_config,omitempty"`
}
