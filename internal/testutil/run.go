package testutil

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// Options configure RunWith.
type Options struct {
	// Server is the fake server. When set, MEALIE_URL points to it and MEALIE_API_KEY is TestAPIKey.
	Server *MockServer
	// Stdin is the content of standard input.
	Stdin string
	// StdinTTY and StdoutTTY simulate a terminal.
	StdinTTY  bool
	StdoutTTY bool
	// Env adds or overrides environment variables. An empty value unsets a default.
	Env map[string]string
	// Secrets answers hidden prompts (API key input) in order.
	Secrets []string
	// Dir is the working directory where ./.env is looked up. Defaults to an empty temp dir.
	Dir string
}

// Result is the outcome of a command run.
type Result struct {
	Stdout string
	Stderr string
	Exit   int
	// ConfigPath is the isolated config file used by the run (MEALIE_CONFIG).
	ConfigPath string
}

type wrapper struct {
	cmdutil.Globals
}

// Run executes args against cmd with the global flags, pointed at srv (nil for local commands).
// cmd is a struct whose fields are commands, such as &catalog.TagCmd{}: its sub commands become top level, so
// args start with the sub command name ("list", "--per-page", "10"). The real environment, home directory and
// config file are never read or written.
func Run(t testing.TB, cmd any, srv *MockServer, args ...string) (stdout, stderr string, exit int) {
	t.Helper()
	r := RunWith(t, cmd, Options{Server: srv}, args...)
	return r.Stdout, r.Stderr, r.Exit
}

// RunWith is Run with stdin, terminal simulation and environment control.
func RunWith(t testing.TB, cmd any, opts Options, args ...string) Result {
	t.Helper()
	tmp := t.TempDir()
	env := map[string]string{
		"HOME":            filepath.Join(tmp, "home"),
		"XDG_CONFIG_HOME": filepath.Join(tmp, "xdg"),
		"MEALIE_CONFIG":   filepath.Join(tmp, "config", "config.yaml"),
	}
	if opts.Server != nil {
		env["MEALIE_URL"] = opts.Server.URL
		env["MEALIE_API_KEY"] = TestAPIKey
	}
	for k, v := range opts.Env {
		env[k] = v
	}
	dir := opts.Dir
	if dir == "" {
		dir = filepath.Join(tmp, "work")
	}
	secrets := append([]string(nil), opts.Secrets...)
	var stdout, stderr bytes.Buffer
	io := cmdutil.IO{
		Ctx:              context.Background(),
		Stdin:            strings.NewReader(opts.Stdin),
		Stdout:           &stdout,
		Stderr:           &stderr,
		StdinIsTerminal:  opts.StdinTTY,
		StdoutIsTerminal: opts.StdoutTTY,
		Getenv:           func(k string) string { return env[k] },
		Cwd:              dir,
		ReadSecret: func(prompt string) (string, error) {
			stderr.WriteString(prompt)
			if len(secrets) == 0 {
				return "", errors.New("testutil: no secret left to answer the prompt")
			}
			s := secrets[0]
			secrets = secrets[1:]
			return s, nil
		},
	}
	if opts.Server != nil {
		io.Transport = opts.Server.Client().Transport
	}
	code := cmdutil.Execute(&wrapper{}, args, io, kong.Embed(cmd))
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), Exit: code, ConfigPath: env["MEALIE_CONFIG"]}
}
