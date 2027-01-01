package app

import (
	"Go_RAG/chat"
	"Go_RAG/config"
	"Go_RAG/ingest"
	"Go_RAG/llm"
	"Go_RAG/rag"
	"Go_RAG/vector"
	"Go_RAG/vector/pgvector"
	"context"
	"log"
	"os"
	"sync"
)

// Run runs the chat REPL alongside a background document watcher when storage is available.
func Run(parent context.Context, cfg config.Config) error {
	logger := log.New(os.Stderr, "[rag] ", log.LstdFlags)

	client := llm.New(cfg)

	embedder := llm.NewEmbedder(cfg)

	// main supplies the parent context. Ctrl+C or SIGTERM cancels it, which
	// also cancels the child context shared by the REPL and watcher.
	// Calling cancel here lets Run stop both without canceling the parent.
	ctx, cancel := context.WithCancel(parent)
	// Release context resources even if Run returns early.
	defer cancel()

	store, err := openStore(ctx, cfg)
	if err != nil {
		logger.Printf("vector store disabled: %v", err)
	}

	var wg sync.WaitGroup
	if store != nil {
		// wg.Go starts the watcher in a goroutine so Run can continue to the REPL.
		// The group tracks this function until it returns. File handlers and
		// timer callbacks started inside Watch are outside this group.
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
    


	// The deferred Close runs when Run returns, after wg.Wait below.
	if store != nil {
		defer store.Close()
		logger.Printf("vector store ready")
	}

	// get a retriever, which means we need a rewriter
	var retriever *rag.Retriever
	if store != nil {
		retriever = rag.New(embedder, store, rag.Options{
			TopK: 5,
			Rewriter: rag.NewRewriter(client),
		})
	}

	replErr := chat.RunREPL(ctx, client, retriever, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})

	// Quitting the REPL can leave the parent active. Cancel before waiting
	// so Watch can exit via <-ctx.Done(). A deferred cancel alone would
	// run too late, leaving wg.Wait blocked on the watcher.
	cancel()
	wg.Wait()
	return replErr
}

// openStore returns nil when DATABASE_URL is unset, so chat can run without ingestion.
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
