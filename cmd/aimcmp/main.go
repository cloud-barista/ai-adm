// Command aimcmp installs, checks and removes the AI-MCMP stack.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/cloud-barista/ai-adm/internal/cmd"
	"github.com/cloud-barista/ai-adm/internal/runner"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app := &cmd.App{Runner: runner.Exec{}, In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	err := cmd.New(app).ExecuteContext(ctx)
	if err != nil {
		if _, ok := err.(cmd.NotReadyError); !ok {
			fmt.Fprintln(os.Stderr, "Error:", err)
		}
	}
	os.Exit(cmd.ExitCode(err))
}
