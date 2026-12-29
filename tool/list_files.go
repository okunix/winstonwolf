package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/okunix/winstonwolf/jsonutil"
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
	return jsonutil.GetParameterSchema(&ListFilesToolCall{})
}

type ListFilesToolCall struct {
	Path string `json:"path" jsonschema:"description=Directory path,example=/,example=./,example=/home/user"`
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
