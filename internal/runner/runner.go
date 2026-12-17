// Package runner runs external programs (docker) behind an interface so the
// install logic can be tested without a Docker daemon.
package runner

import (
	"context"
	"fmt"
	"io"
	"os/exec"
)

// Cmd is one external command. Stdout and Stderr may be nil to discard output.
type Cmd struct {
	Dir    string
	Name   string
	Args   []string
	Stdout io.Writer
	Stderr io.Writer
}

// Runner runs a command and returns once it has exited.
type Runner interface {
	Run(ctx context.Context, c Cmd) error
}

// Exec runs commands on the host.
type Exec struct{}

// Run starts the command and waits for it. A non-zero exit is returned as an error.
func (Exec) Run(ctx context.Context, c Cmd) error {
	cmd := exec.CommandContext(ctx, c.Name, c.Args...)
	cmd.Dir = c.Dir
	cmd.Stdout = c.Stdout
	cmd.Stderr = c.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", c.Name, err)
	}
	return nil
}
