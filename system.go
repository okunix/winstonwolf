package winstonwolf

import (
	_ "embed"
)

//go:embed SYSTEM.md
var systemPrompt string

func SystemPrompt() string {
	return systemPrompt
}
