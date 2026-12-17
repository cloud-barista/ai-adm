// Package cmd holds the aimcmp command line. Commands only read their options
// and call the packages that do the work.
package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/compose"
	"github.com/cloud-barista/ai-adm/internal/preflight"
	"github.com/cloud-barista/ai-adm/internal/runner"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

// App carries what the commands share, so tests can swap the runner and streams.
type App struct {
	Runner runner.Runner
	In     io.Reader
	Out    io.Writer
	Err    io.Writer

	dir    string
	output string

	// keycloakBase returns an address of Keycloak reachable from this host.
	// Tests replace it; nil means the published port on localhost.
	keycloakBase func(env map[string]string) string
}

// NotReadyError is returned by status when a service is not ready (exit code 1,
// the table has already been printed).
type NotReadyError struct{}

func (NotReadyError) Error() string { return "stack not ready" }

// ExitCode maps an error to the process exit code: 0 ok, 1 failure, 2 request
// cannot be carried out.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var verr *preflight.ValidationError
	if errors.As(err, &verr) {
		return 2
	}
	return 1
}

// New builds the root command.
func New(a *App) *cobra.Command {
	root := &cobra.Command{
		Use:           "aimcmp",
		Short:         "Install, check and remove the AI-MCMP stack",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(a.Out)
	root.SetErr(a.Err)
	root.PersistentFlags().StringVar(&a.dir, "dir", "", "work directory (default ~/.aimcmp)")
	root.PersistentFlags().StringVarP(&a.output, "output", "o", "table", "output format: table|json")
	root.AddCommand(a.installCmd(), a.uninstallCmd(), a.statusCmd(), a.credentialsCmd(), a.adminCmd(), a.imagesCmd())
	return root
}

func (a *App) workDir() (string, error) {
	if a.dir != "" {
		return filepath.Abs(a.dir)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, ".aimcmp"), nil
}

func (a *App) compose(dir string) *compose.Compose {
	return &compose.Compose{Runner: a.Runner, Dir: dir, Out: a.Out, Err: a.Err}
}

// installed checks that `aimcmp install` has written the compose file into dir.
func installed(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, stack.ComposeFile)); err != nil {
		return &preflight.ValidationError{Problems: []string{fmt.Sprintf("Nothing installed in %s (run `aimcmp install`)", dir)}}
	}
	return nil
}

func (a *App) checkOutput() error {
	if a.output != "table" && a.output != "json" {
		return &preflight.ValidationError{Problems: []string{"Output must be table or json"}}
	}
	return nil
}

func contextOf(c *cobra.Command) context.Context { return c.Context() }

func (a *App) keycloakBaseURL(env map[string]string) string {
	if a.keycloakBase != nil {
		return a.keycloakBase(env)
	}
	return "http://localhost:" + env["MCMP_KEYCLOAK_PORT"]
}
