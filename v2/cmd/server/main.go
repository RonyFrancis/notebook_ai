package main

import (
	"context"
	"log"
	"os"

	"go-rag-backend/v2/internal/api"
	"go-rag-backend/v2/internal/chunker"
	"go-rag-backend/v2/internal/llm"
	"go-rag-backend/v2/internal/vectorstore"
)

func main() {
	// Configuration (Envs)
	os.Setenv("GEMINI_API_KEY", "AIzaSyAjViSU8pdAJ6dZigHteTxpFUPZPHmM2F0")
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable is required")
	}

	embeddingModel := os.Getenv("EMBEDDING_MODEL")
	if embeddingModel == "" {
		embeddingModel = "gemini-embedding-2" // Verified working model name
	}

	llmModel := os.Getenv("LLM_MODEL")
	if llmModel == "" {
		llmModel = "gemini-3.5-flash" // Verified working model name
	}

	serverPort := os.Getenv("PORT")
	if serverPort == "" {
		serverPort = "8081"
	}

	// Initialize Components
	log.Println("Initializing components...")
	ctx := context.Background()

	// 1. Chunker
	textChunker := chunker.NewRecursiveSplitter(1000, 200)

	// 2. Vector Store
	store := vectorstore.NewMemoryStore()

	// 3. Gemini Client
	gemini, err := llm.NewGeminiClient(ctx, apiKey, embeddingModel, llmModel)
	if err != nil {
		log.Fatalf("Failed to initialize Gemini client: %v", err)
	}
	defer gemini.Close()

	// 4. API App
	app := &api.App{
		Chunker:     textChunker,
		LLM:         gemini,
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
