package media_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/media"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func TestDownloads(t *testing.T) {
	webp := []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
	for _, tc := range []struct {
		name  string
		args  []string
		path  string
		query string
		ct    string
	}{
		{"download", []string{"download", "--token", "tok123"}, "/api/utils/download", "tok123", "application/zip"},
		{"recipe-image", []string{"recipe-image", "r1", "min-original.webp"}, "/api/media/recipes/r1/images/min-original.webp", "", "image/webp"},
		{"recipe-asset", []string{"recipe-asset", "r1", "notes.pdf"}, "/api/media/recipes/r1/assets/notes.pdf", "", "application/pdf"},
		{"timeline-image", []string{"timeline-image", "r1", "e1", "original.webp"}, "/api/media/recipes/r1/images/timeline/e1/original.webp", "", "image/webp"},
		{"user-image", []string{"user-image", "u1", "profile.webp"}, "/api/media/users/u1/profile.webp", "", "image/webp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := testutil.Server(t)
			e := srv.Expect("GET", tc.path)
			if tc.query != "" {
				e.Query("token", tc.query)
			}
			e.ExactQuery().ReplyRaw(200, tc.ct, webp)
			path := filepath.Join(t.TempDir(), "file")
			out, errOut, code := testutil.Run(t, &media.Cmd{}, srv, append(tc.args, "--out", path)...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": len(webp), "content_type": tc.ct})
			if got, err := os.ReadFile(path); err != nil || string(got) != string(webp) {
				t.Errorf("written %q, %v", got, err)
			}
		})
	}
}

func TestStdoutAndTerminal(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/media/recipes/r1/images/original.webp").ReplyRaw(200, "image/webp", []byte("img"))
	out, errOut, code := testutil.Run(t, &media.Cmd{}, srv, "recipe-image", "r1", "original.webp")
	if code != 0 || out != "img" {
		t.Fatalf("exit %d out %q: %s", code, out, errOut)
	}

	srv.Expect("GET", "/api/media/recipes/r1/images/original.webp").ReplyRaw(200, "image/webp", []byte("img"))
	r := testutil.RunWith(t, &media.Cmd{}, testutil.Options{Server: srv, StdoutTTY: true}, "recipe-image", "r1", "original.webp")
	if r.Exit != 2 {
		t.Errorf("binary to terminal: exit %d", r.Exit)
	}

	r = testutil.RunWith(t, &media.Cmd{}, testutil.Options{Server: srv}, "recipe-image", "r1", "huge.webp")
	if r.Exit != 2 {
		t.Errorf("bad image type: exit %d", r.Exit)
	}
}

func TestValidate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/media/docker/validate.txt").ExactQuery().ReplyRaw(200, "text/plain; charset=utf-8", []byte("ok-validation"))
	out, errOut, code := testutil.Run(t, &media.Cmd{}, srv, "validate")
	if code != 0 || out != "ok-validation" {
		t.Fatalf("exit %d out %q: %s", code, out, errOut)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/utils/download").Reply(404, `{"detail":"File not found"}`)
	_, errOut, code := testutil.Run(t, &media.Cmd{}, srv, "download", "--token", "gone", "--out", filepath.Join(t.TempDir(), "x"))
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"File not found"},"operation":"download_file_api_utils_download_get"}}`)

	srv.Expect("GET", "/api/media/users/bad/profile.webp").Reply(422, `{"detail":[{"loc":["path","user_id"],"msg":"bad uuid"}]}`)
	_, errOut, code = testutil.Run(t, &media.Cmd{}, srv, "user-image", "bad", "profile.webp")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	_, _, code = testutil.Run(t, &media.Cmd{}, srv, "download")
	if code != 2 {
		t.Errorf("missing --token: exit %d", code)
	}
}
