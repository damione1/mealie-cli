package setup_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/setup"
	"github.com/damione1/mealie-cli/internal/config"
	"github.com/damione1/mealie-cli/internal/testutil"
)

type cmds struct {
	Setup  setup.SetupCmd  `cmd:""`
	Config setup.ConfigCmd `cmd:""`
}

// noEnv clears the URL and key that testutil sets when a server is given.
var noEnv = map[string]string{"MEALIE_URL": "", "MEALIE_API_KEY": ""}

func expectVerify(srv *testutil.MockServer, key string) {
	srv.Expect("GET", "/api/app/about").Header("Authorization", "Bearer "+key).Reply(200, `{"version":"v3.33.0"}`)
	srv.Expect("GET", "/api/users/self").Header("Authorization", "Bearer "+key).
		Reply(200, `{"id":"u1","username":"cook","admin":true,"email":"cook@example.com"}`)
}

func readConfig(t *testing.T, path string) *config.File {
	t.Helper()
	f, err := config.Load(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("config mode %o", fi.Mode().Perm())
	}
	return f
}

func TestSetupFlags(t *testing.T) {
	srv := testutil.Server(t)
	expectVerify(srv, "newkey")
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Server: srv, Env: noEnv},
		"setup", "--url", srv.URL+"/api/", "--api-key", "newkey")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	testutil.AssertJSON(t, r.Stdout, map[string]any{
		"config_path": r.ConfigPath, "url": srv.URL,
		"user": map[string]any{"username": "cook", "admin": true}, "server_version": "v3.33.0",
	})
	if f := readConfig(t, r.ConfigPath); f.URL != srv.URL || f.APIKey != "newkey" {
		t.Errorf("saved %+v", f)
	}
}

func TestSetupAPIKeyStdin(t *testing.T) {
	srv := testutil.Server(t)
	expectVerify(srv, "piped")
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Server: srv, Env: noEnv, Stdin: "piped\n"},
		"setup", "--url", srv.URL, "--api-key-stdin")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	if f := readConfig(t, r.ConfigPath); f.APIKey != "piped" {
		t.Errorf("saved %+v", f)
	}
}

func TestSetupFromEnvironment(t *testing.T) {
	srv := testutil.Server(t)
	expectVerify(srv, testutil.TestAPIKey)
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Server: srv}, "setup")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	if f := readConfig(t, r.ConfigPath); f.URL != srv.URL || f.APIKey != testutil.TestAPIKey {
		t.Errorf("saved %+v", f)
	}
}

func TestSetupUnauthorizedWritesNothing(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about").AnyAuth().Reply(200, `{"version":"v3.33.0"}`)
	srv.Expect("GET", "/api/users/self").AnyAuth().Reply(401, `{"detail":"Not authenticated"}`)
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Server: srv, Env: noEnv}, "setup", "--url", srv.URL, "--api-key", "bad")
	if r.Exit != 4 {
		t.Errorf("exit %d: %s", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stderr, "get_logged_in_user_api_users_self_get") {
		t.Errorf("operation missing from error: %s", r.Stderr)
	}
	if _, err := os.Stat(r.ConfigPath); !os.IsNotExist(err) {
		t.Errorf("config written despite 401: %v", err)
	}
}

func TestSetupVersionMismatchWarns(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about").AnyAuth().Reply(200, `{"version":"v9.0.0"}`)
	srv.Expect("GET", "/api/users/self").AnyAuth().Reply(200, `{"username":"cook","admin":false}`)
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Server: srv, Env: noEnv}, "setup", "--url", srv.URL, "--api-key", "k")
	if r.Exit != 0 || !strings.Contains(r.Stderr, "warning: server version v9.0.0") {
		t.Errorf("exit %d: %s", r.Exit, r.Stderr)
	}
}

func TestSetupMissingValuesWithoutTerminal(t *testing.T) {
	r := testutil.RunWith(t, &cmds{}, testutil.Options{}, "setup", "--api-key", "k")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 2 || kind != "usage" || !strings.Contains(r.Stderr, "--url") {
		t.Errorf("missing url: exit %d %s", r.Exit, r.Stderr)
	}
	r = testutil.RunWith(t, &cmds{}, testutil.Options{}, "setup", "--url", "https://mealie.example.com")
	if r.Exit != 2 || !strings.Contains(r.Stderr, "--api-key") {
		t.Errorf("missing key: exit %d %s", r.Exit, r.Stderr)
	}
	r = testutil.RunWith(t, &cmds{}, testutil.Options{}, "setup", "--url", "mealie.example.com", "--api-key", "k", "--no-verify")
	if r.Exit != 2 {
		t.Errorf("invalid url: exit %d %s", r.Exit, r.Stderr)
	}
}

func TestSetupInteractive(t *testing.T) {
	r := testutil.RunWith(t, &cmds{}, testutil.Options{
		StdinTTY: true,
		Stdin:    "https://mealie.example.com/\n",
		Secrets:  []string{"typed-key"},
	}, "setup", "--no-verify")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stderr, "Mealie URL: ") || !strings.Contains(r.Stderr, "API key: ") {
		t.Errorf("prompts: %q", r.Stderr)
	}
	testutil.AssertJSON(t, r.Stdout, map[string]any{"config_path": r.ConfigPath, "url": "https://mealie.example.com"})
	if f := readConfig(t, r.ConfigPath); f.APIKey != "typed-key" {
		t.Errorf("saved %+v", f)
	}
}

func TestSetupInteractiveKeepsCurrentValues(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	if err := config.Save(cfg, config.File{URL: "https://mealie.example.com", APIKey: "old-key"}); err != nil {
		t.Fatal(err)
	}
	r := testutil.RunWith(t, &cmds{}, testutil.Options{StdinTTY: true, Stdin: "\n", Secrets: []string{""}},
		"setup", "--no-verify", "--config", cfg)
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	if !strings.Contains(r.Stderr, "Mealie URL [https://mealie.example.com]: ") {
		t.Errorf("prompt %q", r.Stderr)
	}
	if f := readConfig(t, cfg); f.URL != "https://mealie.example.com" || f.APIKey != "old-key" {
		t.Errorf("saved %+v", f)
	}
}

func TestConfigShow(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	if err := config.Save(cfg, config.File{URL: "https://mealie.example.com", APIKey: "abcdefgh"}); err != nil {
		t.Fatal(err)
	}
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Env: map[string]string{"MEALIE_CONFIG": cfg, "MEALIE_URL": "https://other.example.com"}},
		"config", "show")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	testutil.AssertJSON(t, r.Stdout, map[string]any{
		"config_path": cfg,
		"url":         map[string]any{"value": "https://other.example.com", "source": "env"},
		"api_key":     map[string]any{"value": "abcd***", "source": "file"},
	})
}

func TestConfigPath(t *testing.T) {
	r := testutil.RunWith(t, &cmds{}, testutil.Options{Env: map[string]string{"MEALIE_CONFIG": "", "XDG_CONFIG_HOME": "/xdg"}}, "config", "path")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	testutil.AssertJSON(t, r.Stdout, `{"config_path":"/xdg/mealie-cli/config.yaml"}`)
}
