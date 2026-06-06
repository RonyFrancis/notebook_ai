package llm

import "context"

// Client is the interface for LLM operations.
type Client interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
	GenerateCompletion(ctx context.Context, prompt string) (string, error)
	HealthCheck() error
	Close()
}
