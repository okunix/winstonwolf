package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "embed"

	"github.com/okunix/winstonwolf/env"
	"github.com/okunix/winstonwolf/logger"
	"github.com/okunix/winstonwolf/service"
	"github.com/okunix/winstonwolf/tool"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/shared"
)

// Draft

//go:embed SYSTEM.md
var systemPrompt string

func main() {
	logger := logger.New()

	opts := make([]option.RequestOption, 0)
	if value := env.GetString("OPENAI_BASE_URL", ""); value != "" {
		opts = append(opts, option.WithBaseURL(value))
	}
	if value := env.GetString("OPENAI_API_KEY", ""); value != "" {
		opts = append(opts, option.WithAPIKey(value))
	}
	client := openai.NewClient(opts...)

	fsService := service.NewFileSystemService()
	listFilesTool := tool.NewListFilesTool(fsService)
	readFileTool := tool.NewReadFileTool(fsService)
	tools := map[string]tool.Tool{
		listFilesTool.Name(): listFilesTool,
		readFileTool.Name():  readFileTool,
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGHUP,
		syscall.SIGTERM,
	)
	defer cancel()
	go repl(ctx, cancel, client, tools, logger)
	<-ctx.Done()
}

func repl(
	ctx context.Context,
	cancel context.CancelFunc,
	client openai.Client,
	tools map[string]tool.Tool,
	logger *slog.Logger,
) error {
	// Registering tools
	var openaiTools []openai.ChatCompletionToolUnionParam
	for k, v := range tools {
		openaiTools = append(openaiTools, openai.ChatCompletionToolUnionParam{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        k,
					Description: openai.String(v.Description()),
					Strict:      openai.Bool(true),
					Parameters:  v.Schema(),
				},
			},
		})
	}

	// Defining stdin scanner
	scanner := bufio.NewScanner(os.Stdin)
	getUserInput := func() (string, error) {
		if !scanner.Scan() {
			cancel()
			return "", scanner.Err()
		}
		return scanner.Text(), nil
	}

	history := []openai.ChatCompletionMessageParamUnion{openai.SystemMessage(systemPrompt)}
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		if *(history[len(history)-1].GetRole()) == "assistant" ||
			*(history[len(history)-1].GetRole()) == "system" {
			fmt.Printf("\x1b[1;33mYou \x1b[37m>\x1b[0m ")
			line, err := getUserInput()
			if err != nil {
				logger.Error("error reading user input", "error", err)
				continue
			}
			history = append(history, openai.UserMessage(line))
		}

		completion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Messages: history,
			Model:    env.GetString("LLM_MODEL", "gemma4:e2b"),
			Tools:    openaiTools,
		})
		if err != nil {
			logger.Error("failed to chat with model", "error", err)
			continue
		}
		logger.DebugContext(ctx, "Prompt token used",
			"amount", completion.Usage.PromptTokens,
		)

		msg := completion.Choices[0].Message
		history = append(history, msg.ToParam())

		if len(msg.ToolCalls) == 0 {
			fmt.Println(msg.Content)
			continue
		}

		for _, call := range msg.ToolCalls {
			var finalResult string = "Unknown tool"
			if tool, ok := tools[call.Function.Name]; ok {
				result, err := tool.Call(ctx, call.Function.Arguments)
				if err != nil {
					finalResult = err.Error()
				} else {
					finalResult = result
				}
			}
			logger.DebugContext(ctx, "tool execution result",
				"tool", call.Function.Name,
				"call_id", call.ID,
				"result", finalResult,
			)
			history = append(history, openai.ToolMessage(finalResult, call.ID))
		}
	}
}
