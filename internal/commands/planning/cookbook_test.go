package planning_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/planning"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func cookbook() any { return &planning.CookbookCmd{} }

func TestCookbookCalls(t *testing.T) {
	runCalls(t, cookbook, []call{
		{name: "list", args: []string{"list", "--per-page=-1"}, method: "GET", path: "/api/households/cookbooks",
			query: map[string][]string{"perPage": {"-1"}}, reply: `{"items":[{"id":"c1","slug":"weeknight"}]}`},
		{name: "get by slug", args: []string{"get", "weeknight"}, method: "GET", path: "/api/households/cookbooks/weeknight",
			reply: `{"id":"c1","slug":"weeknight"}`},
		{name: "create", args: []string{"create", "--name", "Weeknight", "--public", "--position", "2", "--query-filter-string", "tags.name = \"quick\""},
			method: "POST", path: "/api/households/cookbooks",
			body:  map[string]any{"name": "Weeknight", "public": true, "position": 2, "queryFilterString": `tags.name = "quick"`},
			reply: `{"id":"c1"}`},
		{name: "update-many", args: []string{"update-many", "--data", `[{"id":"c1","name":"A","groupId":"g","householdId":"h","position":1}]`},
			method: "PUT", path: "/api/households/cookbooks",
			body:  []any{map[string]any{"id": "c1", "name": "A", "groupId": "g", "householdId": "h", "position": 1}},
			reply: `[{"id":"c1"}]`},
		{name: "delete", args: []string{"delete", "c1"}, method: "DELETE", path: "/api/households/cookbooks/c1", reply: `{"id":"c1"}`},
	})
}

func TestCookbookUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/cookbooks/c1").Reply(200, `{"id":"c1","name":"Old","slug":"old","public":true,"position":1}`)
	srv.Expect("PUT", "/api/households/cookbooks/c1").
		JSONBody(`{"id":"c1","name":"New","slug":"old","public":false,"position":1}`).Reply(200, `{"id":"c1","name":"New"}`)
	out, errOut, code := testutil.Run(t, cookbook(), srv, "update", "c1", "--name", "New", "--no-public")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"id":"c1","name":"New"}`)
}

func TestCookbookPdf(t *testing.T) {
	pdf := []byte("%PDF-1.7\ncookbook")
	path := filepath.Join(t.TempDir(), "book.pdf")
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/cookbooks/weeknight/pdf").ExactQuery().ReplyRaw(200, "application/pdf", pdf)
	out, errOut, code := testutil.Run(t, cookbook(), srv, "pdf", "weeknight", "--out", path)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": len(pdf), "content_type": "application/pdf"})
	if got, err := os.ReadFile(path); err != nil || string(got) != string(pdf) {
		t.Errorf("written %q, %v", got, err)
	}

	srv.Expect("GET", "/api/households/cookbooks/weeknight/pdf").ReplyRaw(200, "application/pdf", pdf)
	r := testutil.RunWith(t, cookbook(), testutil.Options{Server: srv, StdoutTTY: true}, "pdf", "weeknight")
	if r.Exit != 2 {
		t.Errorf("binary to terminal: exit %d", r.Exit)
	}
}

func TestCookbookGetSendsLanguage(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/cookbooks/c1").Header("Accept-Language", "fr-FR").Reply(200, `{"id":"c1"}`)
	if _, errOut, code := testutil.Run(t, cookbook(), srv, "get", "c1", "--lang", "fr-FR"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestCookbookTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/cookbooks").
		Reply(200, `{"items":[{"id":"c1","slug":"weeknight","name":"Weeknight","position":1,"public":true}]}`)
	out, errOut, code := testutil.Run(t, cookbook(), srv, "list", "-o", "table")
	if code != 0 || !strings.Contains(out, "weeknight") || !strings.Contains(out, "PUBLIC") {
		t.Errorf("exit %d: %s\n%s", code, errOut, out)
	}
}

func TestCookbookErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/cookbooks/missing").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, cookbook(), srv, "get", "missing")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Not found"},"operation":"get_one_api_households_cookbooks__item_id__get"}}`)

	srv.Expect("POST", "/api/households/cookbooks").Reply(422, `{"detail":[{"loc":["body","name"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, cookbook(), srv, "create")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	r := testutil.RunWith(t, cookbook(), testutil.Options{Env: map[string]string{"MEALIE_API_KEY": "k"}}, "get", "c1")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 3 || kind != "config" {
		t.Errorf("no URL: exit %d kind %s", r.Exit, kind)
	}
}
