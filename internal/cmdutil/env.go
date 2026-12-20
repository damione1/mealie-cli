package cmdutil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/damione1/mealie-cli/internal/config"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// IO holds everything a command may read from or write to the outside world. cli.Main fills it from the process;
// testutil fills it with buffers, a fake environment and temp directories.
type IO struct {
	Ctx              context.Context
	Stdin            io.Reader
	Stdout           io.Writer
	Stderr           io.Writer
	StdinIsTerminal  bool
	StdoutIsTerminal bool
	// Getenv replaces os.Getenv. Empty values count as unset.
	Getenv func(string) string
	// Cwd is where ./.env is looked up.
	Cwd string
	// ReadSecret reads a line without echo (an API key prompt). Only called when StdinIsTerminal.
	ReadSecret func(prompt string) (string, error)
	// Transport is the base HTTP transport, http.DefaultTransport when nil.
	Transport http.RoundTripper
}

// Env is the runtime passed to every Run method.
type Env struct {
	IO
	Ctx     context.Context
	Globals *Globals
	// Operation is the operationId reported in errors. Set automatically for single operation commands.
	Operation string

	settings    *config.Settings
	settingsErr error
	resolved    bool
	client      *mealie.Client
	columns     Columns
	outPath     string
}

// SetOperation records which operation a variant command runs.
func (e *Env) SetOperation(id string) { e.Operation = id }

// ConfigOptions returns the inputs for internal/config built from the global flags and IO.
func (e *Env) ConfigOptions() config.Options {
	return config.Options{
		FlagURL:     e.Globals.URL,
		FlagAPIKey:  e.Globals.APIKey,
		FlagConfig:  e.Globals.Config,
		FlagEnvFile: e.Globals.EnvFile,
		Getenv:      e.Getenv,
		Cwd:         e.Cwd,
		Warn:        e.Stderr,
	}
}

// Settings resolves the effective configuration once.
func (e *Env) Settings() (*config.Settings, error) {
	if !e.resolved {
		e.resolved = true
		e.settings, e.settingsErr = config.Resolve(e.ConfigOptions())
		var ue *config.InvalidURLError
		switch {
		case errors.As(e.settingsErr, &ue) && ue.Source == config.SourceFlag:
			e.settingsErr = Usagef("--url: %v", ue.Err)
		case e.settingsErr != nil:
			e.settingsErr = Configf("%v", e.settingsErr)
		}
	}
	return e.settings, e.settingsErr
}

// RequireAuth fails with a config error when no API key is configured.
func (e *Env) RequireAuth() error {
	s, err := e.Settings()
	if err != nil {
		return err
	}
	if s.APIKey == "" {
		return Configf("no API key configured: run 'mealie setup' or set MEALIE_API_KEY")
	}
	return nil
}

// Client returns the API client for the configured server. When the configuration is unusable the client still
// exists, but every request fails with the config error, so commands can always write
// return env.Print(env.Client().Method(...)).
func (e *Env) Client() *mealie.Client {
	if e.client != nil {
		return e.client
	}
	s, err := e.Settings()
	if err == nil && s.URL == "" {
		err = Configf("no Mealie URL configured: run 'mealie setup' or set MEALIE_URL")
	}
	if err != nil {
		c, _ := mealie.NewClient("http://unconfigured.invalid", mealie.WithHTTPClient(failingDoer{err}))
		e.client = c
		return c
	}
	e.client = e.NewClient(s.URL, s.APIKey, false)
	return e.client
}

// NoRedirectClient is Client without following redirects, for browser flow endpoints. Print reports a 3xx as
// {"status": ..., "location": ...}.
func (e *Env) NoRedirectClient() *mealie.Client {
	s, err := e.Settings()
	if err == nil && s.URL == "" {
		err = Configf("no Mealie URL configured: run 'mealie setup' or set MEALIE_URL")
	}
	if err != nil {
		c, _ := mealie.NewClient("http://unconfigured.invalid", mealie.WithHTTPClient(failingDoer{err}))
		return c
	}
	return e.NewClient(s.URL, s.APIKey, true)
}

// NewClient builds a client for an explicit server and key (used by setup before anything is saved).
func (e *Env) NewClient(baseURL, apiKey string, noRedirect bool) *mealie.Client {
	c, err := mealie.NewClient(baseURL,
		mealie.WithHTTPClient(e.HTTPClient(noRedirect)),
		mealie.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			if apiKey != "" {
				req.Header.Set("Authorization", "Bearer "+apiKey)
			}
			if e.Globals.Lang != "" && req.Header.Get("Accept-Language") == "" {
				req.Header.Set("Accept-Language", e.Globals.Lang)
			}
			return nil
		}))
	if err != nil {
		c, _ = mealie.NewClient("http://unconfigured.invalid", mealie.WithHTTPClient(failingDoer{Configf("%v", err)}))
	}
	return c
}

// HTTPClient returns the http.Client used by API clients, with timeout and verbose logging applied.
func (e *Env) HTTPClient(noRedirect bool) *http.Client {
	base := e.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	var rt http.RoundTripper = base
	if e.Globals.Verbose {
		rt = &logTransport{base: base, w: e.Stderr}
	}
	hc := &http.Client{Transport: &headerTimeout{base: rt, d: e.Globals.Timeout}}
	if noRedirect {
		hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return hc
}

// headerTimeout bounds the wait for response headers only, so event streams and large downloads are not cut.
type headerTimeout struct {
	base http.RoundTripper
	d    time.Duration
}

func (h *headerTimeout) RoundTrip(req *http.Request) (*http.Response, error) {
	if h.d <= 0 {
		return h.base.RoundTrip(req)
	}
	ctx, cancel := context.WithCancel(req.Context())
	timer := time.AfterFunc(h.d, cancel)
	resp, err := h.base.RoundTrip(req.WithContext(ctx))
	if !timer.Stop() {
		if err == nil {
			resp.Body.Close()
		}
		cancel()
		return nil, fmt.Errorf("no response within %s (raise --timeout)", h.d)
	}
	if err != nil {
		cancel()
		return nil, err
	}
	resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.cancel()
	return err
}

type failingDoer struct{ err error }

func (f failingDoer) Do(*http.Request) (*http.Response, error) { return nil, f.err }

type logTransport struct {
	base http.RoundTripper
	w    io.Writer
}

// RoundTrip logs method, URL without query, status and duration. Headers and bodies are never logged.
func (l *logTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := l.base.RoundTrip(req)
	u := *req.URL
	u.RawQuery = ""
	if err != nil {
		fmt.Fprintf(l.w, "%s %s -> error: %v (%s)\n", req.Method, u.String(), err, time.Since(start).Round(time.Millisecond))
		return resp, err
	}
	fmt.Fprintf(l.w, "%s %s -> %d (%s)\n", req.Method, u.String(), resp.StatusCode, time.Since(start).Round(time.Millisecond))
	return resp, err
}

// DefaultIO describes the real process.
func DefaultIO(ctx context.Context, stdinTTY, stdoutTTY bool, readSecret func(string) (string, error)) IO {
	cwd, _ := os.Getwd()
	return IO{
		Ctx:              ctx,
		Stdin:            os.Stdin,
		Stdout:           os.Stdout,
		Stderr:           os.Stderr,
		StdinIsTerminal:  stdinTTY,
		StdoutIsTerminal: stdoutTTY,
		Getenv:           os.Getenv,
		Cwd:              cwd,
		ReadSecret:       readSecret,
	}
}
