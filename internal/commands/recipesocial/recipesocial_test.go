package recipesocial_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/recipesocial"
	"github.com/damione1/mealie-cli/internal/testutil"
)

// ok returns a checker for the results of testutil.Run that fails the test on a non zero exit.
func ok(t *testing.T) func(out, errOut string, code int) string {
	return func(out, errOut string, code int) string {
		t.Helper()
		if code != 0 {
			t.Fatalf("exit %d: %s", code, errOut)
		}
		return out
	}
}

const page = `{"page":1,"per_page":50,"total":1,"total_pages":1,"items":[{"id":"c1","recipeId":"r1","text":"Nice","user":{"username":"cook"}}]}`

func TestCommentList(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/comments").Query("page", "1").Query("perPage", "50").
		Query("orderDirection", "desc").ExactQuery().Reply(200, page)
	out := ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "list", "--page", "1", "--per-page", "50", "--order-direction", "desc"))
	testutil.AssertJSON(t, out, page)

	srv.Expect("GET", "/api/comments").Reply(200, page)
	out = ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "list", "--output", "table"))
	if !strings.Contains(out, "USER_USERNAME") || !strings.Contains(out, "cook") {
		t.Errorf("table %q", out)
	}

	srv.Expect("GET", "/api/recipes/pasta/comments").ExactQuery().Reply(200, `[{"id":"c1"}]`)
	out = ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "list", "--recipe", "pasta"))
	testutil.AssertJSON(t, out, `[{"id":"c1"}]`)

	_, errOut, code := testutil.Run(t, &recipesocial.CommentCmd{}, srv, "list", "--recipe", "pasta", "--page", "2")
	if kind, _ := testutil.ErrorKind(t, errOut); code != 2 || kind != "usage" {
		t.Errorf("--page with --recipe: exit %d", code)
	}
}

func TestCommentGetDelete(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/comments/c1").Reply(200, `{"id":"c1"}`)
	testutil.AssertJSON(t, ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "get", "c1")), `{"id":"c1"}`)

	srv.Expect("DELETE", "/api/comments/c1").Reply(200, `{"id":"c1"}`)
	testutil.AssertJSON(t, ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "delete", "c1")), `{"id":"c1"}`)
}

func TestCommentCreate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/comments").Header("Content-Type", "application/json").
		JSONBody(`{"recipeId":"r1","text":"Great"}`).Reply(201, `{"id":"c9"}`)
	out := ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "create", "--recipe-id", "r1", "--text", "Great"))
	testutil.AssertJSON(t, out, `{"id":"c9"}`)

	srv.Expect("POST", "/api/comments").JSONBody(`{"recipeId":"r2","text":"From data"}`).Reply(201, `{"id":"c10"}`)
	ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "create", "--data", `{"recipeId":"r2","text":"x"}`, "--text", "From data"))
}

func TestCommentUpdate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/comments/c1").Reply(200, `{"id":"c1","recipeId":"r1","text":"Old","userId":"u1"}`)
	srv.Expect("PUT", "/api/comments/c1").JSONBody(`{"id":"c1","recipeId":"r1","text":"New","userId":"u1"}`).
		Reply(200, `{"id":"c1","text":"New"}`)
	out := ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "update", "c1", "--text", "New"))
	testutil.AssertJSON(t, out, `{"id":"c1","text":"New"}`)

	srv.Expect("PUT", "/api/comments/c1").JSONBody(`{"id":"c1","text":"Only"}`).Reply(200, `{"id":"c1"}`)
	ok(t)(testutil.Run(t, &recipesocial.CommentCmd{}, srv, "update", "c1", "--replace", "--text", "Only"))
}

func TestTimeline(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/timeline/events").Query("queryFilter", `recipe_id="r1"`).
		Query("orderBy", "timestamp").ExactQuery().Reply(200, `{"items":[]}`)
	ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "list", "--query-filter", `recipe_id="r1"`, "--order-by", "timestamp"))

	srv.Expect("GET", "/api/recipes/timeline/events").Query("page", "1").Query("perPage", "100").
		Reply(200, `{"total":1,"total_pages":1,"items":[{"id":"e1"}]}`)
	out := ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "list", "--all"))
	testutil.AssertJSON(t, out, `{"total":1,"items":[{"id":"e1"}]}`)

	srv.Expect("GET", "/api/recipes/timeline/events/e1").Reply(200, `{"id":"e1"}`)
	testutil.AssertJSON(t, ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "get", "e1")), `{"id":"e1"}`)

	srv.Expect("POST", "/api/recipes/timeline/events").JSONBody(`{"recipeId":"r1","subject":"Made it","eventType":"info",
		"eventMessage":"Tasty","timestamp":"2026-01-02T18:00:00Z","userId":"u1"}`).Reply(201, `{"id":"e2"}`)
	ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "create", "--recipe-id", "r1", "--subject", "Made it",
		"--event-type", "info", "--message", "Tasty", "--timestamp", "2026-01-02T18:00:00Z", "--user-id", "u1"))

	srv.Expect("GET", "/api/recipes/timeline/events/e1").Reply(200, `{"id":"e1","subject":"Old","eventMessage":"m","image":"has image"}`)
	srv.Expect("PUT", "/api/recipes/timeline/events/e1").
		JSONBody(`{"id":"e1","subject":"New","eventMessage":"m","image":"has image"}`).Reply(200, `{"id":"e1"}`)
	ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "update", "e1", "--subject", "New"))

	srv.Expect("DELETE", "/api/recipes/timeline/events/e1").Reply(200, `{"id":"e1"}`)
	ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "delete", "e1"))
}

func TestTimelineImage(t *testing.T) {
	img := filepath.Join(t.TempDir(), "dinner.JPG")
	if err := os.WriteFile(img, []byte("jpegdata"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := testutil.Server(t)
	e := srv.Expect("PUT", "/api/recipes/timeline/events/e1/image").Reply(200, `{"image":"has image"}`)
	ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "image", "e1", img))
	req := e.Request()
	if f := req.Files["image"]; f.Filename != "dinner.JPG" || string(f.Content) != "jpegdata" {
		t.Errorf("image part %+v", f)
	}
	if got := req.Form.Get("extension"); got != "JPG" {
		t.Errorf("extension %q", got)
	}

	e = srv.Expect("PUT", "/api/recipes/timeline/events/e1/image").Reply(200, `{}`)
	ok(t)(testutil.Run(t, &recipesocial.TimelineCmd{}, srv, "image", "e1", img, "--extension", "jpg"))
	if got := e.Request().Form.Get("extension"); got != "jpg" {
		t.Errorf("extension override %q", got)
	}
}

func TestShare(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/shared/recipes").Query("recipe_id", "r1").ExactQuery().Reply(200, `[{"id":"s1"}]`)
	testutil.AssertJSON(t, ok(t)(testutil.Run(t, &recipesocial.ShareCmd{}, srv, "list", "--recipe-id", "r1")), `[{"id":"s1"}]`)

	srv.Expect("GET", "/api/shared/recipes/s1").Reply(200, `{"id":"s1"}`)
	ok(t)(testutil.Run(t, &recipesocial.ShareCmd{}, srv, "get", "s1"))

	srv.Expect("POST", "/api/shared/recipes").JSONBody(`{"recipeId":"r1","expiresAt":"2027-01-01T00:00:00Z"}`).
		Reply(201, `{"id":"s2"}`)
	ok(t)(testutil.Run(t, &recipesocial.ShareCmd{}, srv, "create", "--recipe-id", "r1", "--expires-at", "2027-01-01T00:00:00Z"))

	srv.Expect("DELETE", "/api/shared/recipes/s1").Reply(200, nil)
	testutil.AssertJSON(t, ok(t)(testutil.Run(t, &recipesocial.ShareCmd{}, srv, "delete", "s1")), `{"ok":true,"status":200}`)

	srv.Expect("GET", "/api/recipes/shared/s1").Reply(200, `{"slug":"pasta"}`)
	testutil.AssertJSON(t, ok(t)(testutil.Run(t, &recipesocial.ShareCmd{}, srv, "view", "s1")), `{"slug":"pasta"}`)

	zip := []byte("PK\x03\x04zip")
	path := filepath.Join(t.TempDir(), "pasta.zip")
	srv.Expect("GET", "/api/recipes/shared/s1/zip").ReplyRaw(200, "application/zip", zip)
	out := ok(t)(testutil.Run(t, &recipesocial.ShareCmd{}, srv, "zip", "s1", "--out", path))
	testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": len(zip), "content_type": "application/zip"})
	if got, err := os.ReadFile(path); err != nil || string(got) != string(zip) {
		t.Errorf("written %q, %v", got, err)
	}
}

func TestPublicShareWithoutKey(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/shared/s1").Header("Authorization", "").Reply(200, `{"slug":"pasta"}`)
	r := testutil.RunWith(t, &recipesocial.ShareCmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "view", "s1")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}

	r = testutil.RunWith(t, &recipesocial.ShareCmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "list")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 3 || kind != "config" {
		t.Errorf("token op without key: exit %d kind %s", r.Exit, kind)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/missing/comments").Reply(404, `{"detail":"Recipe not found"}`)
	_, errOut, code := testutil.Run(t, &recipesocial.CommentCmd{}, srv, "list", "--recipe", "missing")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Recipe not found"},"operation":"get_recipe_comments_api_recipes__slug__comments_get"}}`)

	srv.Expect("POST", "/api/comments").Reply(422, `{"detail":[{"loc":["body","text"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, &recipesocial.CommentCmd{}, srv, "create", "--recipe-id", "r1")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}
}
