// Package compose drives `docker compose` for the aimcmp project.
package compose

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/cloud-barista/ai-adm/internal/runner"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

// Compose runs docker compose commands for the project in Dir.
type Compose struct {
	Runner runner.Runner
	Dir    string
	Out    io.Writer // progress output of up/down
	Err    io.Writer
}

// Container is one container of the project as `docker compose ps` reports it.
type Container struct {
	Service string `json:"Service"`
	State   string `json:"State"`  // running, exited, restarting, ...
	Health  string `json:"Health"` // healthy, unhealthy, starting, or empty without a healthcheck
	Status  string `json:"Status"`
}

func (c *Compose) base() []string {
	return []string{
		"compose",
		"--project-name", stack.ProjectName,
		"--project-directory", c.Dir,
		"--file", filepath.Join(c.Dir, stack.ComposeFile),
		"--env-file", filepath.Join(c.Dir, stack.EnvFile),
	}
}

func (c *Compose) run(ctx context.Context, out io.Writer, args ...string) error {
	return c.Runner.Run(ctx, runner.Cmd{
		Dir:    c.Dir,
		Name:   "docker",
		Args:   append(c.base(), args...),
		Stdout: out,
		Stderr: c.Err,
	})
}

// Up starts the stack and waits until every service is healthy or the timeout
// (seconds) passes.
func (c *Compose) Up(ctx context.Context, waitSeconds int) error {
	args := []string{"up", "--detach", "--wait"}
	if waitSeconds > 0 {
		args = append(args, "--wait-timeout", fmt.Sprint(waitSeconds))
	}
	if err := c.run(ctx, c.Out, args...); err != nil {
		return fmt.Errorf("start the stack: %w", err)
	}
	return nil
}

// Down removes the containers and the network. With purge it also removes the
// volumes, which deletes the Keycloak database.
func (c *Compose) Down(ctx context.Context, purge bool) error {
	args := []string{"down", "--remove-orphans"}
	if purge {
		args = append(args, "--volumes")
	}
	if err := c.run(ctx, c.Out, args...); err != nil {
		return fmt.Errorf("stop the stack: %w", err)
	}
	return nil
}

// PS lists the project's containers, stopped ones included.
func (c *Compose) PS(ctx context.Context) ([]Container, error) {
	var out bytes.Buffer
	if err := c.run(ctx, &out, "ps", "--all", "--format", "json"); err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	return ParsePS(out.Bytes())
}

// ParsePS reads the output of `docker compose ps --format json`, which is one
// JSON object per line in current versions and one JSON array in older ones.
func ParsePS(b []byte) ([]Container, error) {
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return nil, nil
	}
	if b[0] == '[' {
		var cs []Container
		if err := json.Unmarshal(b, &cs); err != nil {
			return nil, fmt.Errorf("parse container list: %w", err)
		}
		return cs, nil
	}
	var cs []Container
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var c Container
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, fmt.Errorf("parse container list: %w", err)
		}
		cs = append(cs, c)
	}
	return cs, nil
}
