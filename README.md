# Go Local RAG Backend

A production-ready Go backend for a Retrieval-Augmented Generation (RAG) system, designed to run locally using Ollama.

## ⚠️ Critical Prerequisite

**Go 1.22+ is required.**
Your current environment appears to be running Go 1.14, which is too old for the modern libraries used in this project (Gin, Ollama integration, etc.). Please upgrade Go before running.

## Prerequisites

- **Go**: Version 1.22 or higher.
- **Ollama**: Installed and running.
- **AI Models**:
  ```bash
  ollama pull qwen3-embedding:4b
  ollama pull llama3
  ```

## Setup Instructions

1.  **Clone the repository** (or navigate to the project directory).
2.  **Install Dependencies**:
    ```bash
    go mod tidy
    ```
3.  **Run the Server**:
    ```bash
    go run cmd/server/main.go
    ```
    The server will start on port `8080` by default.

## Envoronment Variables

| Variable | Description | Default |
|---|---|---|
| `PORT` | Server port | `8080` |
| `OLLAMA_BASE_URL` | URL of local Ollama instance | `http://localhost:11434` |
| `EMBEDDING_MODEL` | Model for embeddings | `qwen3-embedding:4b` |
| `LLM_MODEL` | Model for generation | `llama3` |

## API Usage

### 1. Upload PDF

Upload a PDF file to be indexed.

```bash
curl -X POST http://localhost:8080/upload \
  -F "file=@/path/to/document.pdf"
```

**Response:**
```json
{
  "message": "File processed successfully",
  "document_id": "uuid...",
  "chunks": 15
}
```

### 2. Query

Ask a question based on the uploaded documents.

```bash
curl -X POST http://localhost:8080/query \
  -H "Content-Type: application/json" \
  -d '{"query": "What is the summary of the document?"}'
```

**Response:**
```json
{
  "answer": "The document discusses...",
  "context": [ ... ]
}
```

## Architecture

```mermaid
graph TD
    User[User] -->|Upload PDF| API[Go API (Gin)]
    User -->|Query| API
    
    subgraph Backend
        API -->|Extract Text| Loader[PDF Loader]
        Loader -->|Raw Text| Chunker[Recursive Chunker]
        Chunker -->|Text Chunks| Ollama[Ollama Client]
        
        Ollama -->|Generate Embeddings| VectorStore[In-Memory Vector Store]
        
        API -->|Search Query| Ollama
        Ollama -->|Query Embedding| VectorStore
        VectorStore -->|Top K Chunks| API
        
        API -->|Context + Prompt| Ollama
        Ollama -->|Final Answer| API
    end
    
    subgraph Local AI
        Ollama -->|qwen3-embedding:4b| EmbedModel[Embedding Model]
        Ollama -->|llama3| GenModel[LLM]
    end
```

The system accepts PDFs, parses text, chunks it, generates embeddings using `qwen3-embedding:4b`, and stores them in an in-memory vector store. Queries are embedded, matched against stored chunks via cosine similarity, and the retrieved context is used by `llama3` to generate an answer.
