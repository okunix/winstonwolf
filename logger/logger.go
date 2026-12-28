package logger

import (
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
)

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

func New() *slog.Logger {
	return slog.New(tint.NewTextHandler(os.Stderr, &tint.Options{
		Level:       slog.LevelDebug,
		AddSource:   true,
		ReplaceAttr: replaceAttr,
		NoColor:     !isatty.IsTerminal(os.Stdout.Fd()),
	}))
}
