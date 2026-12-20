package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/app"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func TestInfo(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about").ExactQuery().Reply(200, testutil.Fixture(t, "testdata/about.json"))
	out, errOut, code := testutil.Run(t, &app.Cmd{}, srv, "info")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, testutil.Fixture(t, "testdata/about.json"))
}

func TestStartupInfo(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about/startup-info").Reply(200, `{"isFirstLogin":false,"isDemo":false}`)
	out, errOut, code := testutil.Run(t, &app.Cmd{}, srv, "startup-info")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"isFirstLogin":false,"isDemo":false}`)
}

func TestTheme(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about/theme").Reply(200, `{"lightPrimary":"#E58325"}`)
	out, errOut, code := testutil.Run(t, &app.Cmd{}, srv, "theme", "--compact")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if out != "{\"lightPrimary\":\"#E58325\"}\n" {
		t.Errorf("got %q", out)
	}
}

func TestLogo(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\nlogo")
	path := filepath.Join(t.TempDir(), "logo.png")
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about/branding-logo").ReplyRaw(200, "image/png", png)
	out, errOut, code := testutil.Run(t, &app.Cmd{}, srv, "logo", "--out", path)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": len(png), "content_type": "image/png"})
	if got, err := os.ReadFile(path); err != nil || string(got) != string(png) {
		t.Errorf("written %q, %v", got, err)
	}

	srv.Expect("GET", "/api/app/about/branding-logo").ReplyRaw(200, "image/png", png)
	r := testutil.RunWith(t, &app.Cmd{}, testutil.Options{Server: srv, StdoutTTY: true}, "logo")
	if r.Exit != 2 {
		t.Errorf("binary to terminal: exit %d", r.Exit)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about/branding-logo").Reply(404, `{"detail":"No custom logo"}`)
	_, errOut, code := testutil.Run(t, &app.Cmd{}, srv, "logo", "--out", filepath.Join(t.TempDir(), "x"))
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"No custom logo"},"operation":"get_app_branding_logo_api_app_about_branding_logo_get"}}`)

	srv.Expect("GET", "/api/app/about").Reply(422, `{"detail":[{"loc":["header","accept-language"],"msg":"bad"}]}`)
	_, errOut, code = testutil.Run(t, &app.Cmd{}, srv, "info")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}
}
