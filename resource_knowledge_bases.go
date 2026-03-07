package bessai

import (
	"context"
	"encoding/json"
	"fmt"
)

// KnowledgeBasesResource provides methods for knowledge bases.
type KnowledgeBasesResource struct {
	client *HTTPClient
}

// Create creates a new knowledge base.
func (r *KnowledgeBasesResource) Create(ctx context.Context, params KnowledgeBaseCreateParams) (*KnowledgeBase, error) {
	raw, err := r.client.Post(ctx, "/v1/knowledge-bases", params)
	if err != nil {
		return nil, err
	}
	var out KnowledgeBase
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List retrieves knowledge bases with pagination.
func (r *KnowledgeBasesResource) List(ctx context.Context, skip, limit int) ([]KnowledgeBase, error) {
	params := map[string]string{
		"skip":  intToStr(skip),
		"limit": intToStr(limit),
	}
	raw, err := r.client.Get(ctx, "/v1/knowledge-bases", stripEmpty(params))
	if err != nil {
		return nil, err
	}
	var out []KnowledgeBase
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get retrieves a single knowledge base.
func (r *KnowledgeBasesResource) Get(ctx context.Context, kbID string) (*KnowledgeBase, error) {
	raw, err := r.client.Get(ctx, fmt.Sprintf("/v1/knowledge-bases/%s", kbID), nil)
	if err != nil {
		return nil, err
	}
	var out KnowledgeBase
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a knowledge base.
func (r *KnowledgeBasesResource) Delete(ctx context.Context, kbID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/knowledge-bases/%s", kbID))
	return err
}

// UploadDocument uploads a document to a knowledge base.
func (r *KnowledgeBasesResource) UploadDocument(ctx context.Context, kbID, filePath string) (*Document, error) {
	raw, err := uploadFile(r.client, ctx, fmt.Sprintf("/v1/knowledge-bases/%s/documents", kbID), filePath, "file")
	if err != nil {
		return nil, err
	}
	var out Document
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDocument removes a document from a knowledge base.
func (r *KnowledgeBasesResource) DeleteDocument(ctx context.Context, kbID, documentID string) error {
	_, err := r.client.Delete(ctx, fmt.Sprintf("/v1/knowledge-bases/%s/documents/%s", kbID, documentID))
	return err
}
