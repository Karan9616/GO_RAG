# Repository Guidelines

## Project Structure & Module Organization

The CLI starts in `cmd/rag/main.go`. The `app/` package coordinates the chat loop in `chat/` and the document watcher in `ingest/`. Keep chat and embedding clients in `llm/`. The `vector/` package defines the storage interface, and `vector/pgvector/` implements it for PostgreSQL.

Use `config/config.go` for environment settings and `prompts/system-custom.md` for the custom system prompt. The watcher reads `documents/upload_here/` and moves successfully ingested files to `documents/processed_docs/`.

## Build, Test, and Development Commands

Run these commands from the repository root using the Go version specified in `go.mod`.

- `go build ./cmd/rag` builds the CLI.
- `go run ./cmd/rag` starts the interactive chat session.
- `docker compose up -d postgres` starts PostgreSQL with pgvector on host port 5433.
- `go test ./...` runs tests across all packages.
- `go vet ./...` checks for common Go mistakes.

## Local Configuration

Keep credentials in the ignored `.env` file. Set `API_KEY` for chat. Leave `DATABASE_URL` unset for chat alone.

For ingestion, start PostgreSQL and set `DATABASE_URL` to `postgres://rag:rag@localhost:5433/rag?sslmode=disable` for the bundled Compose service. Configure `EMBEDDING_BASE_URL`, `EMBEDDING_API_KEY`, and `EMBEDDING_MODEL` for your provider. Match `EMBEDDING_DIM` to the model output and database column. The default is 768. Keep private documents out of commits.

## Coding Style & Naming Conventions

Format changed Go files with `gofmt -w`, for example `gofmt -w ingest/chunk.go`. Use tabs for indentation, lowercase package names, and mixed-case identifiers. Capitalize exported names and preserve initialisms such as `APIKey`. Pass `context.Context` first in cancellable operations.

## Testing Guidelines

The repository currently has no Go tests or coverage threshold. Add standard-library `testing` tests beside the code in `*_test.go` files. For example, put `TestChunkOverlap` in `ingest/chunk_test.go` and run `go test ./ingest -run TestChunkOverlap`. Use temporary directories for watcher tests.

## Commit & Pull Request Guidelines

Recent commits use short, plain-language summaries without a consistent prefix. Name the affected component and change, for example `Handle empty documents during ingestion`.

In pull requests, describe the behavior change, link relevant issues, and list verification commands and results. Highlight any environment or schema changes.
