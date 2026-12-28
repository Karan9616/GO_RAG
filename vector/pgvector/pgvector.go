package pgvector

import (
	"Go_RAG/vector"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx" // here pgxvec is an alias for the pgvector-go/pgx package
)

type Options struct {
	DSN          string // Database connection string (Data Source Name)
	EmbeddingDim int    // Dimension of the embedding vectors (e.g., 1536 for OpenAI embeddings)
}

// Store is the Postgres + pgvector implementation of vector.Store.
type Store struct {
	// connection Pool
	pool *pgxpool.Pool
}

func New(ctx context.Context, opts Options) (*Store, error) {
	if opts.DSN == "" {
		return nil, errors.New("pgvector: DSN is required")
	}
	if opts.EmbeddingDim <= 0 {
		return nil, errors.New("pgvector: EmbeddingDim must be > 0")
	}

	cfg, err := pgxpool.ParseConfig(opts.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse DSN: %w", err)
	}

	// Install the extension over a one-shot connection BEFORE opening
	// the pool. pgvector-go's RegisterTypes (wired into AfterConnect
	// below) looks up the vector OID at connect time, so the extension
	// must already exist or every pooled connection fails to come up
	// with "vector type not found in the database".
	if err := ensureExtension(ctx, opts.DSN); err != nil {
		return nil, fmt.Errorf("install extension: %w", err)
	}

	// Every new connection in the pool needs the vector OID registered
	// so pgx knows how to encode/decode the type. Without this the
	// driver returns the raw text representation.
	cfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		return pgxvec.RegisterTypes(ctx, conn)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	s := &Store{pool: pool}
	if err := s.migrate(ctx, opts.EmbeddingDim); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return s, nil
}

func ensureExtension(ctx context.Context, dsn string) error {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector")
	return err
}

func (s *Store) migrate(ctx context.Context, dim int) error {
	stmts := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS documents (
		id   TEXT PRIMARY KEY,
		content  TEXT NOT NULL,
		metadata  JSONB NOT NULL DEFAULT '{}'::jsonb,
		embedding  vector(%d) NOT NULL,
		created_at   TIMESTAMPTZ NOT NULL DEFAULT now())
		`, dim),
		`CREATE INDEX IF NOT EXISTS documents_embedding_idx
		   ON documents USING hnsw (embedding vector_cosine_ops)`,
	}

	for _, q := range stmts {
		if _, err := s.pool.Exec(ctx, q); err != nil {
			return fmt.Errorf("exec %q: %w", firstLine(q), err)
		}
	}

	return nil
}

func firstLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			return s[:i]
		}
	}
	return s
}

// Upsert inserts new rows or replaces existing ones by ID, in a single
// transaction so partial batches don't leak.
func (s *Store) UpsertDocument(ctx context.Context, docs []vector.Document) error {
	if len(docs) == 0 {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	const stmt = `
		INSERT INTO documents (id, content, metadata, embedding)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			content = EXCLUDED.content,
			metadata = EXCLUDED.metadata,
			embedding = EXCLUDED.embedding
	`

	for _, d := range docs {
		meta, err := marshalMetadata(d.Metadata)
		if err != nil {
			return fmt.Errorf("metadata for %s: %w", d.ID, err)
		}
		if _, err := tx.Exec(ctx, stmt, d.ID, d.Content, meta, pgvector.NewVector(d.Embedding)); err != nil {
			return fmt.Errorf("upsert: %s: %w", d.ID, err)
		}
	}

	return tx.Commit(ctx)
}

func marshalMetadata(m map[string]string) ([]byte, error) {
	if len(m) == 0 {
		return []byte("{}"), nil
	}

	return json.Marshal(m)
}

func (s *Store) Query(ctx context.Context, embedding []float32, topK int) ([]vector.Result, error) {
	if topK <= 0 {
		return nil, nil
	}

	const stmt = `
		select id, content, metadata, embedding <=> $1 as distance
		from documents
		order by embedding <=> $1
		limit $2
	`

	rows, err := s.pool.Query(ctx, stmt, pgvector.NewVector(embedding), topK)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []vector.Result
	for rows.Next() {
		var (
			r        vector.Result
			metaRaw  []byte
			distance float32
		)

		if err := rows.Scan(&r.Document.ID, &r.Document.Content, &metaRaw, &distance); err != nil {
			return nil, err
		}
		if err := unmarshalMetadata(metaRaw, &r.Document.Metadata); err != nil {
			return nil, fmt.Errorf("metadata for %s: %w", r.Document.ID, err)
		}
		r.Score = float32(1 - distance)
		results = append(results, r)
	}

	return results, rows.Err()
}

func unmarshalMetadata(raw []byte, dst *map[string]string) error {
	if len(raw) == 0 {
		*dst = nil
		return nil
	}
	return json.Unmarshal(raw, dst)
}

// Delete removes documents by ID. Missing IDs are not an error — the
// DELETE simply matches zero rows for them.
func (s *Store) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	_, err := s.pool.Exec(ctx, `delete from documents where id = ANY($1)`, ids)
	return err
}

// DeleteBySource removes every row whose "source" metadata key
// matches source.
func (s *Store) DeleteBySource(ctx context.Context, source string) error {
	if source == "" {
		return nil
	}

	_, err := s.pool.Exec(ctx, `delete from documents where metadata->>'source' = $1`, source)
	return err
}

// Close releases the connection pool.
func (s *Store) Close() error {
	s.pool.Close()
	return nil
}
