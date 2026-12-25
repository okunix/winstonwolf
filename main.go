package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	_ "embed"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"github.com/okunix/winstonwolf/env"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

// Draft

//go:embed SYSTEM.md
var systemPrompt string

func replaceAttr(groups []string, a slog.Attr) slog.Attr {
	if a.Key == "error" {
		err, ok := a.Value.Any().(error)
		if !ok {
			return a
		}
		return slog.String(a.Key, err.Error())
	}
	return a
}

func main() {
	logger := slog.New(tint.NewTextHandler(os.Stderr, &tint.Options{
		ReplaceAttr: replaceAttr,
		NoColor:     !isatty.IsTerminal(os.Stdout.Fd()),
	}))

	opts := make([]option.RequestOption, 0)
	if value := env.GetString("OPENAI_BASE_URL", ""); value != "" {
		opts = append(opts, option.WithBaseURL(value))
	}
	if value := env.GetString("OPENAI_API_KEY", ""); value != "" {
		opts = append(opts, option.WithAPIKey(value))
	}
	client := openai.NewClient(opts...)

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGHUP,
		syscall.SIGTERM,
	)
	defer cancel()
	go repl(ctx, cancel, client, logger)
	<-ctx.Done()
}

func repl(
	ctx context.Context,
	cancel context.CancelFunc,
	client openai.Client,
	logger *slog.Logger,
) error {
	scanner := bufio.NewScanner(os.Stdin)
	getUserInput := func() (string, error) {
		if !scanner.Scan() {
			cancel()
			return "", scanner.Err()
		}
		return scanner.Text(), nil
	}

	history := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(systemPrompt),
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		fmt.Printf("\x1b[1;33mYou \x1b[37m>\x1b[0m ")
		line, err := getUserInput()
		if strings.HasPrefix(line, "/") {
			args := strings.Split(line, " ")
			if err := processCommand(args...); err != nil {
				logger.Error("error processing command", "error", err)
				continue
			}
			continue
		}
		if err != nil {
			logger.Error("error reading user input", "error", err)
			continue
		}

		history = append(history, openai.UserMessage(line))

		stream := client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
			Messages: history,
			Model:    env.GetString("LLM_MODEL", "gemma4:e2b"),
		})
		if err != nil {
			logger.Error("failed to chat with model", "error", err)
			continue
		}
		defer stream.Close()
		response := ""
		for stream.Next() {
			event := stream.Current()
			response += event.Choices[0].Delta.Content
			fmt.Print(event.Choices[0].Delta.Content)
		}
		fmt.Println()

		if err := stream.Err(); err != nil {
			logger.Error("model response streaming failed", "error", err)
			continue
		}

		history = append(history, openai.AssistantMessage(response))
	}
}

func processCommand(args ...string) error {
	if len(args) == 0 {
		return errors.New("empty command provided")
	}
	cmd := args[0]
	args = args[1:]
	switch cmd {
	case "/quit":
		fallthrough
	case "/q":
		os.Exit(0)
		return nil
	case "/help":
		fmt.Printf("help page: blah blah..\n")
	}
	return nil
}
