package recipe_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/recipe"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func TestImageUpload(t *testing.T) {
	srv := testutil.Server(t)
	path := tempFile(t, "Photo.JPG", "jpeg")
	e := srv.Expect("PUT", "/api/recipes/pasta/image").Reply(200, `{"image":"abc"}`)
	run(t, srv, "image", "upload", "pasta", path)
	req := e.Request()
	if req.Form.Get("extension") != "jpg" || string(req.Files["image"].Content) != "jpeg" {
		t.Errorf("form %v files %+v", req.Form, req.Files)
	}

	e = srv.Expect("PUT", "/api/recipes/pasta/image").Reply(200, `{"image":"abc"}`)
	run(t, srv, "image", "upload", "pasta", path, "--extension", ".webp")
	if got := e.Request().Form.Get("extension"); got != "webp" {
		t.Errorf("extension %q", got)
	}

	noExt := tempFile(t, "photo", "x")
	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "image", "upload", "pasta", noExt); code != 2 {
		t.Errorf("no extension: exit %d", code)
	}
}

func TestImageScrapeAndDelete(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/pasta/image").JSONBody(`{"url":"https://mealie.example.com/i.jpg"}`).
		Reply(200, `{"image":"abc"}`)
	run(t, srv, "image", "scrape", "pasta", "https://mealie.example.com/i.jpg")
	srv.Expect("DELETE", "/api/recipes/pasta/image").Reply(200, nil)
	testutil.AssertJSON(t, run(t, srv, "image", "delete", "pasta"), `{"ok":true,"status":200}`)
}

func TestAssetUpload(t *testing.T) {
	srv := testutil.Server(t)
	path := tempFile(t, "notes.pdf", "pdf")
	e := srv.Expect("POST", "/api/recipes/pasta/assets").Reply(200, `{"name":"notes","fileName":"notes.pdf"}`)
	run(t, srv, "asset", "upload", "pasta", path)
	req := e.Request()
	want := map[string]string{"name": "notes", "icon": "mdi-file", "extension": "pdf"}
	for k, v := range want {
		if req.Form.Get(k) != v {
			t.Errorf("field %s = %q, want %q", k, req.Form.Get(k), v)
		}
	}
	if req.Files["file"].Filename != "notes.pdf" {
		t.Errorf("files %+v", req.Files)
	}

	e = srv.Expect("POST", "/api/recipes/pasta/assets").Reply(200, `{}`)
	run(t, srv, "asset", "upload", "pasta", path, "--name", "Card", "--icon", "mdi-file-pdf-box")
	if f := e.Request().Form; f.Get("name") != "Card" || f.Get("icon") != "mdi-file-pdf-box" {
		t.Errorf("form %v", f)
	}
}

func TestAssetAddURL(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/pasta/assets/url").JSONBody(`{"url":"https://mealie.example.com/a.pdf"}`).
		Reply(200, `{"name":"a"}`)
	run(t, srv, "asset", "add-url", "pasta", "https://mealie.example.com/a.pdf")
}

func TestExportFormats(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/exports").Reply(200, `{"jinja2":["recipes.md"]}`)
	testutil.AssertJSON(t, run(t, srv, "export", "formats"), `{"jinja2":["recipes.md"]}`)
}

func TestExportGet(t *testing.T) {
	srv := testutil.Server(t)
	md := []byte("# Pasta\n")
	path := filepath.Join(t.TempDir(), "pasta.md")
	srv.Expect("GET", "/api/recipes/pasta/exports").ExactQuery().Query("template_name", "recipes.md").
		ReplyRaw(200, "text/markdown", md)
	out := run(t, srv, "export", "get", "pasta", "--template", "recipes.md", "--out", path)
	testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": len(md), "content_type": "text/markdown"})
	if got, _ := os.ReadFile(path); string(got) != string(md) {
		t.Errorf("file %q", got)
	}

	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "export", "get", "pasta"); code != 2 {
		t.Errorf("missing --template: exit %d", code)
	}
}

func TestExportPDF(t *testing.T) {
	srv := testutil.Server(t)
	pdf := []byte("%PDF-1.7")
	srv.Expect("GET", "/api/recipes/pasta/exports/pdf").ExactQuery().Query("include_images", "true").
		ReplyRaw(200, "application/pdf", pdf)
	if out := run(t, srv, "export", "pdf", "pasta", "--include-images", "--out", "-"); out != string(pdf) {
		t.Errorf("stdout %q", out)
	}

	srv.Expect("GET", "/api/recipes/pasta/exports/pdf").ReplyRaw(200, "application/pdf", pdf)
	r := testutil.RunWith(t, &recipe.Cmd{}, testutil.Options{Server: srv, StdoutTTY: true}, "export", "pdf", "pasta")
	if r.Exit != 2 {
		t.Errorf("binary to terminal: exit %d", r.Exit)
	}
}
