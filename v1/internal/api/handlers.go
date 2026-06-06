package api

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"go-rag-backend/v1/internal/chunker"
	"go-rag-backend/v1/internal/llm"
	"go-rag-backend/v1/internal/loader"
	"go-rag-backend/v1/internal/vectorstore"
	"go-rag-backend/v1/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// App holds the dependencies for the API.
type App struct {
	Chunker     *chunker.Splitter
	Ollama      *llm.OllamaClient
	VectorStore vectorstore.Store
}

// UploadRequest handles file uploads.
// UploadHandler handles file uploads.
func (a *App) UploadHandler(c *gin.Context) {
	log.Println("Received upload request")

	// 0. Health Check
	if err := a.Ollama.HealthCheck(); err != nil {
		log.Printf("Health check failed: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": fmt.Sprintf("AI Service Unavailable: %v", err)})
		return
	}

	// 1. File Upload
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		log.Printf("Failed to get file from form: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}
	defer file.Close()

	log.Printf("Processing file: %s, Size: %d", header.Filename, header.Size)

	// Validation
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".pdf" {
		log.Printf("Invalid file extension: %s", ext)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only PDF files are allowed"})
		return
	}

	// Size limit (e.g., 10MB)
	const MaxUploadSize = 10 * 1024 * 1024
	if header.Size > MaxUploadSize {
		log.Printf("File too large: %d", header.Size)
		c.JSON(http.StatusBadRequest, gin.H{"error": "File too large (max 10MB)"})
		return
	}

	// 2. Load PDF Text
	log.Println("Loading PDF content...")
	content, err := loader.LoadPDFFromReader(file, header.Size)
	if err != nil {
		log.Printf("Failed to load PDF: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to load PDF: %v", err)})
		return
	}
	log.Printf("PDF loaded. Content length: %d chars", len(content))

	if len(content) == 0 {
		log.Println("PDF content is empty")
		c.JSON(http.StatusBadRequest, gin.H{"error": "PDF content could not be extracted or is empty"})
		return
	}

	docID := uuid.New().String()
	
	// 3. Chunk Text
	log.Println("Chunking text...")
	textChunks := a.Chunker.SplitText(content)
	log.Printf("Generated %d chunks", len(textChunks))
	
	var chunks []models.Chunk
	for i, text := range textChunks {
		// 4. Generate Embeddings
		log.Printf("Embedding chunk %d/%d (%d chars)...", i+1, len(textChunks), len(text))
		embedding, err := a.Ollama.GenerateEmbedding(text)
		if err != nil {
			log.Printf("Failed to generate embedding for chunk %d: %v", i, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate embedding: %v", err)})
			return
		}

		chunks = append(chunks, models.Chunk{
			ID:         uuid.New().String(),
			DocumentID: docID,
			Content:    text,
			Embedding:  embedding,
			Metadata:   models.Metadata{}, 
		})
	}

	// 5. Store Chunks
	log.Println("Storing chunks in vector store...")
	if err := a.VectorStore.Add(chunks); err != nil {
		log.Printf("Failed to store chunks: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to store chunks: %v", err)})
		return
	}

	log.Println("Upload processing complete.")
	c.JSON(http.StatusOK, gin.H{
		"message":     "File processed successfully",
		"document_id": docID,
		"chunks":      len(chunks),
	})
}

// QueryRequest defines the expected JSON body for queries.
type QueryRequest struct {
	Query string `json:"query" binding:"required"`
}

// QueryHandler handles user queries.
func (a *App) QueryHandler(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Query request binding failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request body: %v", err)})
		return
	}

	log.Printf("Processing query: %s", req.Query)

	// 0. Health Check for AI Service
	if err := a.Ollama.HealthCheck(); err != nil {
		log.Printf("Ollama health check failed: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI Service is currently unavailable"})
		return
	}

	// 1. Embed Query
	log.Println("Embedding query...")
	embedding, err := a.Ollama.GenerateEmbedding(req.Query)
	if err != nil {
		log.Printf("Failed to embed query: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to vectorize your query"})
		return
	}
	log.Printf("Query vectorized. Dimension: %d", len(embedding))

	// 2. Search Vector Store
	log.Println("Searching vector store...")
	results, err := a.VectorStore.Search(embedding, 5) // Top 5
	if err != nil {
		log.Printf("Vector search error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Search failed due to an internal error"})
		return
	}
	log.Printf("Search completed with %d hits", len(results))

	// 3. Construct Context
	context := ""
	if len(results) == 0 {
		log.Println("No relevant context found for query")
		// We could still proceed, letting the LLM answer from its internal knowledge,
		// or explicitly tell it there's no context.
		context = "No relevant context found in the uploaded documents."
	} else {
		for _, res := range results {
			context += fmt.Sprintf("[Score: %.4f] %s\n---\n", res.Score, res.Chunk.Content)
		}
	}

	// 4. Generate Answer
	log.Println("Sending request to LLM (llama3)...")
	prompt := fmt.Sprintf("Answer the question based strictly on the following context. If the answer isn't in the context, say you don't know.\n\nContext:\n%s\n\nQuestion: %s", context, req.Query)
	
	answer, err := a.Ollama.GenerateCompletion(prompt)
	if err != nil {
		log.Printf("LLM generation failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate answer from the AI model"})
		return
	}
	log.Println("LLM response received successfully")

	c.JSON(http.StatusOK, gin.H{
		"answer":  answer,
		"context": results,
	})
}

// SetupRouter initializes the Gin router.
func SetupRouter(app *App) *gin.Engine {
	r := gin.Default()
	
    // CORS middleware (simplified)
    r.Use(func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Next()
    })

	r.POST("/upload", app.UploadHandler)
	r.POST("/query", app.QueryHandler)

	return r
}
