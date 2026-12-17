package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installFor(t *testing.T) (dir, password string) {
	t.Helper()
	dir = t.TempDir()
	if _, err := run(t, &fake{psJSON: allUp}, "", "--dir", dir, "install"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, ".env"))
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "MCMP_KEYCLOAK_ADMIN_PASSWORD="); ok {
			return dir, v
		}
	}
	t.Fatal("no admin password in .env")
	return
}

func TestCredentialsHidesPasswordUnlessRevealed(t *testing.T) {
	dir, pw := installFor(t)

	out, err := run(t, &fake{}, "", "--dir", dir, "credentials")
	if err != nil || strings.Contains(out, pw) || !strings.Contains(out, "--reveal") {
		t.Fatalf("password must be hidden: %v\n%s", err, out)
	}
	out, err = run(t, &fake{}, "", "--dir", dir, "credentials", "--reveal")
	if err != nil || !strings.Contains(out, pw) {
		t.Fatalf("--reveal must print the password: %v\n%s", err, out)
	}
	out, _ = run(t, &fake{}, "", "--dir", dir, "-o", "json", "credentials")
	if strings.Contains(out, pw) {
		t.Fatal("json must hide the password too")
	}
	out, _ = run(t, &fake{}, "", "--dir", dir, "-o", "json", "credentials", "--reveal")
	var m map[string]string
	if err := json.Unmarshal([]byte(out), &m); err != nil || m["adminPassword"] != pw {
		t.Fatalf("json reveal: %v %s", err, out)
	}
}

func TestCredentialsNothingInstalled(t *testing.T) {
	_, err := run(t, &fake{}, "", "--dir", t.TempDir(), "credentials")
	if ExitCode(err) != 2 {
		t.Fatalf("want exit 2, got %v", err)
	}
}

// keycloakStub accepts one admin password and records the reset in the master
// realm and in the portal realm (which has the same administrator).
func keycloakStub(t *testing.T, current string) (*httptest.Server, *string) {
	t.Helper()
	srv, master, _ := keycloakStubRealms(t, current, `[{"id":"p1"}]`)
	return srv, master
}

// keycloakStubRealms is keycloakStub with the portal realm's user lookup
// answer given (an empty list means that administrator does not exist).
func keycloakStubRealms(t *testing.T, current, portalUsers string) (*httptest.Server, *string, *string) {
	t.Helper()
	var masterPassword, portalPassword string
	mux := http.NewServeMux()
	mux.HandleFunc("POST /realms/master/protocol/openid-connect/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		if r.Form.Get("password") != current {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusUnauthorized)
			return
		}
		if _, err := w.Write([]byte(`{"access_token":"tok"}`)); err != nil {
			t.Error(err)
		}
	})
	realm := func(name, users, id string, record *string) {
		mux.HandleFunc("GET /admin/realms/"+name+"/users", func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer tok" {
				http.Error(w, "", http.StatusUnauthorized)
				return
			}
			if _, err := w.Write([]byte(users)); err != nil {
				t.Error(err)
			}
		})
		mux.HandleFunc("PUT /admin/realms/"+name+"/users/"+id+"/reset-password", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Value     string `json:"value"`
				Temporary bool   `json:"temporary"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body.Temporary {
				t.Error("password must not be temporary")
			}
			*record = body.Value
			w.WriteHeader(http.StatusNoContent)
		})
	}
	realm("master", `[{"id":"u1"}]`, "u1", &masterPassword)
	realm("ai-mcmp", portalUsers, "p1", &portalPassword)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &masterPassword, &portalPassword
}

func runWithKeycloak(t *testing.T, base, in string, args ...string) (string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	app := &App{Runner: &fake{}, In: strings.NewReader(in), Out: &out, Err: &errb,
		keycloakBase: func(map[string]string) string { return base }}
	root := New(app)
	root.SetArgs(args)
	err := root.ExecuteContext(context.Background())
	return out.String(), err
}

func TestSetPasswordChangesKeycloakAndEnv(t *testing.T) {
	dir, pw := installFor(t)
	srv, got := keycloakStub(t, pw)

	out, err := runWithKeycloak(t, srv.URL, "a-new-Passw0rd\n", "--dir", dir, "admin", "set-password", "--password-stdin")
	if err != nil {
		t.Fatalf("set-password: %v\n%s", err, out)
	}
	if *got != "a-new-Passw0rd" {
		t.Fatalf("Keycloak got %q", *got)
	}
	env, _ := os.ReadFile(filepath.Join(dir, ".env"))
	if !strings.Contains(string(env), "MCMP_KEYCLOAK_ADMIN_PASSWORD=a-new-Passw0rd\n") || strings.Contains(string(env), pw) {
		t.Fatalf(".env not updated:\n%s", env)
	}
	if fi, _ := os.Stat(filepath.Join(dir, ".env")); fi.Mode().Perm() != 0o600 {
		t.Fatalf(".env mode %v", fi.Mode().Perm())
	}
	if strings.Contains(out, "a-new-Passw0rd") {
		t.Fatal("output must not echo the password")
	}
	// the database password line is untouched
	if !strings.Contains(string(env), "MCMP_KEYCLOAK_DB_PASSWORD=") {
		t.Fatal("other keys must survive")
	}
}

func TestSetPasswordAlsoChangesThePortalAdmin(t *testing.T) {
	dir, pw := installFor(t)
	srv, master, portal := keycloakStubRealms(t, pw, `[{"id":"p1"}]`)
	if _, err := runWithKeycloak(t, srv.URL, "a-new-Passw0rd\n", "--dir", dir, "admin", "set-password", "--password-stdin"); err != nil {
		t.Fatal(err)
	}
	if *master != "a-new-Passw0rd" || *portal != "a-new-Passw0rd" {
		t.Fatalf("master %q portal %q", *master, *portal)
	}
}

func TestSetPasswordWithoutAPortalAdmin(t *testing.T) {
	dir, pw := installFor(t)
	srv, master, portal := keycloakStubRealms(t, pw, `[]`) // that administrator was removed
	if _, err := runWithKeycloak(t, srv.URL, "a-new-Passw0rd\n", "--dir", dir, "admin", "set-password", "--password-stdin"); err != nil {
		t.Fatal(err)
	}
	if *master != "a-new-Passw0rd" || *portal != "" {
		t.Fatalf("master %q portal %q", *master, *portal)
	}
}

func TestSetPasswordRejections(t *testing.T) {
	dir, pw := installFor(t)
	srv, got := keycloakStub(t, pw)

	for name, c := range map[string]struct {
		in   string
		args []string
	}{
		"no stdin flag": {"a-new-Passw0rd\n", []string{"--dir", dir, "admin", "set-password"}},
		"too short":     {"short\n", []string{"--dir", dir, "admin", "set-password", "--password-stdin"}},
	} {
		if _, err := runWithKeycloak(t, srv.URL, c.in, c.args...); ExitCode(err) != 2 {
			t.Fatalf("%s: want exit 2, got %v", name, err)
		}
	}
	if *got != "" {
		t.Fatal("nothing must reach Keycloak on a rejected request")
	}

	// The saved password no longer matches Keycloak (changed in the console).
	srv2, got2 := keycloakStub(t, "something-else")
	_, err := runWithKeycloak(t, srv2.URL, "a-new-Passw0rd\n", "--dir", dir, "admin", "set-password", "--password-stdin")
	if ExitCode(err) != 2 || !strings.Contains(err.Error(), "rejected") || *got2 != "" {
		t.Fatalf("stale .env password: %v", err)
	}
	env, _ := os.ReadFile(filepath.Join(dir, ".env"))
	if !strings.Contains(string(env), pw) {
		t.Fatal(".env must not change when Keycloak refuses")
	}
}

func TestSetPasswordKeycloakDown(t *testing.T) {
	dir, _ := installFor(t)
	srv, _ := keycloakStub(t, "x")
	base := srv.URL
	srv.Close()
	_, err := runWithKeycloak(t, base, "a-new-Passw0rd\n", "--dir", dir, "admin", "set-password", "--password-stdin")
	if err == nil || ExitCode(err) != 1 || !strings.Contains(err.Error(), "aimcmp status") {
		t.Fatalf("want a hint to check status, got %v", err)
	}
}
