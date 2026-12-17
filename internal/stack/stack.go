// Package stack describes the services aimcmp brings up and carries the compose
// files that start them. The service list and image defaults live here only;
// the generated .env and the compose file take them from this package.
package stack

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed assets/docker-compose.yml assets/realm-ai-mcmp.json assets/themes
var assets embed.FS

// ProjectName is the compose project every aimcmp command works on.
const ProjectName = "aimcmp"

// Files written into the working directory.
const (
	ComposeFile = "docker-compose.yml"
	RealmFile   = "realm-ai-mcmp.json"
	// ThemesDir holds the Keycloak themes (the AI-MCMP sign-in pages).
	ThemesDir = "themes"
	EnvFile   = ".env"
)

// Service is one compose service aimcmp manages.
type Service struct {
	Name     string // compose service name
	ImageKey string // .env key holding its image reference
	Image    string // default image reference (pinned to an exact version)
	Pullable bool   // public image that compose may pull when it is not loaded
}

// Services lists the managed services in start order.
func Services() []Service {
	return []Service{
		{Name: "keycloak-db", ImageKey: "MCMP_POSTGRES_IMAGE", Image: "postgres:16.16-alpine", Pullable: true},
		{Name: "keycloak", ImageKey: "MCMP_KEYCLOAK_IMAGE", Image: "quay.io/keycloak/keycloak:26.8.3", Pullable: true},
		{Name: "ai-api", ImageKey: "MCMP_AIAPI_IMAGE", Image: "ai-api:local"},
		{Name: "ai-web", ImageKey: "MCMP_AIWEB_IMAGE", Image: "ai-web:local"},
	}
}

// WriteAssets writes the compose file, the realm file and the Keycloak themes
// into dir. Existing files are replaced so a newer aimcmp always installs its
// own definition.
func WriteAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create work directory: %w", err)
	}
	for _, name := range []string{ComposeFile, RealmFile} {
		b, err := assets.ReadFile("assets/" + name)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return writeTree(dir, "assets/"+ThemesDir)
}

// writeTree copies the embedded directory root (under assets/) to the same
// relative path below dir.
func writeTree(dir, root string) error {
	return fs.WalkDir(assets, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", p, err)
		}
		dst := filepath.Join(dir, strings.TrimPrefix(p, "assets/"))
		if d.IsDir() {
			if err := os.MkdirAll(dst, 0o755); err != nil {
				return fmt.Errorf("create %s: %w", dst, err)
			}
			return nil
		}
		b, err := assets.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read embedded %s: %w", p, err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", dst, err)
		}
		return nil
	})
}
