package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/okunix/winstonwolf"
	"github.com/okunix/winstonwolf/agent"
	"github.com/okunix/winstonwolf/env"
	"github.com/okunix/winstonwolf/logger"
	"github.com/okunix/winstonwolf/service"
	"github.com/okunix/winstonwolf/tool"
)

// # Draft AI-Agent Project
//
// Just for learning purposes

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGHUP,
		syscall.SIGTERM,
	)
	defer cancel()

	exitCodeCh := make(chan int)
	go func(ctx context.Context) {
		exitCodeCh <- run(ctx)
	}(ctx)

	exitCode := 0
	select {
	case exitCode = <-exitCodeCh:
	case <-ctx.Done():
	}
	os.Exit(exitCode)
}

func run(ctx context.Context) int {
	logger := logger.New(env.GetBool("DEBUG", false))

	baseURL := env.GetString("OPENAI_BASE_URL", "http://localhost:11434/v1")
	apiKey := env.GetString("OPENAI_API_KEY", "")
	llm := env.GetString("AGENT_LLM", "gemma4:e2b")
	effort := env.GetString("AGENT_EFFORT", "low")
	cycles := env.GetInt("AGENT_MAX_CYCLES", 20)

	// Initializing tools
	fsService := service.NewFileSystemService()
	tools := []tool.Tool{
		tool.NewListFilesTool(fsService),
		tool.NewReadFileTool(fsService),
	}
	winston, err := agent.New(
		agent.WithBaseURL(baseURL),
		agent.WithAPIKey(apiKey),
		agent.WithSystemPrompt(winstonwolf.SystemPrompt()),
		agent.WithTools(tools),
		agent.WithLogger(logger),
		agent.WithModel(llm),
		agent.WithMaxCycles(cycles),
		agent.WithEffort(effort),
	)
	if err != nil {
		logger.ErrorContext(ctx, "failed to initialize an agent", "error", err)
		return 1
	}

	if err := winstonwolf.REPL(ctx, winston, logger); err != nil {
		return 1
	}
	return 0
}
