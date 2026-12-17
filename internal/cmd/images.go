package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/cloud-barista/ai-adm/internal/envfile"
	"github.com/cloud-barista/ai-adm/internal/preflight"
	"github.com/cloud-barista/ai-adm/internal/runner"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

func (a *App) imagesCmd() *cobra.Command {
	c := &cobra.Command{Use: "images", Short: "Show and load the images the stack needs (there is no registry)"}
	c.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List the required images and whether Docker already has them",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			dir, err := a.workDir()
			if err != nil {
				return err
			}
			// Before the first install there is no .env, and the built-in image
			// names are exactly what the user needs to prepare. Any other read
			// error is reported.
			env := map[string]string{}
			e, err := envfile.Read(filepath.Join(dir, stack.EnvFile))
			switch {
			case err == nil:
				env = e
			case !errors.Is(err, fs.ErrNotExist):
				return err
			}
			imgs := preflight.Images(env)
			w := tabwriter.NewWriter(a.Out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "SERVICE\tIMAGE\tLOADED\tNOTE")
			missing := 0
			for _, s := range stack.Services() {
				ok := preflight.Present(contextOf(c), a.Runner, imgs[s.Name])
				note := ""
				if !ok && s.Pullable {
					note = "pulled on install"
				} else if !ok {
					missing++
					note = "load it"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.Name, imgs[s.Name], map[bool]string{true: "yes", false: "no"}[ok], note)
			}
			if err := w.Flush(); err != nil {
				return fmt.Errorf("write image list: %w", err)
			}
			if missing > 0 {
				return &preflight.ValidationError{Problems: []string{fmt.Sprintf("%d image(s) not loaded", missing)}}
			}
			return nil
		},
	})
	c.AddCommand(&cobra.Command{
		Use:   "load <file-or-directory>...",
		Short: "Load image archives made with `docker save` (.tar, .tar.gz, .tgz)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			var files []string
			for _, p := range args {
				fi, err := os.Stat(p)
				if err != nil {
					return &preflight.ValidationError{Problems: []string{fmt.Sprintf("Cannot read %s", p)}}
				}
				if !fi.IsDir() {
					files = append(files, p)
					continue
				}
				entries, err := os.ReadDir(p)
				if err != nil {
					return fmt.Errorf("read directory %s: %w", p, err)
				}
				for _, e := range entries {
					n := strings.ToLower(e.Name())
					if !e.IsDir() && (strings.HasSuffix(n, ".tar") || strings.HasSuffix(n, ".tar.gz") || strings.HasSuffix(n, ".tgz")) {
						files = append(files, filepath.Join(p, e.Name()))
					}
				}
			}
			if len(files) == 0 {
				return &preflight.ValidationError{Problems: []string{"No image archive found"}}
			}
			for _, f := range files {
				fmt.Fprintf(a.Out, "Loading %s\n", f)
				err := a.Runner.Run(contextOf(c), runner.Cmd{Name: "docker", Args: []string{"load", "--input", f}, Stdout: a.Out, Stderr: a.Err})
				if err != nil {
					return fmt.Errorf("load image archive %s: %w", f, err)
				}
			}
			return nil
		},
	})
	return c
}
