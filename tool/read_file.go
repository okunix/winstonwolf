package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/okunix/winstonwolf/service"
)

type ReadFileTool struct {
	fsService *service.FileSystemService
}

func NewReadFileTool(fsService *service.FileSystemService) Tool {
	return &ReadFileTool{}
}

func (r *ReadFileTool) Name() string {
	return "read_file"
}

func (r *ReadFileTool) Description() string {
	return "read specified file contents"
}

func (r *ReadFileTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "File path, e.g. ./example.txt",
			},
		},
		"required":             []string{"path"},
		"additionalProperties": false,
	}
}

type ReadFileToolCall struct {
	Path string `json:"path"`
}

func (t *ReadFileTool) Call(ctx context.Context, args string) (string, error) {
	var request ReadFileToolCall
	if err := json.Unmarshal([]byte(args), &request); err != nil {
		return "", err
	}
	files, err := t.fsService.ReadFile(request.Path)
	if err != nil {
		return "", fmt.Errorf("error listing files: %w", err)
	}
	response, _ := json.Marshal(files)
	return string(response), nil
}
