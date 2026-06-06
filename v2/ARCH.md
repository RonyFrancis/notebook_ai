# 🏗️ Architecture & Onboarding Guide (ARCH.md)

Welcome to the **NotebookLLM Clone Backend** project! This guide is designed to help you quickly build a mental model of how the application is structured, how data flows through it, and where the core business logic resides.

---

## 1. 🌟 Application Overview

This application serves as the Retrieval-Augmented Generation (RAG) backend for a NotebookLLM clone. Its primary objective is to allow users to upload PDF documents, extract their textual content, index them semantically, and then ask questions that are answered strictly using context from those documents.

### Core Domain Logic:
1. **Document Ingestion (ETL):** Ingesting a PDF document, stripping or handling decryption errors, and parsing it into raw text.
2. **Text Chunking:** Recursively splitting large blocks of text into smaller, overlapping segments so semantic context is preserved without exceeding LLM context window/embedding limits.
3. **Embedding Generation:** Transforming text chunks into high-dimensional vector representations using an embedding model.
4. **Vector Storage:** Storing and indexing text embeddings for fast similarity retrieval.
5. **Retrieval & Question-Answering (RAG):** Embedding a user's natural language query, performing a cosine similarity search against the stored document vectors, crafting a prompt using the matching context, and querying an LLM to generate a precise response.

### Tech Stack:
* **Language:** Go (Golang)
* **Web Framework:** Gin Gonic (`github.com/gin-gonic/gin`)
* **AI/LLM SDK:** Google Generative AI SDK (`github.com/google/generative-ai-go/genai`)
* **PDF Processing:** `pdfcpu` (for PDF optimization and potential decryption) and `github.com/dslipak/pdf` (for plain text extraction)
* **Models Utilized:** `gemini-embedding-2` (Embeddings) and `gemini-3.5-flash` (Conversational Completion)

---

## 2. 📂 Directory Structure

Below is a high-level view of the codebase layout. 

```
.
├── cmd/
│   └── server/
│       └── main.go         # Entry point: parses configuration, initializes services, starts server
├── internal/
│   ├── api/
│   │   ├── handlers.go     # Gin HTTP route controllers, CORS middleware, API handlers
│   │   └── cors_test.go    # Unit tests validating CORS and API handler routing
│   ├── chunker/
│   │   └── chunker.go      # Recursive character splitter logic for document segmenting
│   ├── llm/
│   │   ├── client.go       # Core interface definition (llm.Client) for LLM operations
│   │   ├── gemini_client.go # Implementation of llm.Client using Google Gemini API
│   │   └── ollama_client.go # Implementation of llm.Client using local Ollama models
│   ├── loader/
│   │   └── pdf_loader.go   # PDF decryption (via pdfcpu) and text parsing (via dslipak/pdf)
│   └── vectorstore/
│       └── memory_store.go # In-memory vector database with Cosine Similarity math
└── pkg/
    └── models/
        └── models.go       # Global domain models (Document, Chunk, SearchResult, Metadata)
```

---

## 3. 🔭 High-Level Design (HLD)

The application follows a **Modular Monolithic / Component-Based Architecture** where features are partitioned into isolated components (`chunker`, `loader`, `vectorstore`, `llm`). These components communicate through clean interfaces, decoupling the high-level business logic from specific API clients or database implementations.

```mermaid
graph TD
    Client[Web Frontend Client] <-->|JSON / Multipart Form| API[API Routing Layer: Gin Gonic]
    
    subgraph Backend Core (Go RAG Server)
        API -->|1. Parse PDF| Loader[PDF Loader]
        API -->|2. Split Text| Chunker[Text Chunker]
        API -->|3. Store Vectors & Search| VStore[In-Memory Vector Store]
        API -->|4. Generate Embeddings & Answers| LLM[LLM Client Wrapper]
    end

    subgraph External Services
        LLM <-->|HTTPS API Calls| Gemini[Google Gemini API]
    end

    style Backend Core fill:#f9f,stroke:#333,stroke-width:2px
    style External Services fill:#bbf,stroke:#333,stroke-width:2px
```

---

## 4. 🔬 Low-Level Design (LLD)

### Key Modules & Interfaces

1. **`llm.Client`** ([client.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/llm/client.go)):
   Defines the contract for interacting with Language Models and Embeddings. 
   ```go
   type Client interface {
       GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
       GenerateCompletion(ctx context.Context, prompt string) (string, error)
       HealthCheck() error
       Close()
   }
   ```
2. **`vectorstore.Store`** ([memory_store.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/vectorstore/memory_store.go)):
   Defines the vector database operations for inserting chunks and searching via a target query vector.
   ```go
   type Store interface {
       Add(chunks []models.Chunk) error
       Search(queryEmbedding []float32, topK int) ([]models.SearchResult, error)
   }
   ```
3. **`api.App`** ([handlers.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/api/handlers.go)):
   A dependency injection container holding components that handlers require. It decouples HTTP controllers from concrete component initializations.
   ```go
   type App struct {
       Chunker     *chunker.Splitter
       LLM         llm.Client
       VectorStore vectorstore.Store
   }
   ```

### Design Patterns in Use
* **Dependency Injection (DI):** Instantiated components are passed down from `main.go` into the `api.App` struct upon system initialization.
* **Strategy Pattern:** The client interface (`llm.Client`) allows the application to swap between the remote `GeminiClient` and a local `OllamaClient` seamlessly without modifying the ingestion or retrieval logic.
* **Facade / Adapter:** The `llm.GeminiClient` acts as an adapter around the official Google Generative AI SDK, simplifying its API surface to match the internal domain requirements.

---

## 5. 🌊 Data Flow

This diagram illustrates the two main request sequences in the system.

### A. Document Upload & Ingestion Path (`/upload`)
```mermaid
sequenceDiagram
    autonumber
    actor User as Client Application
    participant API as api.UploadHandler
    participant Loader as loader.LoadPDFFromReader
    participant Chunker as chunker.Splitter
    participant LLM as llm.GeminiClient
    participant Store as vectorstore.MemoryStore

    User->>API: POST /upload (with PDF multipart file)
    API->>Loader: Parse PDF bytes
    Loader-->>API: Return raw text
    API->>Chunker: SplitText(rawText)
    Chunker-->>API: Return text chunks ([]string)
    loop For each text chunk
        API->>LLM: GenerateEmbedding(chunkText)
        LLM-->>API: Return embedding vector ([]float32)
    end
    API->>Store: Add(chunks with embeddings)
    Store-->>API: Success
    API-->>User: HTTP 200 (Success, Document ID, Chunk Count)
```

### B. User Query & Retrieval Path (`/query`)
```mermaid
sequenceDiagram
    autonumber
    actor User as Client Application
    participant API as api.QueryHandler
    participant LLM as llm.GeminiClient
    participant Store as vectorstore.MemoryStore

    User->>API: POST /query {"query": "What is Node?"}
    API->>LLM: GenerateEmbedding("What is Node?")
    LLM-->>API: Return query vector ([]float32)
    API->>Store: Search(queryVector, TopK=5)
    Store-->>API: Return matching chunks (with similarity scores)
    Note over API: Build Prompt: strictly match query against retrieved chunks
    API->>LLM: GenerateCompletion(constructedPrompt)
    LLM-->>API: Return response text
    API-->>User: HTTP 200 {"answer": "...", "context": [...]}
```

---

## 6. ⚙️ Control Flow (Execution Lifecycle)

### Startup Sequence
When `cmd/server/main.go` execution begins:
1. **Load Environment Variables:** Fetches the `GEMINI_API_KEY`, optional custom model choices (`EMBEDDING_MODEL` / `LLM_MODEL`), and `PORT` settings.
2. **Component Instantiation:**
   * Creates a `chunker.NewRecursiveSplitter` config.
   * Creates an empty `vectorstore.NewMemoryStore` instance.
   * Connects to the external Gemini client via `llm.NewGeminiClient`.
3. **Dependency Assembly:** Binds the instantiated components into the `api.App` pointer.
4. **Router Configuration:** Initializes the Gin engine via `api.SetupRouter()`, loading the custom CORS middleware and registering `/upload` and `/query`.
5. **Listen and Serve:** Starts listening on the configured port.

### Request Lifecycle
1. **Routing:** Incoming request matching `/upload` or `/query` enters the router.
2. **Middleware:** Custom CORS middleware evaluates headers (responds instantly if `OPTIONS` request).
3. **Controller Execution:** Handlers bind JSON or parse forms, performing basic validation (e.g. checking `.pdf` extension or max size).
4. **Execution Pipeline:** Business logic components are invoked sequentially.
5. **Response Writing:** Output serialized to JSON via `c.JSON()` with appropriate HTTP status codes.

---

## 7. 🧠 Beginner's Mental Model & Pro-Tips

### Where to Start Reading:
1. Open [main.go](file:///c:/Go/work/python/notebookllm_clone/v2/cmd/server/main.go) to see how the system is put together.
2. Review [handlers.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/api/handlers.go) to check out the exact step-by-step pipeline execution for uploads and queries.
3. Peek at [memory_store.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/vectorstore/memory_store.go) to understand the vector similarity math.

### ⚠️ Gotchas to Keep in Mind:
* **The Ephemeral Vector Store:** The database is stored completely in-memory inside the `MemoryStore` struct slice. **If you restart the server, all uploaded document data and embeddings are wiped.**
* **The Diagnostic Code in `UploadHandler`:** Inside [handlers.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/api/handlers.go), you will find a diagnostic helper function named `cleanPDFReader()` that references a hardcoded Windows filepath (`C:\Users\hp\Downloads\Node.js-Design-Patterns.pdf`). While it runs on initialization during uploads, it is a development diagnostic mechanism. Make sure you don't break this path or fail to mock it in test environments if not running on the local host machine!
* **Recursive Chunker Overlap:** The recursive character splitter in [chunker.go](file:///c:/Go/work/python/notebookllm_clone/v2/internal/chunker/chunker.go) uses a sliding partition strategy. However, if a single split exceeds the `ChunkSize`, it continues descending into finer delimiters (`\n`, ` `, and eventually character-by-character splits) to maintain size constraints.
