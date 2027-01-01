# GO_RAG

GO_RAG is a Go command-line chat application that can answer questions about your text and Markdown files. It uses retrieval-augmented generation (RAG) to find relevant passages in PostgreSQL and send them to a chat model alongside your question.

| Mode | What you need | What happens |
| --- | --- | --- |
| Chat only | Chat API access | Stream answers and ask follow-up questions in one terminal session. |
| Document chat | Chat and embedding API access, PostgreSQL with pgvector | Index files in the background and retrieve up to five excerpts per question. |

[Environment setup](#environment-setup) · [Project architecture](#project-architecture) · [Run the project](#run-the-project) · [Troubleshooting](#troubleshooting)

## Environment setup

### 1. Install the prerequisites

- Install [Go](https://go.dev/dl/) matching [go.mod](go.mod) (Go 1.27.4) and [Git](https://git-scm.com/downloads).
- Obtain an API key for a provider that supports OpenAI-compatible streaming chat completions. Document chat also requires an embeddings endpoint that accepts the `dimensions` parameter.
- For the bundled database, install [Docker Desktop](https://www.docker.com/products/docker-desktop/) or Docker Engine with Compose and start Docker. Skip Docker for chat only.

The examples use PowerShell. If you already have a checkout, open a terminal in the repository root and skip the first two commands.

```powershell
git clone https://github.com/Karan9616/GO_RAG.git
cd GO_RAG
go version
go mod download
```

### 2. Configure chat

Create a plain text file named `.env` next to `go.mod`. If it already exists, edit the relevant settings and keep your existing credentials. This example uses OpenAI for chat.

```dotenv
API_KEY=replace_with_your_key
BASE_URL=https://api.openai.com/v1
MODEL=gpt-4o-mini
SYSTEM_PROMPT_FILE=prompts/system-custom.md
```

Replace the placeholder with your own key. Keep `.env` out of version control. The application reads it at startup, and variables already set in your shell take precedence. Restart the CLI after editing settings.

**For chat only**, leave `DATABASE_URL` unset in both the shell and the file. You can now [start the CLI](#start-the-cli).

### 3. Enable document chat

For a single OpenAI account with access to both models, append these settings to the same `.env` file. Leave `EMBEDDING_BASE_URL` and `EMBEDDING_API_KEY` unset to reuse the chat endpoint and key.

```dotenv
DATABASE_URL=postgres://rag:rag@localhost:5433/rag?sslmode=disable
EMBEDDING_MODEL=text-embedding-3-small
EMBEDDING_DIM=768
INGEST_DIR=./documents/upload_here
PROCESSED_DIR=./documents/processed_docs
```

**Using separate providers?** Set both `EMBEDDING_BASE_URL` and `EMBEDDING_API_KEY` explicitly and choose a model supported by that endpoint. Use the API base URL without a trailing `/embeddings`. The application only falls back to the chat key when the embedding URL is empty.

The embedding provider receives document chunks and search queries. The chat provider receives conversation history and retrieved excerpts. Use files you have permission to send to those services. API calls may incur charges.

### 4. Start PostgreSQL

```powershell
docker compose version
docker compose up -d postgres
docker compose ps
docker compose exec postgres pg_isready -U rag -d rag
```

Wait for `accepting connections`. The [Compose service](docker-compose.yaml) maps host port **5433** to container port **5432** and persists data in the `pgdata` volume. The example credentials and disabled SSL are for local development.

On first connection the application creates the `vector` extension, `documents` table and HNSW cosine index if missing. No manual SQL setup is required. For an existing server, install pgvector on the server and ensure the database role can create these objects or have an administrator provision them.

### Configuration reference

Defaults come from [config/config.go](config/config.go). The example above overrides the default embedding model to match the example endpoint.

| Variable | Default | Purpose |
| --- | --- | --- |
| `API_KEY` | Unset | Chat provider credential |
| `BASE_URL` | `https://api.openai.com/v1` | Chat API base URL |
| `MODEL` | `gpt-4o-mini` | Chat and follow-up query rewriting |
| `SYSTEM_PROMPT_FILE` | Unset | Optional [system instructions](prompts/system-custom.md). Missing or empty files are skipped. |
| `DATABASE_URL` | Unset | Enables storage, ingestion and retrieval when the connection succeeds |
| `EMBEDDING_BASE_URL` | `BASE_URL` | Embedding API base URL |
| `EMBEDDING_API_KEY` | Conditional | Inherits `API_KEY` if both embedding URL and key are empty |
| `EMBEDDING_MODEL` | `gemini-embedding-001` | Model used for both documents and queries |
| `EMBEDDING_DIM` | `768` | Requested vector length and initial database column dimension |
| `INGEST_DIR` | `./documents/upload_here` | Watched input directory |
| `PROCESSED_DIR` | `./documents/processed_docs` | Destination after successful indexing |

## Project architecture

![The CLI loads configuration and starts the chat loop, retriever and document watcher. They share chat, embedding and PostgreSQL clients.](docs/architecture.png)

| Component | Responsibility |
| --- | --- |
| [cmd/rag](cmd/rag/main.go) and [app](app/app.go) | Load configuration, handle signals, connect services and coordinate shutdown. |
| [chat](chat/repl.go) | Read questions, maintain in-memory history and print streamed responses. |
| [ingest](ingest/) | Watch the upload folder, split files, request embeddings and save chunks with source metadata. |
| [rag](rag/) | Rewrite follow-ups, retrieve matching chunks and format excerpts for the current question. |
| [llm](llm/) | Provide streaming chat and embedding clients using the OpenAI Go SDK. |
| [vector](vector/store.go) and [pgvector](vector/pgvector/pgvector.go) | Define storage operations and implement them with PostgreSQL and cosine search. |

### From file to answer

![Files become stored vectors. A question is embedded and matched against those vectors. Ranked excerpts flow back through the chat model to the terminal.](docs/rag-workflow.png)

1. **Index a file.** The watcher scans the upload folder on startup and listens for new files and writes. It skips hidden names beginning with a dot and does not recurse into subfolders. The chunker uses 1,000-byte windows with 100 bytes of overlap and prefers natural breaks. Each stored row includes text, a vector, filename, chunk index, total chunk count and ingestion time.
2. **Search for a question.** The first question goes directly to the embedder. For follow-ups, the [rewriter](rag/rewriter.go) uses chat history to form a standalone query. If rewriting fails, the retriever uses the latest user message. PostgreSQL finds up to five nearest chunks by cosine distance.
3. **Generate the answer.** [rag/prompt.go](rag/prompt.go) numbers the excerpts and includes filenames and similarity scores. The chat loop attaches them to a copy of the current turn. Only the original question and successful reply remain in session history.

In a citation such as `bigfoot.txt [1]`, **[1] identifies the first retrieved excerpt for that question**. Similarity is calculated as `1 - cosine distance` and formatted to two decimal places in the model input. The CLI prints the model's reply, so citation formatting varies and the score may be absent.

## Run the project

### Start the CLI

Run from the repository root so the relative paths resolve correctly.

```powershell
go run ./cmd/rag
```

To build and run a Windows executable instead, use `go build -o rag.exe ./cmd/rag` followed by `.\rag.exe`.

Look for `Chat session started. Type Q to quit.` In document mode, also check for `vector store ready` and a message naming the watched folder. A chat prompt alone does not confirm that retrieval is active.

### Ask about your first document

With document chat running, open a second PowerShell terminal in the repository root. The watcher creates the configured folders. Using the default paths, create a small test file with a distinctive fact.

```powershell
Set-Content -Path .\documents\upload_here\observatory-demo.txt -Encoding utf8 -Value 'The Cedar Observatory keeps its spare telescope in locker B-17.'
```

Wait for `ingested observatory-demo.txt` in the first terminal, then ask these questions there.

```text
> Where does Cedar Observatory keep its spare telescope?
> Which file mentions that locker?
```

Look for **B-17** and **observatory-demo.txt**. To verify storage independently of the answer, run this in the second terminal.

```powershell
docker compose exec postgres psql -U rag -d rag -c "SELECT metadata->>'source' AS source, count(*) AS chunks FROM documents GROUP BY 1 ORDER BY 1;"
```

The demo should have one chunk. Files already in `processed_docs`, including the bundled examples, are **not automatically indexed** in a new database. To try one, copy it into the upload folder under a new name.

```powershell
Copy-Item .\documents\processed_docs\bigfoot.txt .\documents\upload_here\bigfoot-demo.txt
```

Use nonempty `.txt`, `.md` or `.markdown` files. Reusing a filename replaces its stored chunks. Removing an archived file leaves its rows in PostgreSQL. Check `git status` before committing because files under `documents/` can be tracked.

### Stop and restart

Type `Q`, `quit`, `exit` or `/exit` to end the session. Chat history ends with the process. To stop the local database while keeping indexed documents, run `docker compose stop postgres`. Restart it with `docker compose up -d postgres` before launching the CLI again.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| `vector store disabled` | Chat continues without retrieval. Check `docker compose ps`, host port 5433, database credentials and extension permissions. Restart the CLI once PostgreSQL is ready. |
| `retrieval error` | The current turn continues without fresh excerpts. Check the embedding endpoint, key, model and requested dimensions. |
| Authentication or model error | Confirm which provider failed. Verify its base URL, model access and any shell variables overriding `.env`. |
| File stays in the upload folder | Check the log for processing or move errors. Use distinct input and output folders, a supported extension and a nonempty file. |
| Wrong vector dimensions | Inspect the column with `docker compose exec postgres psql -U rag -d rag -c "\d documents"`. Changing `EMBEDDING_DIM` does not resize an existing column. Use a compatible schema and reindex documents whenever you change embedding models. |

## Development checks

```powershell
go build ./cmd/rag
go test ./...
go vet ./...
```

See [AGENTS.md](AGENTS.md) for coding conventions, testing guidance and review expectations.
