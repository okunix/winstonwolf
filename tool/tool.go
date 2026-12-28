package tool

import "context"

type Tool interface {
	Name() string
	Schema() map[string]any
	Description() string
	Call(ctx context.Context, args string) (string, error)
}
