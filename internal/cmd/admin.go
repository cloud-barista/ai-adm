package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/envfile"
	"github.com/cloud-barista/ai-adm/internal/keycloak"
	"github.com/cloud-barista/ai-adm/internal/preflight"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

const minPasswordLength = 8

func (a *App) adminCmd() *cobra.Command {
	c := &cobra.Command{Use: "admin", Short: "Manage the Keycloak admin account"}
	var fromStdin bool
	set := &cobra.Command{
		Use:   "set-password --password-stdin",
		Short: "Change the Keycloak admin password (the new one is read from standard input)",
		Long: "Change the Keycloak admin password and record it in the .env, so that\n" +
			"`aimcmp credentials --reveal` keeps showing the current one.\n\n" +
			"The new password is read from standard input so that it does not appear in the\n" +
			"process list. To type it without it being shown or saved in the shell history:\n\n" +
			"  read -rs PW && printf '%s' \"$PW\" | aimcmp admin set-password --password-stdin\n\n" +
			"The stack must be running. The database password cannot be changed this way.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if !fromStdin {
				return &preflight.ValidationError{Problems: []string{"Give the new password on standard input with --password-stdin"}}
			}
			line, err := bufio.NewReader(a.In).ReadString('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				return fmt.Errorf("read the new password: %w", err)
			}
			newPassword := strings.TrimRight(line, "\r\n")
			if len(newPassword) < minPasswordLength {
				return &preflight.ValidationError{Problems: []string{fmt.Sprintf("Password must be at least %d characters", minPasswordLength)}}
			}

			dir, err := a.workDir()
			if err != nil {
				return err
			}
			if err := installed(dir); err != nil {
				return err
			}
			path := filepath.Join(dir, stack.EnvFile)
			env, err := envfile.Read(path)
			if err != nil {
				return &preflight.ValidationError{Problems: []string{fmt.Sprintf("Cannot read %s (run `aimcmp install`)", path)}}
			}

			base := a.keycloakBaseURL(env)
			err = keycloak.New(base).SetAdminPassword(contextOf(c), env["MCMP_KEYCLOAK_ADMIN"], env["MCMP_KEYCLOAK_ADMIN_PASSWORD"], newPassword)
			switch {
			case errors.Is(err, keycloak.ErrCredentials):
				return &preflight.ValidationError{Problems: []string{fmt.Sprintf(
					"Keycloak rejected the admin password saved in %s. If it was changed in the Keycloak console, put the current one in MCMP_KEYCLOAK_ADMIN_PASSWORD first", path)}}
			case err != nil:
				return fmt.Errorf("change the admin password (is the stack running? check `aimcmp status`): %w", err)
			}
			if err := envfile.Set(path, "MCMP_KEYCLOAK_ADMIN_PASSWORD", newPassword); err != nil {
				return fmt.Errorf("the password was changed in Keycloak but %s could not be updated, write it there yourself: %w", path, err)
			}
			fmt.Fprintln(a.Out, "Admin password changed. Show it with: aimcmp credentials --reveal")
			return nil
		},
	}
	set.Flags().BoolVar(&fromStdin, "password-stdin", false, "read the new password from standard input")
	c.AddCommand(set)
	return c
}
