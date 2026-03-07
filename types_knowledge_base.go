package bessai

// Document represents a document in a knowledge base.
type Document struct {
	ID            string `json:"id"`
	Filename      string `json:"filename,omitempty"`
	FileType      string `json:"file_type,omitempty"`
	FileSizeBytes *int   `json:"file_size_bytes,omitempty"`
	Status        string `json:"status,omitempty"`
	ChunkCount    *int   `json:"chunk_count,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
}

// KnowledgeBase represents a knowledge base.
type KnowledgeBase struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Documents   []Document `json:"documents,omitempty"`
	CreatedAt   string     `json:"created_at,omitempty"`
}

// KnowledgeBaseCreateParams creates a knowledge base.
type KnowledgeBaseCreateParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}
