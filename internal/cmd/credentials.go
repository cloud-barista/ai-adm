package cmd

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/envfile"
	"github.com/cloud-barista/ai-adm/internal/preflight"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

const hiddenPassword = "(hidden, use --reveal)"

func (a *App) credentialsCmd() *cobra.Command {
	var reveal bool
	c := &cobra.Command{
		Use:   "credentials",
		Short: "Show where to log in and the Keycloak admin account",
		Long: "Show the portal and Keycloak addresses and the Keycloak admin account.\n" +
			"The password is hidden unless --reveal is given.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if err := a.checkOutput(); err != nil {
				return err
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
			password := hiddenPassword
			if reveal {
				password = env["MCMP_KEYCLOAK_ADMIN_PASSWORD"]
			}
			if a.output == "json" {
				out := map[string]string{
					"portal":        "http://localhost:" + env["MCMP_WEB_PORT"],
					"keycloak":      env["MCMP_KEYCLOAK_URL"],
					"adminUser":     env["MCMP_KEYCLOAK_ADMIN"],
					"adminPassword": password,
				}
				enc := json.NewEncoder(a.Out)
				enc.SetIndent("", "  ")
				return enc.Encode(out)
			}
			fmt.Fprintf(a.Out, "Portal          http://localhost:%s\n", env["MCMP_WEB_PORT"])
			fmt.Fprintf(a.Out, "Keycloak        %s\n", env["MCMP_KEYCLOAK_URL"])
			fmt.Fprintf(a.Out, "Admin user      %s\n", env["MCMP_KEYCLOAK_ADMIN"])
			fmt.Fprintf(a.Out, "Admin password  %s\n", password)
			if !reveal {
				fmt.Fprintln(a.Out, "\nShow the password:    aimcmp credentials --reveal")
			}
			fmt.Fprintln(a.Out, "Change the password:  aimcmp admin set-password --help")
			return nil
		},
	}
	c.Flags().BoolVar(&reveal, "reveal", false, "print the admin password")
	return c
}
