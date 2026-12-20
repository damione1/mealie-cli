package explore_test

import (
	"os"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/explore"
	"github.com/damione1/mealie-cli/internal/testutil"
)

// tree mounts explore as a command node, as the real root does, so its AfterApply hook runs.
type tree struct {
	Explore explore.Cmd `cmd:""`
}

const base = "/api/explore/groups/home"

func run(t *testing.T, srv *testutil.MockServer, args ...string) string {
	t.Helper()
	out, errOut, code := testutil.Run(t, &tree{}, srv, append([]string{"explore", "--group", "home"}, args...)...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	return out
}

func TestGetOne(t *testing.T) {
	for _, tc := range []struct {
		args []string
		path string
	}{
		{[]string{"recipe", "get", "pasta"}, base + "/recipes/pasta"},
		{[]string{"food", "get", "f1"}, base + "/foods/f1"},
		{[]string{"tag", "get", "t1"}, base + "/organizers/tags/t1"},
		{[]string{"category", "get", "c1"}, base + "/organizers/categories/c1"},
		{[]string{"tool", "get", "o1"}, base + "/organizers/tools/o1"},
		{[]string{"label", "get", "l1"}, base + "/labels/l1"},
		{[]string{"cookbook", "get", "weeknight"}, base + "/cookbooks/weeknight"},
		{[]string{"household", "get", "family"}, base + "/households/family"},
	} {
		t.Run(strings.Join(tc.args[:2], " "), func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", tc.path).ExactQuery().Reply(200, `{"id":"x","name":"X"}`)
			testutil.AssertJSON(t, run(t, srv, tc.args...), `{"id":"x","name":"X"}`)
		})
	}
}

func TestList(t *testing.T) {
	page := `{"page":1,"per_page":10,"total":1,"total_pages":1,"items":[{"id":"x","slug":"x","name":"X"}]}`
	for _, tc := range []struct {
		noun, path string
		search     bool
	}{
		{"recipe", base + "/recipes", true},
		{"food", base + "/foods", true},
		{"tag", base + "/organizers/tags", true},
		{"category", base + "/organizers/categories", true},
		{"tool", base + "/organizers/tools", true},
		{"label", base + "/labels", true},
		{"cookbook", base + "/cookbooks", true},
		{"household", base + "/households", false},
	} {
		t.Run(tc.noun, func(t *testing.T) {
			srv := testutil.Server(t)
			e := srv.Expect("GET", tc.path).Query("page", "2").Query("perPage", "10").Query("orderBy", "name")
			args := []string{tc.noun, "list", "--page", "2", "--per-page", "10", "--order-by", "name"}
			if tc.search {
				e.Query("search", "soup")
				args = append(args, "--search", "soup")
			}
			e.ExactQuery().Reply(200, page)
			testutil.AssertJSON(t, run(t, srv, args...), page)
		})
	}
}

func TestRecipeListFilters(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", base+"/recipes").
		Query("categories", "dinner", "quick").Query("tags", "vegan").Query("tools", "oven").
		Query("foods", "f1").Query("households", "family").Query("cookbook", "weeknight").
		Query("requireAllCategories", "true").Query("requireAllTags", "false").
		Query("requireAllTools", "true").Query("requireAllFoods", "true").
		ExactQuery().Reply(200, `{"items":[]}`)
	run(t, srv, "recipe", "list", "--category", "dinner", "--category", "quick", "--tag", "vegan",
		"--tool", "oven", "--food", "f1", "--household", "family", "--cookbook", "weeknight",
		"--require-all-categories", "--require-all-tags=false", "--require-all-tools", "--require-all-foods")
}

func TestRecipeListAllAndTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", base+"/recipes").Query("page", "1").Query("perPage", "1").Query("tags", "vegan").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"1","slug":"a","name":"A"}]}`)
	srv.Expect("GET", base+"/recipes").Query("page", "2").Query("perPage", "1").Query("tags", "vegan").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"2","slug":"b","name":"B"}]}`)
	out := run(t, srv, "recipe", "list", "--all", "--per-page", "1", "--tag", "vegan")
	testutil.AssertJSON(t, out, `{"total":2,"items":[{"id":"1","slug":"a","name":"A"},{"id":"2","slug":"b","name":"B"}]}`)

	srv.Expect("GET", base+"/organizers/tags").Reply(200, `{"items":[{"id":"1","slug":"vegan","name":"Vegan"}]}`)
	out = run(t, srv, "tag", "list", "--output", "table")
	if !strings.Contains(out, "ID") || !strings.Contains(out, "vegan") || !strings.Contains(out, "Vegan") {
		t.Errorf("table output %q", out)
	}
}

func TestRecipeSuggest(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", base+"/recipes/suggestions").
		Query("foods", "f1", "f2").Query("tools", "t1").Query("limit", "5").
		Query("maxMissingFoods", "2").Query("maxMissingTools", "0").
		Query("includeFoodsOnHand", "false").Query("includeToolsOnHand", "true").Query("includeSubstitutions", "true").
		Query("orderBy", "name").Query("orderDirection", "desc").
		ExactQuery().Reply(200, `{"items":[]}`)
	out := run(t, srv, "recipe", "suggest", "--food", "f1", "--food", "f2", "--tool", "t1", "--limit", "5",
		"--max-missing-foods", "2", "--max-missing-tools", "0", "--no-include-foods-on-hand",
		"--include-tools-on-hand", "--include-substitutions", "--order-by", "name", "--order-direction", "desc")
	testutil.AssertJSON(t, out, `{"items":[]}`)
}

func TestGroupRequired(t *testing.T) {
	if os.Getenv("MEALIE_GROUP_SLUG") != "" {
		t.Skip("MEALIE_GROUP_SLUG is set in the environment")
	}
	srv := testutil.Server(t)
	_, errOut, code := testutil.Run(t, &tree{}, srv, "explore", "recipe", "list")
	if kind, _ := testutil.ErrorKind(t, errOut); code != 2 || kind != "usage" {
		t.Errorf("missing --group: exit %d kind %s", code, kind)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", base+"/recipes/missing").Reply(404, `{"detail":"Recipe not found"}`)
	_, errOut, code := testutil.Run(t, &tree{}, srv, "explore", "--group", "home", "recipe", "get", "missing")
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Recipe not found"},"operation":"get_recipe_api_explore_groups__group_slug__recipes__recipe_slug__get"}}`)
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}

	srv.Expect("GET", base+"/cookbooks/nope").Reply(422, `{"detail":[{"loc":["path","item_id"],"msg":"bad"}]}`)
	_, errOut, code = testutil.Run(t, &tree{}, srv, "explore", "--group", "home", "cookbook", "get", "nope")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	_, errOut, code = testutil.Run(t, &tree{}, srv, "explore", "--group", "home", "household", "list", "--search", "x")
	if code != 2 {
		t.Errorf("unknown flag: exit %d %s", code, errOut)
	}
}
