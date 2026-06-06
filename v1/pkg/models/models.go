package models

// Document represents an uploaded document.
type Document struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Content   string `json:"content"`
	CreatedAt int64  `json:"created_at"`
}

// Chunk represents a segment of text from a document.
type Chunk struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	Content    string    `json:"content"`
	Embedding  []float32 `json:"embedding"`
	Metadata   Metadata  `json:"metadata"`
}

// Metadata stores additional info about the chunk.
type Metadata struct {
	PageNumber int `json:"page_number"`
	StartChar  int `json:"start_char"`
	EndChar    int `json:"end_char"`
}

// SearchResult represents a single result from a vector search.
type SearchResult struct {
	Chunk      Chunk   `json:"chunk"`
	Score      float32 `json:"score"`
	DocumentID string  `json:"document_id"`
}
