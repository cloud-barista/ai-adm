package preflight

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cloud-barista/ai-adm/internal/runner"
)

// loaded answers `docker image inspect` for the listed references only; every
// other command succeeds.
type loaded map[string]bool

func (l loaded) Run(_ context.Context, c runner.Cmd) error {
	if len(c.Args) >= 4 && c.Args[0] == "image" && c.Args[1] == "inspect" {
		if !l[c.Args[len(c.Args)-1]] {
			return errors.New("no such image")
		}
	}
	return nil
}

func TestPublicImagesAreNotRequiredToBeLoaded(t *testing.T) {
	r := loaded{"ai-api:local": true, "ai-web:local": true}
	if err := Check(context.Background(), r, t.TempDir(), map[string]string{}); err != nil {
		t.Fatalf("public images are pulled by compose, got %v", err)
	}
}

func TestAIMCMPImagesMustBeLoaded(t *testing.T) {
	r := loaded{"ai-web:local": true}
	err := Check(context.Background(), r, t.TempDir(), map[string]string{})
	var v *ValidationError
	if !errors.As(err, &v) || len(v.Problems) != 1 || !strings.Contains(v.Problems[0], "ai-api:local") {
		t.Fatalf("want one problem naming ai-api:local, got %v", err)
	}
}
