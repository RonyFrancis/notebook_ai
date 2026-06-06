package main

import (
	"log"
	"os"

	"go-rag-backend/v1/internal/api"
	"go-rag-backend/v1/internal/chunker"
	"go-rag-backend/v1/internal/llm"
	"go-rag-backend/v1/internal/vectorstore"
)

func main() {
	// Configuration (Envs)
	ollamaBaseURL := os.Getenv("OLLAMA_BASE_URL")
	if ollamaBaseURL == "" {
		ollamaBaseURL = "http://localhost:11434"
	}

	embeddingModel := os.Getenv("EMBEDDING_MODEL")
	if embeddingModel == "" {
		embeddingModel = "qwen3-embedding:4b" // As per requirements
	}

	llmModel := os.Getenv("LLM_MODEL")
	if llmModel == "" {
		llmModel = "deepseek-r1:1.5b"
	}

	serverPort := os.Getenv("PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	// Initialize Components
	log.Println("Initializing components...")

	// 1. Chunker
	textChunker := chunker.NewRecursiveSplitter(1000, 200)

	// 2. Vector Store
	store := vectorstore.NewMemoryStore()

	// 3. Ollama Client
	ollama := llm.NewOllamaClient(ollamaBaseURL, embeddingModel, llmModel)

	// 4. API App
	app := &api.App{
		Chunker:     textChunker,
		Ollama:      ollama,
		VectorStore: store,
	}

	// Setup Router
	router := api.SetupRouter(app)

	// Start Server
	log.Printf("Server starting on port %s...", serverPort)
	if err := router.Run(":" + serverPort); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
