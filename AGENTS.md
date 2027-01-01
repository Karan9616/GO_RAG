# Repository Guidelines

## Project Structure & Module Organization

The CLI starts in `cmd/rag/main.go`. The `app/` package coordinates the chat loop in `chat/` and the document watcher in `ingest/`. Keep chat and embedding clients in `llm/`. The `vector/` package defines the storage interface, and `vector/pgvector/` implements it for PostgreSQL.

Keep query rewriting in `rag/rewriter.go`, retrieval in `rag/retriever.go` and per-turn excerpt formatting in `rag/prompt.go`. The optional `prompts/system-custom.md` seeds session history when selected through `SYSTEM_PROMPT_FILE`. Keep retrieved excerpts out of persistent conversation history. Excerpt numbers represent retrieval order. The terminal streams model output, so changes to the prompt alone cannot guarantee a displayed score.

The watcher reads `documents/upload_here/` and moves successfully ingested files to `documents/processed_docs/`. Preserve the startup scan and live event handling. Update `supportedFormat` and the reader together when adding formats. Source identity is the base filename. Re-ingesting that name deletes previous chunks before upserting replacements in a separate operation.

## Build, Test, and Development Commands

Run these commands from the repository root using the Go version specified in `go.mod`.

- `go build ./cmd/rag` builds the CLI.
- `go run ./cmd/rag` starts the interactive chat session.
- `docker compose up -d postgres` starts PostgreSQL with pgvector on host port 5433.
- `docker compose exec postgres pg_isready -U rag -d rag` checks database readiness.
- `docker compose stop postgres` stops the service while retaining the data volume.
- `go test ./...` runs tests across all packages.
- `go vet ./...` checks for common Go mistakes.

## Local Configuration

Keep credentials in the ignored `.env` file. Set `API_KEY` for chat. Leave `DATABASE_URL` unset for chat alone.

Use `config/config.go` as the source of truth for defaults. The bundled Compose URL is `postgres://rag:rag@localhost:5433/rag?sslmode=disable`. Choose an `EMBEDDING_MODEL` supported by the endpoint. When setting `EMBEDDING_BASE_URL`, supply `EMBEDDING_API_KEY` explicitly. Match `EMBEDDING_DIM` (default 768) to the model output and database column. The startup migration creates missing objects but does not resize existing vectors. Plan reindexing for embedding model changes.

Keep private files out of commits. The repository tracks sample files under `documents/`. Check staged paths before committing and use synthetic text for demos. Document chunks and questions may be sent to external providers.

## Coding Style & Naming Conventions

Format changed Go files with `gofmt -w`, for example `gofmt -w ingest/chunk.go`. Use tabs for indentation, lowercase package names, and mixed-case identifiers. Capitalize exported names and preserve initialisms such as `APIKey`. Pass `context.Context` first in cancellable operations.

## Testing Guidelines

Add standard-library `testing` tests beside the code in `*_test.go` files. For example, put `TestChunkOverlap` in `ingest/chunk_test.go` and run `go test ./ingest -run TestChunkOverlap`. A package reporting `[no test files]` has only been compiled.

- Use `t.TempDir()` for watcher tests and fake implementations of `llm.Embedder` and `vector.Store` for isolated tests. Cover empty files, unsupported extensions and failed writes.
- For retrieval changes, check first questions, follow-ups, empty results, error fallback and source numbering. Verify that a failed chat request rolls back the user message.
- For integration checks, use an isolated database and the synthetic example in [README.md](README.md#ask-about-your-first-document). Confirm both the archived file and stored chunks. Verify chat-only startup separately with `DATABASE_URL` unset.

## Documentation

Keep [README.md](README.md) aligned with configuration defaults, supported file types, startup logs and run commands. Update [the component diagram](docs/architecture.svg) and [the document flow](docs/workflow.svg) when the architecture changes. Use relative links and placeholder credentials. Distinguish model-generated examples from deterministic CLI messages.

## Commit & Pull Request Guidelines

Recent commits use short, plain-language summaries without a consistent prefix. Name the affected component and change, for example `Handle empty documents during ingestion`.

In pull requests, describe the behavior change, link relevant issues, and list verification commands and results. Highlight any environment or schema changes.
