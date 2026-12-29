package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/okunix/winstonwolf/tool"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/shared"
)

type Agent struct {
	messages []openai.ChatCompletionMessageParamUnion
	tools    map[string]tool.Tool

	openaiOptions []option.RequestOption
	client        openai.Client

	model     string
	maxCycles int
	effort    string

	logger *slog.Logger
}

func New(opts ...agentOption) (*Agent, error) {
	a := Agent{
		openaiOptions: make([]option.RequestOption, 0),
		messages:      make([]openai.ChatCompletionMessageParamUnion, 0),
		tools:         make(map[string]tool.Tool, 0),

		model:     "gemma4:e2b",
		logger:    slog.Default(),
		effort:    "low",
		maxCycles: 10,
	}

	for _, opt := range opts {
		if err := opt(&a); err != nil {
			return nil, err
		}
	}

	a.client = openai.NewClient(a.openaiOptions...)

	return &a, nil
}

type agentOption func(*Agent) error

func WithSystemPrompt(prompt string) func(*Agent) error {
	return func(a *Agent) error {
		a.messages = append(a.messages, openai.SystemMessage(prompt))
		return nil
	}
}

func WithBaseURL(baseURL string) func(*Agent) error {
	return func(a *Agent) error {
		a.openaiOptions = append(a.openaiOptions, option.WithBaseURL(baseURL))
		return nil
	}
}

func WithAPIKey(apiKey string) func(*Agent) error {
	return func(a *Agent) error {
		a.openaiOptions = append(a.openaiOptions, option.WithAPIKey(apiKey))
		return nil
	}
}

func WithTools(tools []tool.Tool) func(*Agent) error {
	return func(a *Agent) error {
		for _, v := range tools {
			a.tools[v.Name()] = v
		}
		return nil
	}
}

func WithModel(model string) func(*Agent) error {
	return func(a *Agent) error {
		a.model = model
		return nil
	}
}

func WithEffort(effort string) func(*Agent) error {
	return func(a *Agent) error {
		a.effort = effort
		return nil
	}
}

func WithMaxCycles(maxCycles int) func(*Agent) error {
	return func(a *Agent) error {
		if maxCycles < 1 {
			return errors.New("Tool calling cycles can't be less than 1")
		}
		a.maxCycles = maxCycles
		return nil
	}
}

func WithLogger(logger *slog.Logger) func(*Agent) error {
	return func(a *Agent) error {
		a.logger = logger
		return nil
	}
}

func (a *Agent) getOpenAITools() []openai.ChatCompletionToolUnionParam {
	tools := make([]openai.ChatCompletionToolUnionParam, 0, len(a.tools))
	for k, v := range a.tools {
		tools = append(tools, openai.ChatCompletionToolUnionParam{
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
	return tools
}

func (a *Agent) chatCompletionNewParams() openai.ChatCompletionNewParams {
	params := openai.ChatCompletionNewParams{
		Messages:          a.messages,
		Model:             a.model,
		Tools:             a.getOpenAITools(),
		ParallelToolCalls: openai.Bool(false),
		ReasoningEffort:   shared.ReasoningEffort(a.effort),
	}
	// Printing context for debug purposes
	// j, _ := json.MarshalIndent(params, "", "  ")
	// fmt.Println(string(j))
	return params
}

func (a *Agent) addMessage(message openai.ChatCompletionMessageParamUnion) {
	a.messages = append(a.messages, message)
}

func (a *Agent) Generate(ctx context.Context, prompt string, callback func(string)) error {
	a.addMessage(openai.UserMessage(prompt))

	for i := 0; i < a.maxCycles; i++ {
		a.logger.Debug("agent loop", "cycle", i)

		// Inference
		completion, err := a.client.Chat.Completions.New(ctx, a.chatCompletionNewParams())
		if err != nil {
			var apiError *openai.Error
			if errors.As(err, &apiError) {
				a.logger.ErrorContext(ctx, "openai api error",
					"error", err,
					"status_code", apiError.StatusCode,
					"message", apiError.Message,
				)
			} else {
				a.logger.ErrorContext(ctx, "failed to perform inference", "error", err)
			}
			return err
		}
		// a.logger.DebugContext(ctx, "Prompt tokens used",
		// 	"amount", completion.Usage.PromptTokens,
		// )
		if err != nil {
			return err
		}

		response := completion.Choices[0].Message
		content := response.Content
		if content != "" && callback != nil {
			callback(content)
		}
		a.addMessage(response.ToParam())

		if completion.Choices[0].FinishReason != "tool_calls" {
			return nil
		}

		for _, v := range response.ToolCalls {
			toolName := v.Function.Name
			toolArgs := v.Function.Arguments
			a.logger.DebugContext(ctx, "calling tool",
				"id", v.ID,
				"name", toolName,
				"args", toolArgs,
			)
			if tool, ok := a.tools[toolName]; ok {
				toolResult, err := tool.Call(ctx, toolArgs)
				if err != nil {
					toolResult = fmt.Errorf("error while calling tool: %w", err).Error()
				}
				a.addMessage(openai.ToolMessage(toolResult, v.ID))
			}
		}
	}
	return nil
}

func (a *Agent) GenerateStream(
	ctx context.Context,
	prompt string,
	callback func(string),
) error {
	a.addMessage(openai.UserMessage(prompt))

	for i := 0; i < a.maxCycles; i++ {
		a.logger.Debug("agent loop", "cycle", i)

		acc := openai.ChatCompletionAccumulator{}
		stream := a.client.Chat.Completions.NewStreaming(ctx, a.chatCompletionNewParams())

		for stream.Next() {
			chunk := stream.Current()
			if !acc.AddChunk(chunk) {
				return errors.New("failed to accumulate chunk")
			}
			if len(chunk.Choices) > 0 && callback != nil {
				callback(chunk.Choices[0].Delta.Content)
			}
			if requestedTool, ok := acc.JustFinishedToolCall(); ok {
				if tool, ok := a.tools[requestedTool.Name]; ok {
					toolResult, err := tool.Call(ctx, requestedTool.Arguments)
					if err != nil {
						toolResult = fmt.Errorf("error while calling tool: %w", err).Error()
					}
					a.addMessage(openai.ToolMessage(toolResult, requestedTool.ID))
				}
			}
		}
		stream.Close()
		if err := stream.Err(); err != nil {
			return err
		}

		response := acc.Choices[0].Message
		content := response.Content
		if content != "" && callback != nil {
			callback(content)
		}
		a.addMessage(response.ToParam())

		if acc.Choices[0].FinishReason != "tool_calls" {
			return nil
		}
	}
	return nil
}
