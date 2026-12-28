package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "embed"

	"github.com/okunix/winstonwolf/agent"
	"github.com/okunix/winstonwolf/env"
	"github.com/okunix/winstonwolf/logger"
	"github.com/okunix/winstonwolf/service"
	"github.com/okunix/winstonwolf/tool"
)

// # Draft AI-Agent Project
//
// Just for learning purposes

//go:embed SYSTEM.md
var systemPrompt string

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

	// Initializing tools
	fsService := service.NewFileSystemService()
	tools := []tool.Tool{
		tool.NewListFilesTool(fsService),
		tool.NewReadFileTool(fsService),
	}
	winston, err := agent.New(
		agent.WithBaseURL(baseURL),
		agent.WithAPIKey(apiKey),
		agent.WithSystemPrompt(systemPrompt),
		agent.WithTools(tools),
		agent.WithLogger(logger),
	)
	if err != nil {
		logger.ErrorContext(ctx, "failed to initialize an agent", "error", err)
		return 1
	}

	if err := repl(ctx, winston, logger); err != nil {
		return 1
	}
	return 0
}

var ErrQuit = errors.New("user quit")

func repl(ctx context.Context, agent *agent.Agent, logger *slog.Logger) error {
	// Defining stdin scanner
	scanner := bufio.NewScanner(os.Stdin)
	getUserInput := func() (string, error) {
		fmt.Printf("\x1b[1;33mYou \x1b[37m>\x1b[0m ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return "", ErrQuit
		}
		return scanner.Text(), nil
	}

	printOutput := func(s string) {
		fmt.Printf("\x1b[1;32mWinston \x1b[37m>\x1b[0m %s\n", s)
	}

	// REPL loop
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		prompt, err := getUserInput()
		if err != nil {
			if errors.Is(err, ErrQuit) {
				return nil
			}
			logger.Error("error while reading user input", "error", err)
			continue
		}

		if err := agent.Generate(ctx, prompt, printOutput); err != nil {
			logger.Error("error while generating output", "error", err)
			continue
		}
	}
}
