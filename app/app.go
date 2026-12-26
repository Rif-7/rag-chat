package app

import (
	"context"

	"github.com/rif-7/rag-chat/chat"
	"github.com/rif-7/rag-chat/config"
	"github.com/rif-7/rag-chat/llm"
)

func Run(ctx context.Context, cfg config.Config) error {
	client := llm.New(cfg)

	return chat.RunREPL(ctx, client, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})
}
