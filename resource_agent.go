package bessai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// AgentResource provides methods for managing agents.
type AgentResource struct {
	client *HTTPClient
}

// Create creates a new agent.
func (r *AgentResource) Create(ctx context.Context, params AgentCreateParams) (*AgentResponse, error) {
	raw, err := r.client.Post(ctx, "/v1/agents", params)
	if err != nil {
		return nil, err
	}
	var out AgentResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve gets a single agent by ID.
func (r *AgentResource) Retrieve(ctx context.Context, agentID string) (*AgentResponse, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/agents/%s", agentID), nil)
	if err != nil {
		return nil, err
	}
	var out AgentResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List retrieves agents with optional pagination.
func (r *AgentResource) List(ctx context.Context, skip, limit int) ([]AgentResponse, error) {
	params := map[string]string{
		"skip":  intToStr(skip),
		"limit": intToStr(limit),
	}
	raw, err := r.client.Get(ctx, "/v1/agents", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []AgentResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Update patches an agent.
func (r *AgentResource) Update(ctx context.Context, agentID string, params AgentUpdateParams) (*AgentResponse, error) {
	raw, err := r.client.Patch(ctx, fmt.Sprintf("/v1/agents/%s", agentID), params)
	if err != nil {
		return nil, err
	}
	var out AgentResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes an agent.
func (r *AgentResource) Delete(ctx context.Context, agentID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/agents/%s", agentID))
	return err
}

// Publish publishes an agent.
func (r *AgentResource) Publish(ctx context.Context, agentID string) (*AgentResponse, error) {
	raw, err := r.client.Post(ctx, fmt.Sprintf("/v1/agents/%s/publish", agentID), nil)
	if err != nil {
		return nil, err
	}
	var out AgentResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetVersions retrieves all versions of an agent.
func (r *AgentResource) GetVersions(ctx context.Context, agentID string) ([]AgentVersion, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/agents/%s/versions", agentID), nil)
	if err != nil {
		return nil, err
	}
	var out []AgentVersion
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Export exports an agent configuration.
func (r *AgentResource) Export(ctx context.Context, agentID string) (json.RawMessage, error) {
	return r.client.Get(ctx, fmt.Sprintf("/v1/agents/%s/export", agentID), nil)
}

// ImportAgent imports an agent from a file.
func (r *AgentResource) ImportAgent(ctx context.Context, filePath string) (*AgentResponse, error) {
	raw, err := uploadFile(r.client, ctx, "/v1/agents/import", filePath, "file")
	if err != nil {
		return nil, err
	}
	var out AgentResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LinkWorkflow links a workflow to an agent.
func (r *AgentResource) LinkWorkflow(ctx context.Context, agentID, workflowID string, params LinkAgentParams) (*AgentWorkflowLinkResponse, error) {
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

// UnlinkWorkflow removes a workflow-agent link.
func (r *AgentResource) UnlinkWorkflow(ctx context.Context, agentID, workflowID string) (json.RawMessage, error) {
	return r.client.Delete(ctx, fmt.Sprintf("/v1/workflows/%s/agents/%s", workflowID, agentID))
}

// ListWorkflows lists workflows linked to an agent.
func (r *AgentResource) ListWorkflows(ctx context.Context, agentID string) ([]AgentWorkflowListItem, error) {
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

// uploadFile performs a multipart file upload.
func uploadFile(client *HTTPClient, ctx context.Context, path, filePath, fieldName string) (json.RawMessage, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	go func() {
		part, err := writer.CreateFormFile(fieldName, filepath.Base(filePath))
		if err != nil {
			pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(part, f); err != nil {
			pw.CloseWithError(err)
			return
		}
		pw.CloseWithError(writer.Close())
	}()

	reqURL := client.config.BaseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, pr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+client.config.APIKey)
	req.Header.Set("User-Agent", client.userAgent)
	for k, v := range client.config.Headers {
		req.Header.Set(k, v)
	}

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, &ConnectionError{BessAIError: BessAIError{Message: err.Error()}}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var bodyMap map[string]interface{}
	if len(body) > 0 {
		_ = json.Unmarshal(body, &bodyMap)
	}
	if bodyMap == nil {
		bodyMap = make(map[string]interface{})
	}
	if err := raiseForStatus(resp.StatusCode, bodyMap); err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}
