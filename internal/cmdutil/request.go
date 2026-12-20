package cmdutil

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/damione1/mealie-cli/internal/mealie"
)

// Get sends a GET for path (already escaped, starting with /api/) through the configured client, so the base URL,
// auth and language editors, timeout and verbose log all apply. It exists for operations whose generated method takes
// a union path parameter that cannot be built outside package mealie.
func (e *Env) Get(path string) (*http.Response, error) {
	c := e.Client()
	req, err := http.NewRequestWithContext(e.Ctx, http.MethodGet, strings.TrimSuffix(c.Server, "/")+path, nil)
	if err != nil {
		return nil, Internalf("building request: %v", err)
	}
	for _, edit := range c.RequestEditors {
		if err := edit(e.Ctx, req); err != nil {
			return nil, err
		}
	}
	return c.Client.Do(req)
}

// AddQuery returns a request editor that appends values to the query string, for parameters the generated client
// cannot encode (union typed filters).
func AddQuery(values url.Values) mealie.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		q := req.URL.Query()
		for k, vs := range values {
			q[k] = append(q[k], vs...)
		}
		req.URL.RawQuery = q.Encode()
		return nil
	}
}

// ListPages fills the generated params from the page flags and prints one page, or every page with --all.
func ListPages[P any](env *Env, p *PageFlags, list func(ctx context.Context, params *P, edits ...mealie.RequestEditorFn) (*http.Response, error)) error {
	params := new(P)
	if err := p.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(p, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return list(env.Ctx, params, edit)
	})
}

// ArrayBody returns the body of bulk endpoints, which must be a JSON array given with --data or --file.
func (d *DataFlags) ArrayBody(env *Env) (any, error) {
	if !d.HasData() {
		return nil, Usagef("this command needs a JSON array in --data or --file")
	}
	body, err := d.Body(env, nil)
	if err != nil {
		return nil, err
	}
	if _, ok := body.([]any); !ok {
		return nil, Usagef("this command needs a JSON array in --data or --file")
	}
	return body, nil
}

// ReadText resolves a text flag value: @FILE reads a file, - reads stdin, anything else is the text itself.
func ReadText(env *Env, v string) (string, error) {
	switch {
	case v == "-":
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return "", Internalf("reading stdin: %v", err)
		}
		return string(b), nil
	case strings.HasPrefix(v, "@"):
		b, err := os.ReadFile(v[1:])
		if err != nil {
			return "", Internalf("reading %s: %v", v[1:], err)
		}
		return string(b), nil
	}
	return v, nil
}

// SecretStdin reads a secret (password, provider key) from stdin, so it never shows in the process list. flag names
// the flag that asked for it, in errors. Stdin can only be read once, so --data - is refused alongside it.
func (d *DataFlags) SecretStdin(env *Env, flag string) (*string, error) {
	if d.Data == "-" {
		return nil, Usagef("--%s and --data - both read stdin, use --data @FILE or --file", flag)
	}
	b, err := io.ReadAll(env.Stdin)
	if err != nil {
		return nil, Internalf("reading stdin: %v", err)
	}
	s := strings.TrimRight(string(b), "\r\n")
	if s == "" {
		return nil, Usagef("--%s: stdin is empty", flag)
	}
	return &s, nil
}
