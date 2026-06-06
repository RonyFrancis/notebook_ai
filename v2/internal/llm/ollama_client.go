package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

// OllamaClient handles communication with the Ollama API.
type OllamaClient struct {
	BaseURL        string
	EmbeddingModel string
	CompletionModel string
	HTTPClient     *http.Client
}

// NewOllamaClient creates a new client.
func NewOllamaClient(baseURL, embeddingModel, completionModel string) *OllamaClient {
	return &OllamaClient{
		BaseURL:         baseURL,
		EmbeddingModel:  embeddingModel,
		CompletionModel: completionModel,
		HTTPClient:      &http.Client{
            Timeout: 300 * time.Second, // 5 minutes timeout for slow local embeddings
        },
	}
}

// HealthCheck verifies if Ollama is reachable.
func (c *OllamaClient) HealthCheck() error {
    resp, err := c.HTTPClient.Get(c.BaseURL + "/api/tags")
    if err != nil {
        return fmt.Errorf("ollama is not reachable: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("ollama returned status: %s", resp.Status)
    }
    return nil
}

// GenerateEmbedding generates an embedding for the given text.
func (c *OllamaClient) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	reqBody, err := json.Marshal(map[string]interface{}{
		"model":  c.EmbeddingModel,
		"prompt": text,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/api/embeddings", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
        body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Embedding []float32 `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Embedding, nil
}

// GenerateCompletion generates a response for the given prompt.
func (c *OllamaClient) GenerateCompletion(ctx context.Context, prompt string) (string, error) {
	reqBody, err := json.Marshal(map[string]interface{}{
		"model":  c.CompletionModel,
		"prompt": prompt,
		"stream": false, // Disable streaming for simplicity
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/api/generate", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
        body, _ := ioutil.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama API error: %s - %s", resp.Status, string(body))
	}

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Response, nil
}

// Close is a no-op for OllamaClient but required for the interface.
func (c *OllamaClient) Close() {}
