# Go Local RAG Backend - Architecture Document (arch3.md)

## 1. Project Overview

### Description
This project, **Go Local RAG Backend**, provides a production-ready backend service for a Retrieval-Augmented Generation (RAG) system. It's designed to run locally, leveraging Ollama for AI model inference. The core problem it solves is enabling efficient local document analysis and question answering by combining PDF processing, text chunking, embedding generation, and a large language model.

### Core Technologies
*   **Language:** Go (v1.24.0 confirmed)
*   **Web Framework:** Gin (`github.com/gin-gonic/gin`)
*   **AI Model Serving:** Ollama (with `qwen3-embedding:4b` for embeddings and `llama3` for generation)
*   **PDF Handling:**
    *   `github.com/dslipak/pdf`
    *   `github.com/pdfcpu/pdfcpu`
*   **UUID Generation:** `github.com/google/uuid`
*   **Google Generative AI Client:** `github.com/google/generative-ai-go` (potentially for future use or specific integration points, though Ollama is primary for RAG logic)
*   **Cloud:** Not explicitly mentioned, but designed for local execution. Deployment would typically involve containerization (Docker).

## 2. High-Level Design (HLD)

### Architecture Style
**Monolithic Backend Service with Local AI Components.**

The system is structured as a single Go application that exposes APIs for document upload and querying. It integrates with local instances of AI models (via Ollama) for embedding and text generation. This approach is chosen for simplicity and ease of local deployment, avoiding the complexity of distributed microservices for a single-purpose local tool.

### Component Diagram (Mermaid.js)

```mermaid
graph TD
    User[User] -->|Upload PDF| API[Go API (Gin)]
    User -->|Query| API
    
    subgraph Backend Service (Go Gin)
        API -->|Extract Text| Loader[PDF Loader]
        Loader -->|Raw Text| Chunker[Recursive Chunker]
        Chunker -->|Text Chunks| EmbeddingGen[Embedding Generation]
        
        EmbeddingGen -->|Embeddings| VectorStore[In-Memory Vector Store]
        
        API -->|Search Query| QueryEmbedding[Query Embedding]
        QueryEmbedding --> VectorStore
        VectorStore -->|Top K Chunks| API
        
        API -->|Context + Prompt| LLM[LLM Inference]
        LLM -->|Final Answer| API
    end
    
    subgraph Local AI (Ollama)
        EmbeddingGen -->|Model: qwen3-embedding:4b| EmbedModel[Embedding Model]
        LLM -->|Model: llama3| GenModel[LLM]
    end
```

**Explanation:**
*   **User:** Interacts with the backend via API calls.
*   **Go API (Gin):** The main backend application handling incoming requests for document uploads and queries.
*   **PDF Loader:** Responsible for reading and extracting text content from uploaded PDF files.
*   **Recursive Chunker:** Breaks down the extracted text into smaller, manageable chunks suitable for embedding.
*   **Embedding Generation:** Uses the specified Ollama embedding model (`qwen3-embedding:4b`) to convert text chunks into vector representations.
*   **In-Memory Vector Store:** Stores the generated embeddings. During queries, it performs similarity searches to find relevant chunks.
*   **Query Embedding:** Embeds the user's search query using the same embedding model.
*   **LLM Inference:** Uses the specified Ollama LLM (`llama3`) to generate a final answer based on the user's query and the retrieved context from the vector store.

## 3. Low-Level Design (LLD)

### Directory Structure
Based on common Go project structures and the observed files (`cmd/`, `internal/`, `pkg/`, `go.mod`), a likely directory structure is:

```
go-rag-backend/v2/
├── cmd/
│   └── server/
│       └── main.go           # Main application entry point
├── internal/
│   ├── api/                  # API handlers and routing
│   │   ├── handlers.go
│   │   └── routes.go
│   ├── chunker/
│   │   └── chunker.go        # Text chunking logic
│   ├── llm/
│   │   └── ollama_client.go  # Client for interacting with Ollama API
│   ├── loader/
│   │   └── pdf_loader.go     # PDF text extraction logic
│   ├── vectorstore/
│   │   └── memory_store.go   # In-memory vector store implementation
│   └── models/
│       └── models.go         # Data structures (if not in pkg)
├── pkg/
│   # Shared utility packages (e.g., config, utils)
├── vendor/
│   # Vendored dependencies (if using Go modules, this might not be present or used)
├── ARCH.md
├── arch2.md
├── arch3.md                # This documentation file
├── go.mod
├── go.sum
└── README.md
```

### Database Schema/Data Models

Since an in-memory vector store is used, there isn't a traditional relational database schema. The primary data structures managed are:

*   **Document:** Represents an uploaded document.
    *   `ID`: Unique identifier (e.g., UUID).
    *   `FilePath`: Path to the stored document (if persisted locally).
    *   `NumberOfChunks`: Count of text chunks generated.
    *   `CreatedAt`: Timestamp of upload.

*   **Text Chunk:** Represents a segment of text from a document, along with its vector embedding.
    *   `ID`: Unique identifier for the chunk.
    *   `DocumentID`: Reference to the parent Document.
    *   `Text`: The actual text content of the chunk.
    *   `Embedding`: Vector representation of the `Text`.
    *   `Metadata`: Additional information (e.g., page number, original offset).

*   **Query Context:** Used internally to hold retrieved information during a query.
    *   `ChunkID`: ID of the relevant text chunk.
    *   `Text`: The text of the chunk.
    *   `Score`: Similarity score from the vector store search.

**Note:** These are conceptual models. The exact implementation would be within `internal/vectorstore/memory_store.go` and potentially `internal/models/models.go` or `pkg/models/models.go`.

## 4. Workflows and Data Flows

### Critical User Journeys (Example: 2 critical journeys)

#### 1. PDF Upload and Indexing

This workflow describes how a user uploads a PDF, and the system processes it for later querying.

**Step-by-Step Description:**
1.  **User:** Initiates an HTTP POST request to `/upload` with a PDF file attached.
2.  **Go API (Gin):** Receives the request.
3.  **API Handler:** Extracts the PDF file from the request.
4.  **PDF Loader:** Reads the PDF file and extracts raw text content.
5.  **Recursive Chunker:** Takes the raw text and breaks it down into smaller, overlapping text chunks.
6.  **Embedding Generation:** For each text chunk, it calls the Ollama client to generate a vector embedding using the `qwen3-embedding:4b` model.
7.  **In-Memory Vector Store:** Stores each text chunk along with its embedding and associated metadata (like document ID).
8.  **API Handler:** Responds to the user with a success message, the `document_id`, and the number of `chunks` created.

**Sequence Diagram:**
```mermaid
sequenceDiagram
    participant User
    participant API as Go API (Gin)
    participant Loader as PDF Loader
    participant Chunker as Recursive Chunker
    participant EmbedGen as Embedding Gen
    participant VectorStore as In-Memory Vector Store

    User->>+API: POST /upload (file=@document.pdf)
    API->>+Loader: LoadPDF(file)
    Loader-->>-API: Raw Text
    API->>+Chunker: ChunkText(Raw Text)
    Chunker-->>-API: Text Chunks
    loop For each chunk
        API->>+EmbedGen: GenerateEmbedding(chunk.Text)
        EmbedGen->>+VectorStore: Store(chunk, embedding)
        VectorStore-->>-EmbedGen: Success
    end
    API->>-VectorStore: (all chunks stored)
    API-->>-User: {"message": "File processed successfully", "document_id": "...", "chunks": N}
```

#### 2. Querying Documents

This workflow describes how a user asks a question and receives an answer based on the indexed documents.

**Step-by-Step Description:**
1.  **User:** Initiates an HTTP POST request to `/query` with their question in the payload.
2.  **Go API (Gin):** Receives the request.
3.  **API Handler:** Extracts the user's `query` from the payload.
4.  **Query Embedding:** Calls the Ollama client to generate an embedding for the `query` using the `qwen3-embedding:4b` model.
5.  **In-Memory Vector Store:** Performs a similarity search using the query embedding to find the top K most relevant text chunks.
6.  **API Handler:** Gathers the `Text` content from the most relevant chunks to form the `context`.
7.  **LLM Inference:** Constructs a prompt for the `llama3` model, including the user's `query` and the retrieved `context`.
8.  **Ollama Client (LLM):** Sends the prompt to the `llama3` model and receives the generated answer.
9.  **API Handler:** Responds to the user with the generated `answer` and the retrieved `context`.

**Sequence Diagram:**
```mermaid
sequenceDiagram
    participant User
    participant API as Go API (Gin)
    participant QueryEmbed as Query Embedding
    participant VectorStore as In-Memory Vector Store
    participant LLM as LLM Inference (Ollama)

    User->>+API: POST /query ({"query": "..."})
    API->>+QueryEmbed: GenerateEmbedding(query)
    QueryEmbed-->>-API: Query Embedding
    API->>+VectorStore: Search(Query Embedding, k=N)
    VectorStore-->>-API: Relevant Chunks (with Text & Score)
    API->>+LLM: GenerateAnswer(query, context=Relevant Chunks)
    LLM-->>-API: Generated Answer
    API-->>-User: {"answer": "...", "context": [...]}
```

## 5. API Documentation & Business Logic

### API: Upload PDF

*   **Endpoint & Method:** `POST /upload`
*   **Purpose:** Accepts a PDF file, processes it by extracting text, chunking it, generating embeddings, and storing them in the vector store. Returns a document ID and chunk count upon success.

*   **Request:**
    *   **Type:** `multipart/form-data`
    *   **Fields:**
        *   `file`: The PDF file to upload.

*   **Example Request:**
    ```bash
    curl -X POST http://localhost:8080/upload \
      -F "file=@/path/to/document.pdf"
    ```

*   **Response (Success):**
    *   **Status:** `200 OK`
    *   **Body:**
        ```json
        {
          "message": "File processed successfully",
          "document_id": "uuid-of-the-document",
          "chunks": 15
        }
        ```

*   **Response (Error - e.g., Invalid file, Processing error):**
    *   **Status:** `400 Bad Request` or `500 Internal Server Error`
    *   **Body:**
        ```json
        {
          "error": "Failed to process file: [Reason]"
        }
        ```

*   **Step-by-Step Business Logic:**
    1.  **Receive File:** The Gin handler receives the multipart form data and extracts the uploaded `file`.
    2.  **Validate File Type:** Basic check to ensure the uploaded file appears to be a PDF.
    3.  **Extract Text:** Uses `internal/loader/pdf_loader.go` to read the PDF and extract raw text.
    4.  **Chunk Text:** Calls `internal/chunker/chunker.go` to divide the raw text into smaller chunks.
    5.  **Generate Embeddings:** Iterates through chunks, using `internal/llm/ollama_client.go` to generate embeddings via the configured embedding model (e.g., `qwen3-embedding:4b`).
    6.  **Store in Vector Store:** For each chunk and its embedding, calls `internal/vectorstore/memory_store.go` to add it to the in-memory store. A unique `document_id` is generated and associated with these chunks.
    7.  **Respond:** Returns a JSON response indicating success, including the generated `document_id` and the total `chunks` count.

### API: Query Documents

*   **Endpoint & Method:** `POST /query`
*   **Purpose:** Accepts a user's question, retrieves relevant information from the indexed documents using semantic search, and generates an answer using an LLM.

*   **Request:**
    *   **Type:** `application/json`
    *   **Body:**
        ```json
        {
          "query": "What is the summary of the document?"
        }
        ```

*   **Response (Success):**
    *   **Status:** `200 OK`
    *   **Body:**
        ```json
        {
          "answer": "The document discusses...",
          "context": [
            {
              "chunk_id": "uuid-chunk-1",
              "text": "Relevant text snippet 1...",
              "score": 0.95
            },
            {
              "chunk_id": "uuid-chunk-2",
              "text": "Relevant text snippet 2...",
              "score": 0.92
            }
            // ... more chunks
          ]
        }
        ```

*   **Response (Error - e.g., No context found, LLM error):**
    *   **Status:** `404 Not Found` or `500 Internal Server Error`
    *   **Body:**
        ```json
        {
          "error": "Could not find relevant context or generate an answer: [Reason]"
        }
        ```

*   **Step-by-Step Business Logic:**
    1.  **Receive Query:** The Gin handler receives the JSON payload and extracts the user's `query`.
    2.  **Generate Query Embedding:** Calls `internal/llm/ollama_client.go` to generate an embedding for the `query` using the configured embedding model.
    3.  **Search Vector Store:** Calls `internal/vectorstore/memory_store.go`'s search function with the query embedding to find the top K most similar text chunks.
    4.  **Format Context:** Collects the `Text` from the retrieved chunks. This forms the `context` that will be passed to the LLM. The raw context snippets and their similarity scores might be included in the API response.
    5.  **Construct LLM Prompt:** Creates a detailed prompt for the LLM, instructing it to answer the user's `query` based *only* on the provided `context`.
    6.  **Call LLM:** Uses `internal/llm/ollama_client.go` to send the prompt to the configured LLM (e.g., `llama3`) via Ollama.
    7.  **Receive Answer:** Gets the generated answer from the LLM.
    8.  **Respond:** Returns a JSON response containing the `answer` and the `context` that was used.
