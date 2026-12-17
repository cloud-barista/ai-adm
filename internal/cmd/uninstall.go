package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/preflight"
)

func (a *App) uninstallCmd() *cobra.Command {
	var purge, yes bool
	c := &cobra.Command{
		Use:   "uninstall",
		Short: "Stop and remove the stack; data is kept unless --purge is given",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			dir, err := a.workDir()
			if err != nil {
				return err
			}
			if err := installed(dir); err != nil {
				return err
			}
			if purge && !yes {
				fmt.Fprint(a.Out, "--purge deletes the Keycloak database (users, roles). Type yes to continue: ")
				line, err := bufio.NewReader(a.In).ReadString('\n')
				if err != nil && !errors.Is(err, io.EOF) {
					return fmt.Errorf("read confirmation: %w", err)
				}
				if strings.TrimSpace(line) != "yes" {
					return &preflight.ValidationError{Problems: []string{"Purge cancelled"}}
				}
			}
			if err := a.compose(dir).Down(contextOf(c), purge); err != nil {
				return err
			}
			if purge {
				fmt.Fprintln(a.Out, "Stack removed, data deleted")
			} else {
				fmt.Fprintln(a.Out, "Stack removed, data kept")
			}
			return nil
		},
	}
	c.Flags().BoolVar(&purge, "purge", false, "also delete the data volumes")
	c.Flags().BoolVar(&yes, "yes", false, "do not ask for confirmation")
	return c
}
