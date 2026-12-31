package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)


type Config struct {
    BaseURL          string
    APIKey           string
    Model            string
    SystemPromptFile string
	DatabaseURL      string
	//   text-embedding-3-small  → 1536
	//   text-embedding-3-large  → 3072
	//   nomic-embed-text         → 768
	EmbeddingDim int
    
	// this is for Embedding MOdel ( Using Gemini API for Embeddings)
	
	EmbeddingBaseURL   string
	EmbeddingAPIKey    string
    EmbeddingModel string
	IngestDir      string
	ProcessedDir   string

}

func Load() Config {

	  _ = godotenv.Load()

	cfg := Config{
		BaseURL:          os.Getenv("BASE_URL"),
		APIKey:           os.Getenv("API_KEY"),
		Model:            os.Getenv("MODEL"),
		SystemPromptFile: os.Getenv("SYSTEM_PROMPT_FILE"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		EmbeddingDim: atoiOr(os.Getenv("EMBEDDING_DIM"), 0),
		EmbeddingBaseURL: os.Getenv("EMBEDDING_BASE_URL"),
		EmbeddingAPIKey: os.Getenv("EMBEDDING_API_KEY"),
		EmbeddingModel: os.Getenv("EMBEDDING_MODEL"),	
		IngestDir: os.Getenv("INGEST_DIR"),
		ProcessedDir: os.Getenv("PROCESSED_DIR"),
	}

	   if cfg.BaseURL == "" {
        cfg.BaseURL = "https://api.openai.com/v1"
    }

    if cfg.Model == "" {
        cfg.Model = "gpt-4o-mini"
    }

	if cfg.EmbeddingDim == 0 {
		cfg.EmbeddingDim = 768
	}

	if cfg.EmbeddingBaseURL == "" {
		cfg.EmbeddingBaseURL = cfg.BaseURL  // this uses the default Model available
		if cfg.EmbeddingAPIKey == "" {
			cfg.EmbeddingAPIKey = cfg.APIKey
		}
	}

	if cfg.EmbeddingModel == "" {
		cfg.EmbeddingModel = "gemini-embedding-001"
	}

	if cfg.IngestDir == "" {
		cfg.IngestDir = "./documents/upload_here"
	}

	if cfg.ProcessedDir == "" {
		cfg.ProcessedDir = "./documents/processed_docs"
	}

    return cfg
}

// atoiOr parses s as an int, returning fallback
// when s is empty or invalid. Used so an unset EMBEDDING_DIM means
// "apply default" rather than zero.
func atoiOr(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}