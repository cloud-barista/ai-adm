package cmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cloud-barista/ai-adm/internal/runner"
)

// fake records every command and answers by the first docker argument that matches.
type fake struct {
	calls    []string
	psJSON   string
	missing  map[string]bool // image refs docker does not hold
	noDaemon bool
	hideDir  bool // the engine cannot see the work directory
}

func (f *fake) Run(_ context.Context, c runner.Cmd) error {
	line := c.Name + " " + strings.Join(c.Args, " ")
	f.calls = append(f.calls, line)
	switch {
	case strings.Contains(line, "version --format"):
		if f.noDaemon {
			return errors.New("daemon down")
		}
	case strings.Contains(line, "image inspect"):
		for ref := range f.missing {
			if strings.HasSuffix(line, ref) {
				return errors.New("no such image")
			}
		}
	case strings.Contains(line, "docker run --rm"):
		if f.hideDir {
			return errors.New("not a file")
		}
	case strings.Contains(line, " ps "):
		if c.Stdout != nil {
			if _, err := c.Stdout.Write([]byte(f.psJSON)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f *fake) ran(sub string) bool {
	for _, c := range f.calls {
		if strings.Contains(c, sub) {
			return true
		}
	}
	return false
}

const allUp = `{"Service":"keycloak-db","State":"running","Health":"healthy","Status":"Up"}
{"Service":"keycloak","State":"running","Health":"healthy","Status":"Up"}
{"Service":"ai-api","State":"running","Health":"healthy","Status":"Up"}
{"Service":"ai-web","State":"running","Health":"healthy","Status":"Up"}
`

func run(t *testing.T, f *fake, in string, args ...string) (string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	app := &App{Runner: f, In: strings.NewReader(in), Out: &out, Err: &errb}
	root := New(app)
	root.SetArgs(args)
	err := root.ExecuteContext(context.Background())
	return out.String(), err
}

func TestInstallStartsStackAndKeepsEnv(t *testing.T) {
	dir := t.TempDir()
	f := &fake{psJSON: allUp}
	out, err := run(t, f, "", "--dir", dir, "install")
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	if !f.ran("compose --project-name aimcmp") || !f.ran("up --detach --wait --wait-timeout 300") {
		t.Fatalf("compose up not run: %v", f.calls)
	}
	envPath := filepath.Join(dir, ".env")
	fi, err := os.Stat(envPath)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf(".env missing or mode %v: %v", fi, err)
	}
	b, _ := os.ReadFile(envPath)
	if strings.Contains(out, string(b[strings.Index(string(b), "MCMP_KEYCLOAK_ADMIN_PASSWORD=")+29:][:10])) {
		t.Fatal("output leaks the admin password")
	}

	// A second install must not change the generated passwords.
	if _, err := run(t, f, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(envPath)
	if !bytes.Equal(b, b2) {
		t.Fatal(".env changed on the second install")
	}
}

func TestInstallStopsOnMissingImage(t *testing.T) {
	f := &fake{missing: map[string]bool{"ai-api:local": true}}
	_, err := run(t, f, "", "--dir", t.TempDir(), "install")
	if ExitCode(err) != 2 {
		t.Fatalf("want exit 2, got %d (%v)", ExitCode(err), err)
	}
	if !strings.Contains(err.Error(), "ai-api:local") {
		t.Fatalf("message should name the image: %v", err)
	}
	if f.ran(" up ") {
		t.Fatal("must not start the stack when an image is missing")
	}
}

func TestInstallWithoutDocker(t *testing.T) {
	f := &fake{noDaemon: true}
	_, err := run(t, f, "", "--dir", t.TempDir(), "install")
	if ExitCode(err) != 2 {
		t.Fatalf("want exit 2, got %d", ExitCode(err))
	}
}

func TestStatusReadyAndNotReady(t *testing.T) {
	dir := t.TempDir()
	f := &fake{psJSON: allUp}
	if _, err := run(t, f, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, f, "", "--dir", dir, "status")
	if err != nil || !strings.Contains(out, "Portal") {
		t.Fatalf("status: %v\n%s", err, out)
	}

	f.psJSON = strings.Replace(allUp, `"Service":"keycloak","State":"running","Health":"healthy"`, `"Service":"keycloak","State":"running","Health":"unhealthy"`, 1)
	_, err = run(t, f, "", "--dir", dir, "status")
	if !errors.As(err, new(NotReadyError)) || ExitCode(err) != 1 {
		t.Fatalf("want NotReadyError exit 1, got %v", err)
	}
}

func TestStatusJSONHasNoPassword(t *testing.T) {
	dir := t.TempDir()
	f := &fake{psJSON: allUp}
	if _, err := run(t, f, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, f, "", "--dir", dir, "-o", "json", "status")
	if err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(dir, ".env"))
	for _, l := range strings.Split(string(env), "\n") {
		if strings.HasPrefix(l, "MCMP_KEYCLOAK_ADMIN_PASSWORD=") {
			if pw := strings.TrimPrefix(l, "MCMP_KEYCLOAK_ADMIN_PASSWORD="); strings.Contains(out, pw) {
				t.Fatal("json status leaks the admin password")
			}
		}
	}
	if !strings.Contains(out, `"ready": true`) {
		t.Fatalf("unexpected json: %s", out)
	}
}

func TestStatusAbsentService(t *testing.T) {
	dir := t.TempDir()
	f := &fake{psJSON: allUp}
	if _, err := run(t, f, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}
	f.psJSON = ""
	out, err := run(t, f, "", "--dir", dir, "status")
	if !errors.As(err, new(NotReadyError)) || !strings.Contains(out, "absent") {
		t.Fatalf("want absent rows and not ready: %v\n%s", err, out)
	}
}

func TestUninstall(t *testing.T) {
	dir := t.TempDir()
	f := &fake{psJSON: allUp}
	if _, err := run(t, f, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}

	if _, err := run(t, f, "", "--dir", dir, "uninstall"); err != nil {
		t.Fatal(err)
	}
	if f.ran("--volumes") {
		t.Fatal("plain uninstall must keep the data")
	}

	// --purge without confirmation does nothing.
	f.calls = nil
	_, err := run(t, f, "no\n", "--dir", dir, "uninstall", "--purge")
	if ExitCode(err) != 2 || f.ran(" down ") {
		t.Fatalf("purge must be cancelled: %v %v", err, f.calls)
	}
	// Confirmed purge removes the volumes.
	if _, err := run(t, f, "yes\n", "--dir", dir, "uninstall", "--purge"); err != nil {
		t.Fatal(err)
	}
	if !f.ran("down --remove-orphans --volumes") {
		t.Fatalf("purge did not remove volumes: %v", f.calls)
	}
}

func TestUninstallNothingInstalled(t *testing.T) {
	_, err := run(t, &fake{}, "", "--dir", t.TempDir(), "uninstall")
	if ExitCode(err) != 2 {
		t.Fatalf("want exit 2, got %d", ExitCode(err))
	}
}

func TestImagesLoad(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "a.tar"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "b.tar.gz"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "note.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	f := &fake{}
	if _, err := run(t, f, "", "images", "load", d); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "docker load --input") {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("want 2 loads, got %d: %v", n, f.calls)
	}
	_, err := run(t, f, "", "images", "load", t.TempDir())
	if ExitCode(err) != 2 {
		t.Fatalf("empty directory should be a validation error, got %v", err)
	}
}

func TestInstallStopsWhenDockerCannotSeeDir(t *testing.T) {
	f := &fake{hideDir: true}
	_, err := run(t, f, "", "--dir", t.TempDir(), "install")
	if ExitCode(err) != 2 || !strings.Contains(err.Error(), "cannot see") {
		t.Fatalf("want exit 2 about the directory, got %v", err)
	}
	if f.ran(" up ") {
		t.Fatal("must not start the stack when the directory is not visible")
	}
}

// errReader fails every read.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("broken input") }

func TestPromptReadErrorsAreReported(t *testing.T) {
	dir := t.TempDir()
	f := &fake{psJSON: allUp}
	if _, err := run(t, f, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	app := &App{Runner: f, In: errReader{}, Out: &out, Err: &errb}
	root := New(app)
	root.SetArgs([]string{"--dir", dir, "uninstall", "--purge"})
	err := root.ExecuteContext(context.Background())
	if err == nil || !strings.Contains(err.Error(), "read confirmation") {
		t.Fatalf("want a read error, got %v", err)
	}
	if f.ran("--volumes") {
		t.Fatal("must not purge when the confirmation cannot be read")
	}
}

func TestImagesListBeforeInstallUsesBuiltInNames(t *testing.T) {
	out, err := run(t, &fake{}, "", "--dir", t.TempDir(), "images", "list")
	if err != nil || !strings.Contains(out, "ai-api:local") {
		t.Fatalf("images list before install: %v\n%s", err, out)
	}
}

func TestImagesListReportsUnreadableEnv(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".env"), 0o755); err != nil { // a directory cannot be read as a file
		t.Fatal(err)
	}
	if _, err := run(t, &fake{}, "", "--dir", dir, "images", "list"); err == nil {
		t.Fatal("an unreadable .env must be reported, not replaced by defaults")
	}
}
