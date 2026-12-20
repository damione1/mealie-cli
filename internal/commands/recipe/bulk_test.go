package recipe_test

import (
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/recipe"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func TestBulkTagAndCategorize(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/bulk-actions/tag").
		JSONBody(`{"recipes":["a","b"],"tags":[{"id":"t1","name":"Quick","slug":"quick"}]}`).Reply(200, nil)
	run(t, srv, "bulk", "tag", "--recipe", "a", "--recipe", "b",
		"--data", `{"tags":[{"id":"t1","name":"Quick","slug":"quick"}]}`)

	srv.Expect("POST", "/api/recipes/bulk-actions/categorize").
		JSONBody(`{"recipes":["a"],"categories":[{"name":"Dinner"}]}`).Reply(200, nil)
	run(t, srv, "bulk", "categorize", "--recipe", "a", "--data", `{"categories":[{"name":"Dinner"}]}`)
}

func TestBulkSettings(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/bulk-actions/settings").
		JSONBody(`{"recipes":["a"],"settings":{"public":true,"locked":false,"showNutrition":true}}`).Reply(200, nil)
	run(t, srv, "bulk", "settings", "--recipe", "a", "--public", "--no-locked",
		"--data", `{"settings":{"showNutrition":true}}`)
}

func TestBulkDelete(t *testing.T) {
	srv := testutil.Server(t)
	if _, errOut, code := testutil.Run(t, &recipe.Cmd{}, srv, "bulk", "delete", "--recipe", "a"); code != 2 {
		t.Errorf("without --yes: exit %d %s", code, errOut)
	}
	srv.Expect("POST", "/api/recipes/bulk-actions/delete").JSONBody(`{"recipes":["a","b"]}`).Reply(200, nil)
	run(t, srv, "bulk", "delete", "--recipe", "a", "--recipe", "b", "--yes")
}

func TestBulkExport(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/bulk-actions/export").
		JSONBody(`{"recipes":["a"],"exportType":"json"}`).Reply(202, nil)
	run(t, srv, "bulk", "export", "--recipe", "a", "--export-type", "json")

	list := `[{"id":"e1","name":"Recipe Bulk Export","filename":"export.zip","size":"1 KB","expires":"2026-01-02"}]`
	srv.Expect("GET", "/api/recipes/bulk-actions/export").Reply(200, list)
	testutil.AssertJSON(t, run(t, srv, "bulk", "export-list"), list)

	srv.Expect("GET", "/api/recipes/bulk-actions/export/e1/download").Reply(200, `{"fileToken":"tok"}`)
	testutil.AssertJSON(t, run(t, srv, "bulk", "export-download", "e1"), `{"fileToken":"tok"}`)
}

func TestBulkExportPurge(t *testing.T) {
	srv := testutil.Server(t)
	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "bulk", "export-purge"); code != 2 {
		t.Errorf("without --yes: exit %d", code)
	}
	srv.Expect("DELETE", "/api/recipes/bulk-actions/export/purge").Reply(200, `{"message":"ok","error":false}`)
	run(t, srv, "bulk", "export-purge", "--yes")
}

func TestParse(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/parser/ingredient").JSONBody(`{"ingredient":"2 cups flour, sifted","parser":"brute"}`).
		Reply(200, `{"input":"2 cups flour, sifted"}`)
	run(t, srv, "parse", "ingredient", "2 cups flour, sifted", "--parser", "brute")

	srv.Expect("POST", "/api/parser/ingredients").JSONBody(`{"ingredients":["1 egg","salt, to taste"]}`).
		Reply(200, `[{"input":"1 egg"},{"input":"salt, to taste"}]`)
	run(t, srv, "parse", "ingredients", "1 egg", "salt, to taste")

	if _, _, code := testutil.Run(t, &recipe.Cmd{}, srv, "parse", "ingredient", "x", "--parser", "magic"); code != 2 {
		t.Errorf("bad parser: exit %d", code)
	}
}
