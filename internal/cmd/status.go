package cmd

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/envfile"
	"github.com/cloud-barista/ai-adm/internal/stack"
	"github.com/cloud-barista/ai-adm/internal/status"
)

func (a *App) statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the state of each service and where to reach it",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			dir, err := a.workDir()
			if err != nil {
				return err
			}
			if err := installed(dir); err != nil {
				return err
			}
			return a.printStatus(c, dir)
		},
	}
}

type endpoints struct {
	Portal        string `json:"portal"`
	Keycloak      string `json:"keycloak"`
	KeycloakAdmin string `json:"keycloakAdmin"`
	SecretsFile   string `json:"secretsFile"`
}

type statusReport struct {
	Ready     bool         `json:"ready"`
	Services  []status.Row `json:"services"`
	Endpoints endpoints    `json:"endpoints"`
}

// printStatus lists the containers and prints the report. It returns
// NotReadyError when any service is not ready. Passwords are never printed:
// the report only names the file that holds them.
func (a *App) printStatus(c *cobra.Command, dir string) error {
	if err := a.checkOutput(); err != nil {
		return err
	}
	cs, err := a.compose(dir).PS(contextOf(c))
	if err != nil {
		return err
	}
	rows := status.Evaluate(cs)

	envPath := filepath.Join(dir, stack.EnvFile)
	env, err := envfile.Read(envPath)
	if err != nil {
		return err
	}
	rep := statusReport{
		Ready:    status.AllReady(rows),
		Services: rows,
		Endpoints: endpoints{
			Portal:        "http://localhost:" + env["MCMP_WEB_PORT"],
			Keycloak:      env["MCMP_KEYCLOAK_URL"],
			KeycloakAdmin: env["MCMP_KEYCLOAK_ADMIN"],
			SecretsFile:   envPath,
		},
	}

	if a.output == "json" {
		enc := json.NewEncoder(a.Out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return fmt.Errorf("write status: %w", err)
		}
	} else {
		w := tabwriter.NewWriter(a.Out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "SERVICE\tSTATE\tHEALTH\tREADY\tDETAIL")
		for _, r := range rows {
			ready := "no"
			if r.Ready {
				ready = "yes"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", r.Service, r.State, dash(r.Health), ready, r.Detail)
		}
		if err := w.Flush(); err != nil {
			return fmt.Errorf("write status: %w", err)
		}
		fmt.Fprintf(a.Out, "\nPortal         %s\nKeycloak       %s  (admin user: %s)\nAdmin password: aimcmp credentials --reveal   (change: aimcmp admin set-password --help)\n",
			rep.Endpoints.Portal, rep.Endpoints.Keycloak, rep.Endpoints.KeycloakAdmin)
	}
	if !rep.Ready {
		return NotReadyError{}
	}
	return nil
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
