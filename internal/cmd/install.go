package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/envfile"
	"github.com/cloud-barista/ai-adm/internal/preflight"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

func (a *App) installCmd() *cobra.Command {
	var timeout int
	c := &cobra.Command{
		Use:   "install",
		Short: "Start the stack (Keycloak, AI-API, AI-Web) and wait until it is healthy",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			dir, err := a.workDir()
			if err != nil {
				return err
			}
			ctx := contextOf(c)

			if err := stack.WriteAssets(dir); err != nil {
				return err
			}
			created, err := envfile.Ensure(filepath.Join(dir, stack.EnvFile))
			if err != nil {
				return err
			}
			if created {
				fmt.Fprintf(a.Out, "Settings written to %s (passwords generated, file mode 600)\nShow the admin password: aimcmp credentials --reveal\n", filepath.Join(dir, stack.EnvFile))
			}

			env, err := envfile.Read(filepath.Join(dir, stack.EnvFile))
			if err != nil {
				return err
			}
			if err := preflight.Check(ctx, a.Runner, dir, env); err != nil {
				return err
			}
			if err := a.compose(dir).Up(ctx, timeout); err != nil {
				return err
			}
			fmt.Fprintln(a.Out, "Stack is up")
			return a.printStatus(c, dir)
		},
	}
	c.Flags().IntVar(&timeout, "timeout", 300, "seconds to wait for the services to become healthy")
	return c
}
