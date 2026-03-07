package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// WorkflowResource provides methods for managing workflows.
type WorkflowResource struct {
	client *HTTPClient
}

// Create saves a workflow with the provided n8n JSON directly.
func (r *WorkflowResource) Create(ctx context.Context, params WorkflowCreateParams) (*WorkflowCreateResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/workflows", params)
	if err != nil {
		return nil, err
	}
	var out WorkflowCreateResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Generate AI-generates a workflow from a natural-language description.
func (r *WorkflowResource) Generate(ctx context.Context, params WorkflowGenerateParams) (*GenerateResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/workflows/generate", params)
	if err != nil {
		return nil, err
	}
	var out GenerateResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Refine refines an existing workflow with feedback.
func (r *WorkflowResource) Refine(ctx context.Context, workflowID string, params WorkflowRefineParams) (*GenerateResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/refine", workflowID), params)
	if err != nil {
		return nil, err
	}
	var out GenerateResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve gets a workflow by ID.
func (r *WorkflowResource) Retrieve(ctx context.Context, workflowID string) (*WorkflowDetailResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/workflows/%s", workflowID), nil)
	if err != nil {
		return nil, err
	}
	var out WorkflowDetailResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WorkflowListParams holds optional filters for listing workflows.
type WorkflowListParams struct {
	TriggerType    string
	Status         string
	AgentID        string
	IncludeDeleted bool
	Page           int
	PerPage        int
}

// List retrieves workflows with filters.
func (r *WorkflowResource) List(ctx context.Context, params WorkflowListParams) ([]WorkflowResponse, error) {
	qp := map[string]string{}
	if params.TriggerType != "" {
		qp["trigger_type"] = params.TriggerType
	}
	if params.Status != "" {
		qp["status"] = params.Status
	}
	if params.AgentID != "" {
		qp["agent_id"] = params.AgentID
	}
	if params.IncludeDeleted {
		qp["include_deleted"] = "true"
	}
	if params.Page > 0 {
		qp["page"] = intToStr(params.Page)
	}
	if params.PerPage > 0 {
		qp["per_page"] = intToStr(params.PerPage)
	}
	raw, err := r.client.Get(ctx, "/v1/workflows", stripEmpty(qp))
	if err != nil {
		return nil, err
	}
	var out []WorkflowResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update patches a workflow.
func (r *WorkflowResource) Update(ctx context.Context, workflowID string, params WorkflowUpdateParams) (*WorkflowDetailResponse, error) {
	raw, err := r.client.Patch(ctx, fmt.Sprintf("/v1/workflows/%s", workflowID), params)
	if err != nil {
		return nil, err
	}
	var out WorkflowDetailResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a workflow. Set hard=true for permanent deletion.
func (r *WorkflowResource) Delete(ctx context.Context, workflowID string, hard bool) (json.RawMessage, error) {
	path := fmt.Sprintf("/v1/workflows/%s", workflowID)
	if hard {
		path += "?hard=true"
	}
	return r.client.Delete(ctx, path)
}

// Restore restores a soft-deleted workflow.
func (r *WorkflowResource) Restore(ctx context.Context, workflowID string) (json.RawMessage, error) {
	return r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/restore", workflowID), nil)
}

// SaveSecrets saves credentials/secrets for a workflow.
func (r *WorkflowResource) SaveSecrets(ctx context.Context, workflowID string, params WorkflowSecretsParams) (json.RawMessage, error) {
	return r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/secrets", workflowID), params)
}

// GetCredentialSchema gets the schema for a credential type.
func (r *WorkflowResource) GetCredentialSchema(ctx context.Context, credentialType string) (*CredentialSchemaResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/workflows/credential-schema/%s", credentialType), nil)
	if err != nil {
		return nil, err
	}
	var out CredentialSchemaResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Deploy deploys a workflow to n8n.
func (r *WorkflowResource) Deploy(ctx context.Context, workflowID string) (*DeployResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/deploy", workflowID), nil)
	if err != nil {
		return nil, err
	}
	var out DeployResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Test runs a test execution of a workflow.
func (r *WorkflowResource) Test(ctx context.Context, workflowID string, testData map[string]interface{}) (*ExecuteResponse, error) {
	var body interface{}
	if testData != nil {
		body = map[string]interface{}{"test_data": testData}
	}
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/test", workflowID), body)
	if err != nil {
		return nil, err
	}
	var out ExecuteResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Execute manually executes a workflow.
func (r *WorkflowResource) Execute(ctx context.Context, workflowID string, params ManualExecuteParams) (*ExecuteResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/execute", workflowID), params)
	if err != nil {
		return nil, err
	}
	var out ExecuteResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListExecutions retrieves execution history for a workflow.
func (r *WorkflowResource) ListExecutions(ctx context.Context, workflowID string, status string, page, perPage int) (json.RawMessage, error) {
	qp := map[string]string{}
	if status != "" {
		qp["status"] = status
	}
	if page > 0 {
		qp["page"] = intToStr(page)
	}
	if perPage > 0 {
		qp["per_page"] = intToStr(perPage)
	}
	return r.client.Get(ctx, fmt.Sprintf("/v1/workflows/%s/executions", workflowID), stripEmpty(qp))
}

// Export exports a workflow configuration.
func (r *WorkflowResource) Export(ctx context.Context, workflowID string) (json.RawMessage, error) {
	return r.client.Get(ctx, fmt.Sprintf("/v1/workflows/%s/export", workflowID), nil)
}

// ImportWorkflow imports a workflow from a file.
func (r *WorkflowResource) ImportWorkflow(ctx context.Context, filePath string) (json.RawMessage, error) {
	return uploadFile(r.client, ctx, "/v1/workflows/import", filePath, "file")
}

// LinkAgent links an agent to a workflow.
func (r *WorkflowResource) LinkAgent(ctx context.Context, workflowID, agentID string, params LinkAgentParams) (*AgentWorkflowLinkResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/agents/%s", workflowID, agentID), params)
	if err != nil {
		return nil, err
	}
	var out AgentWorkflowLinkResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateAgentLink updates a workflow-agent link.
func (r *WorkflowResource) UpdateAgentLink(ctx context.Context, workflowID, agentID string, params UpdateAgentLinkParams) (*AgentWorkflowLinkResponse, error) {
	raw, err := r.client.Patch(ctx, fmt.Sprintf("/v1/workflows/%s/agents/%s", workflowID, agentID), params)
	if err != nil {
		return nil, err
	}
	var out AgentWorkflowLinkResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UnlinkAgent removes an agent from a workflow.
func (r *WorkflowResource) UnlinkAgent(ctx context.Context, workflowID, agentID string) (json.RawMessage, error) {
	return r.client.Delete(ctx, fmt.Sprintf("/v1/workflows/%s/agents/%s", workflowID, agentID))
}

// ListAgents lists agents linked to a workflow.
func (r *WorkflowResource) ListAgents(ctx context.Context, workflowID string) ([]AgentWorkflowLinkResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/workflows/%s/agents", workflowID), nil)
	if err != nil {
		return nil, err
	}
	var out []AgentWorkflowLinkResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListByAgent lists workflows linked to an agent.
func (r *WorkflowResource) ListByAgent(ctx context.Context, agentID string) ([]AgentWorkflowListItem, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/workflows/by-agent/%s", agentID), nil)
	if err != nil {
		return nil, err
	}
	var out []AgentWorkflowListItem
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SetSchedule configures a schedule for a workflow.
func (r *WorkflowResource) SetSchedule(ctx context.Context, workflowID string, cron string, intervalMinutes *int, timezone string) (json.RawMessage, error) {
	body := map[string]interface{}{}
	if cron != "" {
		body["cron"] = cron
	}
	if intervalMinutes != nil {
		body["interval_minutes"] = *intervalMinutes
	}
	if timezone == "" {
		timezone = "UTC"
	}
	body["timezone"] = timezone
	return r.client.Post(ctx, fmt.Sprintf("/v1/workflows/%s/schedule", workflowID), body)
}

// RemoveSchedule removes a workflow schedule.
func (r *WorkflowResource) RemoveSchedule(ctx context.Context, workflowID string) (json.RawMessage, error) {
	return r.client.Delete(ctx, fmt.Sprintf("/v1/workflows/%s/schedule", workflowID))
}

// GetSchedule gets the schedule status for a workflow.
func (r *WorkflowResource) GetSchedule(ctx context.Context, workflowID string) (*ScheduleStatusResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/workflows/%s/schedule", workflowID), nil)
	if err != nil {
		return nil, err
	}
	var out ScheduleStatusResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSchedules retrieves all workflow schedules.
func (r *WorkflowResource) ListSchedules(ctx context.Context) (json.RawMessage, error) {
	return r.client.Get(ctx, "/v1/workflows/schedules/all", nil)
}
