package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/okunix/winstonwolf/jsonutil"
	"github.com/okunix/winstonwolf/service"
)

type ReadFileTool struct {
	fsService *service.FileSystemService
}

func NewReadFileTool(fsService *service.FileSystemService) Tool {
	return &ReadFileTool{fsService: fsService}
}

func (r *ReadFileTool) Name() string {
	return "read_file"
}

func (r *ReadFileTool) Description() string {
	return "read specified file contents"
}

func (r *ReadFileTool) Schema() map[string]any {
	return jsonutil.GetParameterSchema(&ReadFileToolCall{})
}

type ReadFileToolCall struct {
	Path string `json:"path" jsonschema:"description=File path,example=./example.txt"`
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
