package bessai

// WorkflowResponse is a compact workflow record.
type WorkflowResponse struct {
	WorkflowID     string `json:"workflow_id"`
	Name           string `json:"name,omitempty"`
	Description    string `json:"description,omitempty"`
	TriggerType    string `json:"trigger_type,omitempty"`
	Status         string `json:"status,omitempty"`
	IsActive       *bool  `json:"is_active,omitempty"`
	ExecutionMode  string `json:"execution_mode,omitempty"`
	TimeoutSeconds *int   `json:"timeout_seconds,omitempty"`
	N8NWorkflowID  string `json:"n8n_workflow_id,omitempty"`
	WebhookSlug    string `json:"webhook_slug,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
	DeployedAt     string `json:"deployed_at,omitempty"`
	LastExecutedAt string `json:"last_executed_at,omitempty"`
}

// WorkflowDetailResponse is a detailed workflow record.
type WorkflowDetailResponse struct {
	WorkflowID           string                   `json:"workflow_id"`
	Name                 string                   `json:"name,omitempty"`
	Description          string                   `json:"description,omitempty"`
	TriggerType          string                   `json:"trigger_type,omitempty"`
	TriggerConfig        map[string]interface{}   `json:"trigger_config,omitempty"`
	Status               string                   `json:"status,omitempty"`
	IsActive             *bool                    `json:"is_active,omitempty"`
	ExecutionMode        string                   `json:"execution_mode,omitempty"`
	TimeoutSeconds       *int                     `json:"timeout_seconds,omitempty"`
	WorkflowJSON         map[string]interface{}   `json:"workflow_json,omitempty"`
	N8NWorkflowID        string                   `json:"n8n_workflow_id,omitempty"`
	WebhookSlug          string                   `json:"webhook_slug,omitempty"`
	DetectedCredentials  []map[string]interface{} `json:"detected_credentials,omitempty"`
	OriginalDescription  string                   `json:"original_description,omitempty"`
	GenerationHistory    []map[string]interface{} `json:"generation_history,omitempty"`
	CreatedAt            string                   `json:"created_at,omitempty"`
	UpdatedAt            string                   `json:"updated_at,omitempty"`
	DeployedAt           string                   `json:"deployed_at,omitempty"`
	LastExecutedAt       string                   `json:"last_executed_at,omitempty"`
}

// WorkflowExecutionResponse represents a single workflow execution.
type WorkflowExecutionResponse struct {
	ExecutionID     string                 `json:"execution_id"`
	WorkflowID      string                 `json:"workflow_id,omitempty"`
	CallID          string                 `json:"call_id,omitempty"`
	TriggerType     string                 `json:"trigger_type,omitempty"`
	TriggerSource   string                 `json:"trigger_source,omitempty"`
	N8NExecutionID  string                 `json:"n8n_execution_id,omitempty"`
	Status          string                 `json:"status"`
	InputSnapshot   map[string]interface{} `json:"input_snapshot,omitempty"`
	OutputData      map[string]interface{} `json:"output_data,omitempty"`
	ErrorMessage    string                 `json:"error_message,omitempty"`
	ErrorStack      string                 `json:"error_stack,omitempty"`
	ExecutionTimeMs *int                   `json:"execution_time_ms,omitempty"`
	RetryCount      *int                   `json:"retry_count,omitempty"`
	IsRetry         *bool                  `json:"is_retry,omitempty"`
	StartedAt       string                 `json:"started_at,omitempty"`
	CompletedAt     string                 `json:"completed_at,omitempty"`
}

// CredentialFieldSchema describes a single credential field.
type CredentialFieldSchema struct {
	Name        string      `json:"name"`
	Required    bool        `json:"required"`
	Type        string      `json:"type"`
	Description string      `json:"description,omitempty"`
	Default     interface{} `json:"default,omitempty"`
}

// CredentialSchemaResponse lists fields for a credential type.
type CredentialSchemaResponse struct {
	CredentialType string                  `json:"credential_type"`
	Fields         []CredentialFieldSchema `json:"fields"`
	Source         string                  `json:"source,omitempty"`
}

// AgentWorkflowLinkResponse represents an agent-workflow link.
type AgentWorkflowLinkResponse struct {
	AgentID                     string `json:"agent_id"`
	WorkflowID                  string `json:"workflow_id"`
	TriggerConditionDescription string `json:"trigger_condition_description,omitempty"`
	Priority                    int    `json:"priority"`
	IsEnabled                   bool   `json:"is_enabled"`
	ExecutionModeOverride       string `json:"execution_mode_override,omitempty"`
}

// AgentWorkflowListItem is a workflow item in an agent's workflow list.
type AgentWorkflowListItem struct {
	WorkflowID                  string `json:"workflow_id"`
	Name                        string `json:"name,omitempty"`
	Description                 string `json:"description,omitempty"`
	TriggerType                 string `json:"trigger_type,omitempty"`
	Status                      string `json:"status,omitempty"`
	IsActive                    *bool  `json:"is_active,omitempty"`
	TriggerConditionDescription string `json:"trigger_condition_description,omitempty"`
	Priority                    int    `json:"priority"`
	IsEnabled                   bool   `json:"is_enabled"`
	ExecutionModeOverride       string `json:"execution_mode_override,omitempty"`
}

// ScheduleStatusResponse describes schedule state for a workflow.
type ScheduleStatusResponse struct {
	WorkflowID    string                 `json:"workflow_id"`
	IsScheduled   bool                   `json:"is_scheduled"`
	TriggerType   string                 `json:"trigger_type,omitempty"`
	TriggerConfig map[string]interface{} `json:"trigger_config,omitempty"`
	NextRun       string                 `json:"next_run,omitempty"`
	JobDetails    map[string]interface{} `json:"job_details,omitempty"`
}

// GenerateResponse is returned from workflow generation / refine.
type GenerateResponse struct {
	WorkflowID      string                   `json:"workflow_id,omitempty"`
	WorkflowJSON    map[string]interface{}   `json:"workflow_json,omitempty"`
	RequiredSecrets []map[string]interface{} `json:"required_secrets,omitempty"`
	Visualization   map[string]interface{}   `json:"visualization,omitempty"`
}

// DeployResponse is returned from workflow deploy.
type DeployResponse struct {
	Status        string `json:"status"`
	WorkflowID    string `json:"workflow_id,omitempty"`
	N8NWorkflowID string `json:"n8n_workflow_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

// ExecuteResponse is returned from workflow execution.
type ExecuteResponse struct {
	Status          string                 `json:"status"`
	ExecutionID     string                 `json:"execution_id,omitempty"`
	ExecutionTimeMs *int                   `json:"execution_time_ms,omitempty"`
	Output          map[string]interface{} `json:"output,omitempty"`
	Error           string                 `json:"error,omitempty"`
}

// WorkflowGenerateParams creates a workflow from description.
// WorkflowCreateParams contains parameters for creating a workflow with direct n8n JSON.
type WorkflowCreateParams struct {
	Name           string                 `json:"name"`
	TriggerType    string                 `json:"trigger_type"`
	WorkflowJSON   map[string]interface{} `json:"workflow_json"`
	Description    string                 `json:"description,omitempty"`
	TriggerConfig  map[string]interface{} `json:"trigger_config,omitempty"`
	ExecutionMode  string                 `json:"execution_mode,omitempty"`
	TimeoutSeconds *int                   `json:"timeout_seconds,omitempty"`
}

// WorkflowCreateResponse is the result of creating a workflow.
type WorkflowCreateResponse struct {
	WorkflowID  string `json:"workflow_id"`
	Name        string `json:"name"`
	TriggerType string `json:"trigger_type,omitempty"`
	Status      string `json:"status,omitempty"`
	Message     string `json:"message,omitempty"`
}

// WorkflowGenerateParams contains parameters for AI-generating a workflow.
type WorkflowGenerateParams struct {
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	TriggerType   string                 `json:"trigger_type,omitempty"`
	TriggerConfig map[string]interface{} `json:"trigger_config,omitempty"`
	AgentID       string                 `json:"agent_id,omitempty"`
}

// WorkflowRefineParams refines a workflow.
type WorkflowRefineParams struct {
	Feedback string `json:"feedback"`
}

// WorkflowUpdateParams updates a workflow.
type WorkflowUpdateParams struct {
	Name           string `json:"name,omitempty"`
	Description    string `json:"description,omitempty"`
	IsActive       *bool  `json:"is_active,omitempty"`
	Status         string `json:"status,omitempty"`
	ExecutionMode  string `json:"execution_mode,omitempty"`
	TimeoutSeconds *int   `json:"timeout_seconds,omitempty"`
}

// SecretInput is a single secret key-value for a workflow.
type SecretInput struct {
	KeyName string `json:"key_name"`
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
}

// WorkflowSecretsParams saves secrets for a workflow.
type WorkflowSecretsParams struct {
	Secrets             []SecretInput `json:"secrets"`
	ValidateCredentials *bool         `json:"validate_credentials,omitempty"`
}

// LinkAgentParams links a workflow to an agent.
type LinkAgentParams struct {
	TriggerConditionDescription string `json:"trigger_condition_description,omitempty"`
	Priority                    *int   `json:"priority,omitempty"`
	ExecutionModeOverride       string `json:"execution_mode_override,omitempty"`
}

// UpdateAgentLinkParams updates a workflow-agent link.
type UpdateAgentLinkParams struct {
	TriggerConditionDescription string `json:"trigger_condition_description,omitempty"`
	Priority                    *int   `json:"priority,omitempty"`
	IsEnabled                   *bool  `json:"is_enabled,omitempty"`
	ExecutionModeOverride       string `json:"execution_mode_override,omitempty"`
}

// ManualExecuteParams for manual workflow execution.
type ManualExecuteParams struct {
	ContextData   map[string]interface{} `json:"context_data,omitempty"`
	ExecutionMode string                 `json:"execution_mode,omitempty"`
}
