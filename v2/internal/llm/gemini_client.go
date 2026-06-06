package llm

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// GeminiClient handles communication with the Google Gemini API.
type GeminiClient struct {
	APIKey         string
	EmbeddingModel string
	CompletionModel string
	Client         *genai.Client
}

// NewGeminiClient creates a new Gemini client.
func NewGeminiClient(ctx context.Context, apiKey, embeddingModel, completionModel string) (*GeminiClient, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &GeminiClient{
		APIKey:          apiKey,
		EmbeddingModel:  embeddingModel,
		CompletionModel: completionModel,
		Client:          client,
	}, nil
}

// GenerateEmbedding generates an embedding for the given text.
func (c *GeminiClient) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	model := c.Client.EmbeddingModel(c.EmbeddingModel)
	res, err := model.EmbedContent(ctx, genai.Text(text))
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	return res.Embedding.Values, nil
}

// GenerateCompletion generates a response for the given prompt.
func (c *GeminiClient) GenerateCompletion(ctx context.Context, prompt string) (string, error) {
	model := c.Client.GenerativeModel(c.CompletionModel)
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("failed to generate completion: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates returned")
	}

	// For simplicity, we just take the first candidate and its first part
	// In a real app, you might want more robust parsing
	part := resp.Candidates[0].Content.Parts[0]
	if text, ok := part.(genai.Text); ok {
		return string(text), nil
	}

	return "", fmt.Errorf("unexpected part type in response")
}

// HealthCheck verifies if Gemini client is initialized.
func (c *GeminiClient) HealthCheck() error {
	if c.Client == nil {
		return fmt.Errorf("gemini client is not initialized")
	}
	// Note: We could do a dummy call here, but for now we just check if the client exists.
	return nil
}

// Close closes the client.
func (c *GeminiClient) Close() {
	if c.Client != nil {
		c.Client.Close()
	}
}
