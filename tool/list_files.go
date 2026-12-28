package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/okunix/winstonwolf/service"
)

type ListFilesTool struct {
	fsService *service.FileSystemService
}

func NewListFilesTool(fsService *service.FileSystemService) Tool {
	return &ListFilesTool{fsService: fsService}
}

func (t *ListFilesTool) Name() string {
	return "list_files"
}

func (t *ListFilesTool) Description() string {
	return "List files in a specified directory"
}

func (t *ListFilesTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "Directory path, e.g. ./, /, /home/user",
			},
		},
		"required":             []string{"path"},
		"additionalProperties": false,
	}
}

type ListFilesToolCall struct {
	Path string `json:"path"`
}

func (t *ListFilesTool) Call(ctx context.Context, args string) (string, error) {
	var request ListFilesToolCall
	if err := json.Unmarshal([]byte(args), &request); err != nil {
		return "", err
	}
	files, err := t.fsService.ListFiles(request.Path)
	if err != nil {
		return "", fmt.Errorf("error listing files: %w", err)
	}
	response, _ := json.Marshal(files)
	return string(response), nil
}
