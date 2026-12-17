// Package preflight checks, before anything starts, that the host can run the
// stack: Docker and Compose answer and every image that is not public is already loaded.
package preflight

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloud-barista/ai-adm/internal/runner"
	"github.com/cloud-barista/ai-adm/internal/stack"
)

// ValidationError means the request cannot be carried out as it stands (exit
// code 2), as opposed to a command that ran and failed.
type ValidationError struct{ Problems []string }

func (e *ValidationError) Error() string { return strings.Join(e.Problems, "\n") }

// Images returns the image reference of every service, taking the .env value
// over the built-in default.
func Images(env map[string]string) map[string]string {
	imgs := map[string]string{}
	for _, s := range stack.Services() {
		ref := s.Image
		if v := env[s.ImageKey]; v != "" {
			ref = v
		}
		imgs[s.Name] = ref
	}
	return imgs
}

// Present reports whether the Docker daemon holds the image.
func Present(ctx context.Context, r runner.Runner, ref string) bool {
	return r.Run(ctx, runner.Cmd{Name: "docker", Args: []string{"image", "inspect", "--format", "{{.Id}}", ref}}) == nil
}

// Check returns a *ValidationError listing everything that is missing. dir is
// the work directory the compose file will mount files from.
func Check(ctx context.Context, r runner.Runner, dir string, env map[string]string) error {
	var problems []string
	if err := r.Run(ctx, runner.Cmd{Name: "docker", Args: []string{"version", "--format", "{{.Server.Version}}"}}); err != nil {
		problems = append(problems, "Docker is not running or not installed")
		return &ValidationError{Problems: problems}
	}
	if err := r.Run(ctx, runner.Cmd{Name: "docker", Args: []string{"compose", "version", "--short"}}); err != nil {
		problems = append(problems, "Docker Compose v2 is not installed")
	}
	imgs := Images(env)
	for _, s := range stack.Services() {
		// Public images are pulled by compose on install when they are not loaded.
		if !s.Pullable && !Present(ctx, r, imgs[s.Name]) {
			problems = append(problems, fmt.Sprintf("Image not loaded: %s (run `aimcmp images load <dir>`)", imgs[s.Name]))
		}
	}
	if len(problems) == 0 && !visibleToDocker(ctx, r, dir, localImage(imgs)) {
		problems = append(problems, fmt.Sprintf("Docker cannot see %s: choose a directory it shares (with Colima or Docker Desktop, one under your home directory) using --dir", dir))
	}
	if len(problems) > 0 {
		return &ValidationError{Problems: problems}
	}
	return nil
}

// localImage returns an image that must already be loaded, so the mount check
// never depends on a pull.
func localImage(imgs map[string]string) string {
	for _, s := range stack.Services() {
		if !s.Pullable {
			return imgs[s.Name]
		}
	}
	return ""
}

// visibleToDocker mounts dir read-only into a throwaway container and looks for
// the realm file. When the engine runs in a VM that does not share dir, Docker
// silently mounts an empty folder instead, and Keycloak then starts without
// the realm.
func visibleToDocker(ctx context.Context, r runner.Runner, dir, image string) bool {
	return r.Run(ctx, runner.Cmd{Name: "docker", Args: []string{
		"run", "--rm", "--pull", "never", "--entrypoint", "test",
		"--volume", dir + ":/work:ro", image, "-f", "/work/" + stack.RealmFile,
	}}) == nil
}
