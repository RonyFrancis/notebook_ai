# Notebook AI Clone

This project has been restructured into two versions.

## Project Structure

- **[v1/](file:///c:/Go/work/python/notebookllm_clone/v1)**: Current version using locally hosted LLM models via **Ollama**.
- **[v2/](file:///c:/Go/work/python/notebookllm_clone/v2)**: Version 2 featuring **Google Gemini LLM** integration.

## Getting Started

### Version 1 (Ollama)
Navigate to the `v1` directory and follow the instructions in [v1/README.md](file:///c:/Go/work/python/notebookllm_clone/v1/README.md).

### Version 2 (Gemini)
Navigate to the `v2` directory.
You will need a Google Gemini API Key. Set it as an environment variable:
```bash
export GEMINI_API_KEY="your_api_key"
```

Then run the server:
```bash
cd v2
go run cmd/server/main.go
```
