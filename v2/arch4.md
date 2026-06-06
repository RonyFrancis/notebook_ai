# Go Local RAG Backend - Onboarding & Architecture Guide (arch4.md)

## 1. System High-Level Architecture

### Architecture Pattern: Layered Architecture (Service-Oriented Monolith)
This application follows a **Layered Architecture** pattern. It is structured to separate concerns into distinct layers:
1.  **Transport/API Layer (`internal/api`):** Handles HTTP requests, routing, and JSON parsing/serialization.
2.  **Service/Business Logic Layer (`internal/chunker`, `internal/llm`, `internal/loader`):** Contains the core RAG (Retrieval-Augmented Generation) logic, such as document parsing, text splitting, and AI model interactions.
3.  **Data Access/Storage Layer (`internal/vectorstore`):** Manages the persistence and retrieval of semantic data (embeddings).
4.  **Domain Model Layer (`pkg/models`):** Provides shared, agnostic data structures used by all layers.

**Why this pattern?**
This pattern is ideal for this project because it decouples the *how* (e.g., using Gin for HTTP or Ollama for AI) from the *what* (e.g., indexing a document or querying context). This makes the codebase highly modular, allowing a developer to swap out the vector store implementation or the LLM provider with minimal impact on the rest of the system.

### System Component Diagram

```mermaid
graph TD
    User[User/Client] -->|HTTP POST /upload| API[API Layer: Gin Handlers]
    User -->|HTTP POST /query| API
    
    subgraph "Business Logic Layer"
        API -->|1. Raw Bytes| Loader[PDF Loader]
        Loader -->|2. Text Content| Chunker[Recursive Chunker]
        Chunker -->|3. Text Chunks| EmbeddingGen[Embedding Service]
        EmbeddingGen -->|4. Text Chunks| VectorStore[Vector Store]
        
        API -->|5. Query String| QueryEmbed[Query Embedding Service]
        QueryEmbed -->|6. Query Vector| VectorStore
        VectorStore -->|7. Top-K Results| API
        
        API -->|8. Prompt + Context| LLM[LLM Completion Service]
    end
    
    subgraph "External/Local Dependencies"
        EmbeddingGen <-->|Embeddings| AI_Embed[Ollama/Gemini: Embedding Model]
        LLM <-->|Inference| AI_LLM[Ollama/Gemini: LLM]
        VectorStore --- Memory[(In-Memory Store)]
    end
```

---

## 2. Directory Structure & Codebase Navigation

### Visual Tree
```text
go-rag-backend/v2/
├── cmd/
│   ├── diag/             # CLI diagnostic tools (e.g., listing Gemini models)
│   └── server/           # Main application entry point
├── internal/
│   ├── api/              # API transport layer: routes, handlers, and CORS
│   ├── chunker/          # Text processing: recursive text splitting logic
│   ├── llm/              # AI abstraction: Ollama and Gemini clients
│   ├── loader/           # File processing: PDF text extraction
│   └── vectorstore/      # Data access: in-memory semantic storage
├── pkg/
│   └── models/           # Shared domain models and data structures
├── go.mod                # Project dependencies
└── README.md             # Project overview and setup instructions
```

### Folder-by-Folder Guide

*   **`cmd/`**: Contains the command-line entry points. `cmd/server/` is the primary service, while `cmd/diag/` contains utility tools for testing connections to AI providers.
*   **`internal/api/`**: This is the interface to the outside world. It uses the Gin web framework to define API endpoints and contains the logic for handling incoming HTTP requests.
*   **`internal/chunker/`**: Responsible for the "Chunking" part of RAG. It contains the logic to break large text bodies into smaller, overlapping segments to maintain context during embedding.
*   **`internal/llm/`**: The gateway to Artificial Intelligence. This folder contains the client implementations for interacting with various LLM providers (like Gemini and Ollama) for both generating text and creating embeddings.
*   **`internal/loader/`**: Handles the ingestion of raw files. Specifically, it manages the logic for parsing PDF files and converting them into plain text.
*   **`internal/vectorstore/`**: Implements the semantic memory of the application. It manages how text embeddings are stored in memory and how similarity searches are performed.
*   **`pkg/models/`**: The "Source of Truth" for data structures. It contains the core objects (like `Chunk` and `SearchResult`) used by every other layer to ensure type safety and consistency.

---

## 3. Data Models & State Representation

### Data Models

| Entity | Field | Type | Description |
| :--- | :--- | :--- | :--- |
| **`Chunk`** | `ID` | `string` | Unique identifier for the text segment. |
| | `DocumentID` | `string` | Reference to the parent document. |
| | `Content` | `string` | The actual text content. |
| | `Embedding` | `[]float32` | The vector representation. |
| | `Metadata` | `Metadata` | Page/Char offsets. |
| **`Metadata`** | `PageNumber` | `int` | The PDF page number. |
| | `StartChar` | `int` | Character offset start. |
| | `EndChar` | `int` | Character offset end. |
| **`SearchResult`**| `Chunk` | `Chunk` | The matched data chunk. |
| | `Score` | `float32` | Cosine similarity score. |

### Entity-Relationship Diagram

```mermaid
erDiagram
    DOCUMENT ||--o{ CHUNK : "is split into"
    CHUNK ||--|| METADATA : "contains"
    CHUNK ||--o{ SEARCH_RESULT : "is found in"

    DOCUMENT {
        string id PK
        string filename
        string content
        int64 created_at
    }

    CHUNK {
        string id PK
        string document_id FK
        string content
        float32[] embedding
    }

    METADATA {
        int page_number
        int start_char
        int end_char
    }

    SEARCH_RESULT {
        float32 score
        string document_id
    }
```

---

## 4. Critical Workflows & Data Flows

### Workflow 1: Document Ingestion Pipeline (The "Upload" Flow)
**Goal:** Convert a physical PDF into searchable semantic vectors.

**Step-by-Step Traversal:**
1.  `api.UploadHandler` (`internal/api/handlers.go`): Receives the multipart form request and validates the file.
2.  `loader.LoadPDFFromReader` (`internal/loader/pdf_loader.go`): Extracts raw text from the PDF bytes.
3.  `chunker.SplitText` (`internal/chunker/chunker.go`): Breaks the large text into smaller `textChunks`.
4.  `llm.GenerateEmbedding` (`internal/llm/ollama_client.go`): For each chunk, sends text to the AI model to get a `[]float32` vector.
5.  `vectorstore.Add` (`internal/vectorstore/memory_store.go`): Appends the `models.Chunk` objects to the internal slice.

**Sequence Diagram:**
```mermaid
sequenceDiagram
    participant Client
    participant API as API Handler
    participant L as PDF Loader
    participant C as Chunker
    participant E as Embedding Service
    participant VS as Vector Store

    Client->>+API: POST /upload (File)
    API->>+L: LoadPDFFromReader(file)
    L-->>-API: rawText
    API->>+C: SplitText(rawText)
    C-->>-API: []string (chunks)
    loop For Each Chunk
        API->>+E: GenerateEmbedding(text)
        E-->>-API: []float32 (vector)
        API->>+VS: Add(Chunk{text, vector})
        VS-->>-API: error/nil
    end
    API-->>-Client: 200 OK (document_id, chunks)
```

### Workflow 2: Semantic Query & Retrieval (The "Query" Flow)
**Goal:** Retrieve relevant information and generate a human-readable answer.

**Step-by-Step Traversal:**
1.  `api.QueryHandler` (`internal/api/handlers.go`): Receives the JSON query.
2.  `llm.GenerateEmbedding` (`internal/llm/ollama_client.go`): Converts the user's text query into a vector.
3.  `vectorstore.Search` (`internal/vectorstore/memory_store.go`): Performs cosine similarity between the query vector and all stored chunk vectors.
4.  `llm.GenerateCompletion` (`internal/llm/ollama_client.go`): Takes the original query + retrieved chunk text and sends them as a prompt to the LLM.

**Sequence Diagram:**
```mermaid
sequenceDiagram
    participant Client
    participant API as API Handler
    participant E as Embedding Service
    participant VS as Vector Store
    participant LLM as LLM Service

    Client->>+API: POST /query ({"query": "..."})
    API->>+E: GenerateEmbedding(query)
    E-->>-API: queryVector
    API->>+VS: Search(queryVector, topK)
    VS-->>-API: []SearchResult (top matches)
    API->>+LLM: GenerateCompletion(Prompt + Context)
    LLM-->>-API: string (answer)
    API-->>-Client: 200 OK (answer, context)
```

### Workflow 3: AI Service Health Check
**Goal:** Prevent processing errors by ensuring the AI provider is reachable.

**Step-by-Step Traversal:**
1.  `api.UploadHandler` or `api.QueryHandler` (`internal/api/handlers.go`): Triggers the check.
2.  `llm.HealthCheck` (`internal/llm/ollama_client.go`): Performs a lightweight request to the AI provider.

**Sequence Diagram:**
```mermaid
sequenceDiagram
    participant API as API Handler
    participant LLM as AI Client
    participant Provider as AI Provider (Ollama/Gemini)

    API->>+LLM: HealthCheck()
    LLM->>+Provider: Lightweight Request
    Provider-->>-LLM: Success/Error
    LLM-->>-API: error/nil
    alt error != nil
        API-->>API: Return 503 Service Unavailable
    else error == nil
        API->>API: Continue normal processing
    end
```

---

## 5. Core API Endpoints & Business Logic Deep-Dive

### `POST /upload`
*   **Functional Purpose:** Ingests a PDF document, transforms it into searchable semantic chunks, and stores them in memory.
*   **Input/Output Contract:**
    *   **Input:** `multipart/form-data` with key `file` (PDF file).
    *   **Output:** `200 OK` with `{"message": string, "document_id": string, "chunks": int}`.
*   **Internal Service Logic:**
    1.  **Validation:** Ensures file is present, extension is `.pdf`, and size is $\le 10$MB.
    2.  **Parsing:** `loader.LoadPDFFromReader` parses the file stream to extract all text.
    3.  **Segmentation:** `chunker.SplitText` applies recursive splitting to create chunks (default size 1000, overlap 200).
    4.  **Vectorization:** Iterates through chunks; for each, calls the AI service to obtain a high-dimensional vector embedding.
    5.  **Persistence:** Creates `models.Chunk` instances and adds them to the `vectorstore.MemoryStore`.

### `POST /query`
*   **Functional Purpose:** Performs a semantic search across all indexed documents and uses an LLM to synthesize an answer.
*   **Input/Output Contract:**
    *   **Input:** `application/json` with `{"query": "string"}`.
    *   **Output:** `200 OK` with `{"answer": "string", "context": []SearchResult}`.
*   **Internal Service Logic:**
    1.  **Request Binding:** Validates the JSON body structure.
    2.  **Vectorization:** Converts the raw query string into a vector using the same embedding model used during ingestion.
    3.  **Similarity Search:** Uses **Cosine Similarity** in `vectorstore.Search` to find the top 5 most mathematically similar chunks.
    4.  **Context Assembly:** Aggregates the text content from the retrieved chunks into a single string block.
    5.  **Prompt Engineering:** Constructs a prompt: `"Answer the question based strictly on the following context... [Context] ... [Question]"`.
    6.  **Generation:** Sends the prompt to the LLM (e.g., `llama3`) and returns the generated text.

---

## 6. Local Setup, Commands, & Smoke Testing

### Local Infrastructure
*   **Go Runtime:** Version 1.22 or higher.
*   **Ollama:** Must be running locally (default port `11434`).
    *   Required Models: `qwen3-embedding:4b` and `llama3`.
*   **Gemini API Key:** Required if using the Gemini provider (set via `GEMINI_API_KEY` env var).

### Essential Commands
*   **Start the Backend:**
    ```bash
    go run cmd/server/main.go
    ```
*   **Install Dependencies:**
    ```bash
    go mod tidy
    ```
*   **Run Diagnostics (CLI):**
    ```bash
    go run cmd/diag/main.go
    ```

### Verification (Smoke Test)
Follow these three steps to verify your installation:
1.  **Start the Server:** Run `go run cmd/server/main.go` and ensure you see `Server starting on port 8081...`.
2.  **Upload a Document:** In a new terminal, run:
    ```bash
    curl -X POST http://localhost:8081/upload -F "file=@/path/to/your/test.pdf"
    ```
    *Confirm you receive a `200 OK` with a `document_id`.*
3.  **Query the Document:** Run:
    ```bash
    curl -X POST http://localhost:8081/query -H "Content-Type: application/json" -d '{"query": "What is this document about?"}'
    ```
    *Confirm you receive a JSON response containing an `answer`.*
