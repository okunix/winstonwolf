package winstonwolf

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/okunix/winstonwolf/agent"
)

var ErrQuit = errors.New("user quit")

func REPL(ctx context.Context, agent *agent.Agent, logger *slog.Logger) error {
	// Defining stdin scanner
	scanner := bufio.NewScanner(os.Stdin)
	getUserInput := func() (string, error) {
		fmt.Printf("\x1b[1;33mYou \x1b[37m>\x1b[0m ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return "", ErrQuit
		}
		return scanner.Text(), nil
	}

	// printOutput := func(s string) {
	// 	fmt.Printf("\x1b[1;32mWinston \x1b[37m>\x1b[0m %s\n", s)
	// }

	printOutputStream := func(s string) {
		fmt.Printf("%s", s)
	}

	// REPL loop
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		prompt, err := getUserInput()
		if err != nil {
			if errors.Is(err, ErrQuit) {
				return nil
			}
			logger.Error("error while reading user input", "error", err)
			continue
		}

		fmt.Printf("\x1b[1;32mWinston \x1b[37m>\x1b[0m ")
		if err := agent.GenerateStream(ctx, prompt, printOutputStream); err != nil {
			logger.Error("error while generating output", "error", err)
			continue
		}
		fmt.Println()
	}
}
