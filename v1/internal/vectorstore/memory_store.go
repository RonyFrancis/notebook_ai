package vectorstore

import (
	"errors"
	"go-rag-backend/v1/pkg/models"
	"log"
	"math"
	"sort"
)

// Store interface for vector storage.
type Store interface {
	Add(chunks []models.Chunk) error
	Search(queryEmbedding []float32, topK int) ([]models.SearchResult, error)
}

// MemoryStore implements an in-memory vector store.
type MemoryStore struct {
	chunks []models.Chunk
}

// NewMemoryStore creates a new in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		chunks: []models.Chunk{},
	}
}

// Add adds chunks to the store.
func (s *MemoryStore) Add(chunks []models.Chunk) error {
	s.chunks = append(s.chunks, chunks...)
	return nil
}

// Search finds the most relevant chunks using cosine similarity.
func (s *MemoryStore) Search(queryEmbedding []float32, topK int) ([]models.SearchResult, error) {
	if len(s.chunks) == 0 {
		return []models.SearchResult{}, nil
	}

	results := make([]models.SearchResult, 0, len(s.chunks))

	for _, chunk := range s.chunks {
		score, err := cosineSimilarity(queryEmbedding, chunk.Embedding)
		if err != nil {
			log.Printf("Metric error for chunk %s: %v", chunk.ID, err)
			continue 
		}
		results = append(results, models.SearchResult{
			Chunk: chunk,
			Score: score,
			DocumentID: chunk.DocumentID,
		})
	}

	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Return top K
	if len(results) > topK {
		return results[:topK], nil
	}
	return results, nil
}

func cosineSimilarity(a, b []float32) (float32, error) {
	if len(a) != len(b) {
		return 0, errors.New("vector lengths do not match")
	}

	var dotProduct float32
	var normA float32
	var normB float32

	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0, nil
	}

	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB)))), nil
}
