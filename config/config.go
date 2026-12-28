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