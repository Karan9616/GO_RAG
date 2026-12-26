package app

import (
	"Go_RAG/config"
	"context"
	"Go_RAG/chat"
	"Go_RAG/llm"
)

// Run is the program's main loop.
// this file is the main Orchestartion File
func Run(ctx context.Context, cfg config.Config) error {
	client := llm.New(cfg)
	return chat.RunREPL(ctx, client, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})
}