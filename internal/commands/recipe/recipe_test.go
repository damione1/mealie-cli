package recipe_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/damione1/mealie-cli/internal/commands/recipe"
	"github.com/damione1/mealie-cli/internal/testutil"
)

const pasta = `{"id":"r1","slug":"pasta","name":"Pasta","description":"old","settings":{"public":false,"locked":false},"tags":[]}`

func run(t *testing.T, srv *testutil.MockServer, args ...string) string {
	t.Helper()
	out, errOut, code := testutil.Run(t, &recipe.Cmd{}, srv, args...)
	if code != 0 {
		t.Fatalf("%v: exit %d: %s", args, code, errOut)
	}
	return out
}

func tempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestList(t *testing.T) {
	srv := testutil.Server(t)
	page := `{"page":2,"per_page":10,"total":1,"total_pages":1,"items":[{"id":"r1","slug":"pasta","name":"Pasta"}]}`
	srv.Expect("GET", "/api/recipes").ExactQuery().
		Query("categories", "dinner", "quick-meals").
		Query("tags", "vegan").
		Query("tools", "oven").
		Query("foods", "f1").
		Query("households", "home").
		Query("cookbook", "weeknight").
		Query("search", "tomato").
		Query("requireAllTags", "true").
		Query("page", "2").
		Query("perPage", "10").
		Query("orderBy", "name").
		Query("orderDirection", "asc").
		Reply(200, page)
	out := run(t, srv, "list", "--category", "dinner", "--category", "quick-meals", "--tag", "vegan",
		"--tool", "oven", "--food", "f1", "--household", "home", "--cookbook", "weeknight", "--search", "tomato",
		"--require-all-tags", "--page", "2", "--per-page", "10", "--order-by", "name", "--order-direction", "asc")
	testutil.AssertJSON(t, out, page)
}

func TestListAll(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes").Query("page", "1").Query("perPage", "1").Query("tags", "vegan").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"slug":"a"}]}`)
	srv.Expect("GET", "/api/recipes").Query("page", "2").Query("perPage", "1").Query("tags", "vegan").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"slug":"b"}]}`)
	out := run(t, srv, "list", "--all", "--per-page", "1", "--tag", "vegan")
	testutil.AssertJSON(t, out, `{"total":2,"items":[{"slug":"a"},{"slug":"b"}]}`)
}

func TestListTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes").Reply(200,
		`{"total":1,"total_pages":1,"items":[{"id":"r1","slug":"pasta","name":"Pasta","totalTime":"20 min","rating":4}]}`)
	out := run(t, srv, "list", "-o", "table")
	for _, want := range []string{"SLUG", "pasta", "Pasta", "20 min"} {
		if !strings.Contains(strings.ToUpper(out), strings.ToUpper(want)) {
			t.Errorf("table missing %q:\n%s", want, out)
		}
	}
}

func TestGet(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/pasta").ExactQuery().Reply(200, pasta)
	testutil.AssertJSON(t, run(t, srv, "get", "pasta"), pasta)
}

func TestCreate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes").Header("Content-Type", "application/json").
		JSONBody(`{"name":"Pasta"}`).Reply(201, `"pasta"`)
	if out := run(t, srv, "create", "--name", "Pasta"); strings.TrimSpace(out) != `"pasta"` {
		t.Errorf("got %q", out)
	}
}

func TestUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/pasta").Reply(200, pasta)
	srv.Expect("PUT", "/api/recipes/pasta").
		JSONBody(`{"id":"r1","slug":"pasta","name":"Pasta","description":"new","recipeServings":4,
			"settings":{"public":true,"locked":false},"tags":[]}`).
		Reply(200, pasta)
	run(t, srv, "update", "pasta", "--description", "new", "--recipe-servings", "4",
		"--data", `{"settings":{"public":true}}`)
}

func TestUpdateReplace(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/recipes/pasta").JSONBody(`{"name":"Pasta","slug":"pasta"}`).Reply(200, pasta)
	run(t, srv, "update", "pasta", "--replace", "--data", `{"name":"Pasta","slug":"pasta"}`)
}

func TestPatch(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PATCH", "/api/recipes/pasta").JSONBody(`{"rating":5,"orgURL":"https://mealie.example.com/r"}`).Reply(200, pasta)
	run(t, srv, "patch", "pasta", "--rating", "5", "--org-url", "https://mealie.example.com/r")
}

func TestUpdateManyAndPatchMany(t *testing.T) {
	srv := testutil.Server(t)
	body := `[{"slug":"a","name":"A"},{"slug":"b","name":"B"}]`
	srv.Expect("PUT", "/api/recipes").JSONBody(body).Reply(200, body)
	srv.Expect("PATCH", "/api/recipes").JSONBody(body).Reply(200, body)
	path := tempFile(t, "many.json", body)
	run(t, srv, "update-many", "--file", path)
	run(t, srv, "patch-many", "--data", body)

	_, errOut, code := testutil.Run(t, &recipe.Cmd{}, srv, "update-many", "--data", `{"slug":"a"}`)
	if code != 2 {
		t.Errorf("object body: exit %d: %s", code, errOut)
	}
	_, _, code = testutil.Run(t, &recipe.Cmd{}, srv, "patch-many")
	if code != 2 {
		t.Errorf("no body: exit %d", code)
	}
}

func TestDelete(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("DELETE", "/api/recipes/pasta").Reply(200, pasta)
	testutil.AssertJSON(t, run(t, srv, "delete", "pasta"), pasta)
}

func TestDuplicate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/pasta/duplicate").JSONBody(`{"name":"Pasta 2"}`).Reply(201, pasta)
	run(t, srv, "duplicate", "pasta", "--name", "Pasta 2")
	srv.Expect("POST", "/api/recipes/pasta/duplicate").JSONBody(`{}`).Reply(201, pasta)
	run(t, srv, "duplicate", "pasta")
}

func TestLastMade(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PATCH", "/api/recipes/pasta/last-made").JSONBody(`{"timestamp":"2026-01-02T03:04:05Z"}`).Reply(200, pasta)
	run(t, srv, "last-made", "pasta", "--timestamp", "2026-01-02T03:04:05Z")

	e := srv.Expect("PATCH", "/api/recipes/pasta/last-made").Reply(200, pasta)
	run(t, srv, "last-made", "pasta")
	got := string(e.Request().Body)
	ts := strings.TrimSuffix(strings.TrimPrefix(got, `{"timestamp":"`), `"}`)
	if _, err := time.Parse(time.RFC3339, ts); err != nil {
		t.Errorf("default timestamp body %s: %v", got, err)
	}
}

func TestSuggest(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/suggestions").ExactQuery().
		Query("foods", "f1", "f2").Query("tools", "t1").Query("limit", "5").Query("maxMissingFoods", "2").
		Query("includeFoodsOnHand", "true").Query("orderBy", "name").
		Reply(200, `{"items":[]}`)
	run(t, srv, "suggest", "--food", "f1", "--food", "f2", "--tool", "t1", "--limit", "5",
		"--max-missing-foods", "2", "--include-foods-on-hand", "--order-by", "name")

	for _, args := range [][]string{{"suggest", "--all"}, {"suggest", "--page", "2"}} {
		if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes/nope").Reply(404, `{"detail":"Recipe not found"}`)
	_, errOut, code := testutil.Run(t, &recipe.Cmd{}, srv, "get", "nope")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Recipe not found"},"operation":"get_one_api_recipes__slug__get"}}`)

	srv.Expect("POST", "/api/recipes").Reply(422, `{"detail":[{"loc":["body","name"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, &recipe.Cmd{}, srv, "create")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	r := testutil.RunWith(t, &recipe.Cmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "get", "pasta")
	if r.Exit != 3 {
		t.Errorf("no API key: exit %d", r.Exit)
	}
}
