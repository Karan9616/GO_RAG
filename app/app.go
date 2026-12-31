package app

import (
	"Go_RAG/chat"
	"Go_RAG/config"
	"Go_RAG/ingest"
	"Go_RAG/llm"
	"Go_RAG/vector"
	"Go_RAG/vector/pgvector"
	"context"
	"log"
	"os"
	"sync"
)

// Run is the program's main loop.
// this file is the main Orchestartion File
func Run(parent context.Context, cfg config.Config) error {
	logger := log.New(os.Stderr, "[rag] ", log.LstdFlags)

	client := llm.New(cfg)

	embedder := llm.NewEmbedder(cfg)

	// this is Child Context
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	store, err := openStore(ctx, cfg)
	if err != nil {
		logger.Printf("vector store disabled: %v", err)
	}

	var wg sync.WaitGroup
	if store != nil {
		wg.Go(func() {
			opts := ingest.Options{
				SourceDir:    cfg.IngestDir,
				ProcessedDir: cfg.ProcessedDir,
			}

			if err := ingest.Watch(ctx, opts, embedder, store, logger); err != nil && ctx.Err() == nil {
				logger.Printf("watcher stopped: %v", err)
			}
		})
		logger.Printf("watching %s for new documents", cfg.IngestDir)
	}

	// Defer Close so the connection pool drains
	// cleanly on exit (Ctrl-C, REPL quit, or any error). Guarded by
	// the nil-check because openStore returns a nil interface when
	// DATABASE_URL is unset.
	if store != nil {
		defer store.Close()
		logger.Printf("vector store ready")
	}

	replErr := chat.RunREPL(ctx, client, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})

	cancel()
	wg.Wait()
	return replErr
}

// this retqurns a vector.Store( which is the interface for Database implmenttation like Upsert() , Delete())
// so that these interface methods can be used in the chat/repl.go file for vector store operations.
// implementation if DATABASE_URL is set, or nil if not. The
func openStore(ctx context.Context, cfg config.Config) (vector.Store, error) {
	if cfg.DatabaseURL == "" {
		return nil, nil
	}
	s, err := pgvector.New(ctx, pgvector.Options{
		DSN:          cfg.DatabaseURL,
		EmbeddingDim: cfg.EmbeddingDim,
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}
