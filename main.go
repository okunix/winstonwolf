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

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
)

func main() {
	logger := slog.New(tint.NewTextHandler(os.Stdout, &tint.Options{
		ReplaceAttr: replaceAttr,
		NoColor:     !isatty.IsTerminal(os.Stdout.Fd()),
	}))

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGHUP,
		syscall.SIGTERM,
	)
	defer cancel()
	go repl(ctx, logger)
	<-ctx.Done()
}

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

func repl(ctx context.Context, logger *slog.Logger) error {
	scanner := bufio.NewScanner(os.Stdin)
	getUserInput := func() (string, error) {
		if !scanner.Scan() {
			return "", scanner.Err()
		}
		return scanner.Text(), nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			fmt.Printf("\x1b[1;33mYou \x1b[37m>\x1b[0m ")
			line, err := getUserInput()
			if strings.HasPrefix(line, "\\") {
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
			logger.Info("output", "echo", line)
		}
	}
}

func processCommand(args ...string) error {
	if len(args) == 0 {
		return errors.New("empty command provided")
	}
	cmd := args[0]
	args = args[1:]
	switch cmd {
	case "\\quit":
		fallthrough
	case "\\q":
		os.Exit(0)
		return nil
	case "\\help":
		fmt.Printf("help page: blah blah..\n")
	}
	return nil
}
