package recipe_test

import (
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/recipe"
	"github.com/damione1/mealie-cli/internal/testutil"
)

const sse = "event: progress\ndata: {\"message\":\"scraping\"}\n\nevent: done\ndata: \"pasta\"\n\n"

const ndjson = `{"event":"progress","data":{"message":"scraping"}}
{"event":"done","data":"pasta"}
`

func TestImportURL(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/create/url").
		JSONBody(`{"url":"https://mealie.example.com/r/1","includeTags":true}`).Reply(201, `"pasta"`)
	run(t, srv, "import", "url", "https://mealie.example.com/r/1", "--include-tags")

	srv.Expect("POST", "/api/recipes/create/url/stream").
		JSONBody(`{"url":"https://mealie.example.com/r/1"}`).ReplyRaw(200, "text/event-stream", []byte(sse))
	if out := run(t, srv, "import", "url", "https://mealie.example.com/r/1", "--stream"); out != ndjson {
		t.Errorf("stream output %q", out)
	}
}

func TestImportStreamError(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/create/url/stream").
		ReplyRaw(200, "text/event-stream", []byte("event: error\ndata: {\"detail\":\"bad page\"}\n\n"))
	out, errOut, code := testutil.Run(t, &recipe.Cmd{}, srv, "import", "url", "https://mealie.example.com/x", "--stream")
	if code != 7 {
		t.Errorf("exit %d", code)
	}
	if !strings.Contains(out, `"event":"error"`) || !strings.Contains(errOut, "parse_recipe_url_stream") {
		t.Errorf("stdout %q stderr %q", out, errOut)
	}
}

func TestImportURLs(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/create/url/bulk").
		JSONBody(`{"imports":[{"url":"https://mealie.example.com/a"},{"url":"https://mealie.example.com/b?x=1,2"}]}`).
		Reply(202, `{"reportId":"rep1"}`)
	run(t, srv, "import", "urls", "https://mealie.example.com/a", "https://mealie.example.com/b?x=1,2")

	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "import", "urls"); code != 2 {
		t.Errorf("no url: exit %d", code)
	}
}

func TestImportHTML(t *testing.T) {
	srv := testutil.Server(t)
	path := tempFile(t, "page.html", "<html>recipe</html>")
	srv.Expect("POST", "/api/recipes/create/html-or-json").
		JSONBody(`{"data":"<html>recipe</html>","url":"https://mealie.example.com/p","includeCategories":false}`).
		Reply(201, `"pasta"`)
	run(t, srv, "import", "html", "--html", "@"+path, "--source-url", "https://mealie.example.com/p",
		"--include-categories=false")

	srv.Expect("POST", "/api/recipes/create/html-or-json/stream").JSONBody(`{"data":"{}"}`).
		ReplyRaw(200, "text/event-stream", []byte(sse))
	r := testutil.RunWith(t, &recipe.Cmd{}, testutil.Options{Server: srv, Stdin: "{}"}, "import", "html", "--html", "-", "--stream")
	if r.Exit != 0 || r.Stdout != ndjson {
		t.Errorf("exit %d stdout %q stderr %s", r.Exit, r.Stdout, r.Stderr)
	}

	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "import", "html"); code != 2 {
		t.Errorf("no html: exit %d", code)
	}
}

func TestImportZip(t *testing.T) {
	srv := testutil.Server(t)
	path := tempFile(t, "pasta.zip", "PK zip")
	e := srv.Expect("POST", "/api/recipes/create/zip").Reply(201, `"pasta"`)
	run(t, srv, "import", "zip", path)
	if f := e.Request().Files["archive"]; f.Filename != "pasta.zip" || string(f.Content) != "PK zip" {
		t.Errorf("archive part %+v", f)
	}
}

func TestImportAI(t *testing.T) {
	srv := testutil.Server(t)
	img := tempFile(t, "photo.jpg", "jpeg")
	doc := tempFile(t, "card.pdf", "pdf")
	e := srv.Expect("POST", "/api/recipes/create/ai").Reply(201, `"pasta"`)
	run(t, srv, "import", "ai", "--content", "Boil pasta, add sauce", "--source-url", "https://mealie.example.com/p",
		"--translate-language", "fr", "--create-new-organizers", "--image", img, "--document", doc)
	req := e.Request()
	for k, want := range map[string]string{
		"content": "Boil pasta, add sauce", "url": "https://mealie.example.com/p",
		"translateLanguage": "fr", "createNewOrganizers": "true",
	} {
		if got := req.Form.Get(k); got != want {
			t.Errorf("field %s = %q, want %q", k, got, want)
		}
	}
	if string(req.Files["images"].Content) != "jpeg" || req.Files["documents"].Filename != "card.pdf" {
		t.Errorf("files %+v", req.Files)
	}

	e = srv.Expect("POST", "/api/recipes/create/ai/stream").ReplyRaw(200, "text/event-stream", []byte(sse))
	if out := run(t, srv, "import", "ai", "--content", "text", "--stream"); out != ndjson {
		t.Errorf("stream output %q", out)
	}
	if got := e.Request().Form; len(got) != 1 || got.Get("content") != "text" {
		t.Errorf("stream form %v", got)
	}

	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "import", "ai"); code != 2 {
		t.Errorf("no input: exit %d", code)
	}
}

func TestImportTestURL(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/test-scrape-url").
		JSONBody(`{"url":"https://mealie.example.com/r","useOpenAI":true}`).Reply(200, `{"name":"Pasta"}`)
	testutil.AssertJSON(t, run(t, srv, "import", "test-url", "https://mealie.example.com/r", "--use-openai"), `{"name":"Pasta"}`)
}
