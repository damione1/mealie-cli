package planning_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/planning"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func mealplan() any { return &planning.MealplanCmd{} }

func TestMealplanCalls(t *testing.T) {
	runCalls(t, mealplan, []call{
		{name: "list", args: []string{"list", "--start-date", "2026-01-05", "--end-date", "2026-01-11", "--include-week-entries", "--per-page", "20"},
			method: "GET", path: "/api/households/mealplans",
			query: map[string][]string{"start_date": {"2026-01-05"}, "end_date": {"2026-01-11"}, "include_week_entries": {"true"}, "perPage": {"20"}},
			reply: `{"page":1,"per_page":20,"total":1,"total_pages":1,"items":[{"id":7,"date":"2026-01-05"}]}`},
		{name: "get", args: []string{"get", "7"}, method: "GET", path: "/api/households/mealplans/7", reply: `{"id":7}`},
		{name: "create", args: []string{"create", "--date", "2026-01-05", "--entry-type", "dinner", "--recipe-id", "r1", "--recipe-scale", "2"},
			method: "POST", path: "/api/households/mealplans",
			body:  map[string]any{"date": "2026-01-05", "entryType": "dinner", "recipeId": "r1", "recipeScale": 2},
			reply: `{"id":8}`},
		{name: "create data", args: []string{"create", "--data", `{"date":"2026-01-06","title":"Leftovers"}`, "--text", "fridge"},
			method: "POST", path: "/api/households/mealplans",
			body:  map[string]any{"date": "2026-01-06", "title": "Leftovers", "text": "fridge"},
			reply: `{"id":9}`},
		{name: "delete", args: []string{"delete", "7"}, method: "DELETE", path: "/api/households/mealplans/7", reply: `{"id":7}`},
		{name: "today", args: []string{"today"}, method: "GET", path: "/api/households/mealplans/today", reply: `[{"id":7}]`},
		{name: "random", args: []string{"random", "--date", "2026-01-05", "--entry-type", "lunch"},
			method: "POST", path: "/api/households/mealplans/random",
			body: map[string]any{"date": "2026-01-05", "entryType": "lunch"}, reply: `{"id":10}`},
		{name: "reorder", args: []string{"reorder", "--data", `[{"date":"2026-01-05","entryIds":[8,7]}]`},
			method: "PUT", path: "/api/households/mealplans/reorder",
			body: []any{map[string]any{"date": "2026-01-05", "entryIds": []any{8, 7}}}, reply: `[{"id":8},{"id":7}]`},
		{name: "rule list", args: []string{"rule", "list", "--page", "2"}, method: "GET", path: "/api/households/mealplans/rules",
			query: map[string][]string{"page": {"2"}}, reply: `{"items":[]}`},
		{name: "rule get", args: []string{"rule", "get", "r-1"}, method: "GET", path: "/api/households/mealplans/rules/r-1", reply: `{"id":"r-1"}`},
		{name: "rule create", args: []string{"rule", "create", "--day", "monday", "--entry-type", "dinner", "--query-filter-string", "tags.name = \"quick\""},
			method: "POST", path: "/api/households/mealplans/rules",
			body:  map[string]any{"day": "monday", "entryType": "dinner", "queryFilterString": `tags.name = "quick"`},
			reply: `{"id":"r-2"}`},
		{name: "rule update replace", args: []string{"rule", "update", "r-1", "--replace", "--day", "friday"},
			method: "PUT", path: "/api/households/mealplans/rules/r-1", body: map[string]any{"day": "friday"}, reply: `{"id":"r-1"}`},
		{name: "rule delete", args: []string{"rule", "delete", "r-1"}, method: "DELETE", path: "/api/households/mealplans/rules/r-1", reply: `{"id":"r-1"}`},
		{name: "ical get-token", args: []string{"ical", "get-token"}, method: "GET", path: "/api/households/mealplans/ical", reply: `{"token":"tok"}`},
		{name: "ical create-token", args: []string{"ical", "create-token"}, method: "POST", path: "/api/households/mealplans/ical", reply: `{"token":"tok2"}`},
		{name: "ical delete-token", args: []string{"ical", "delete-token"}, method: "DELETE", path: "/api/households/mealplans/ical", reply: `{"token":null}`},
	})
}

func TestMealplanUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	current := map[string]any{"id": 7, "date": "2026-01-05", "entryType": "dinner", "title": "", "groupId": "g", "userId": "u"}
	srv.Expect("GET", "/api/households/mealplans/7").Reply(200, current)
	put := srv.Expect("PUT", "/api/households/mealplans/7").
		JSONBody(map[string]any{"id": 7, "date": "2026-01-06", "entryType": "dinner", "title": "Soup", "groupId": "g", "userId": "u"}).
		Reply(200, `{"id":7,"title":"Soup"}`)
	out, errOut, code := testutil.Run(t, mealplan(), srv, "update", "7", "--date", "2026-01-06", "--title", "Soup")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"id":7,"title":"Soup"}`)
	if put.Request() == nil {
		t.Fatal("no PUT")
	}
}

func TestRuleUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/mealplans/rules/r-1").Reply(200, `{"id":"r-1","day":"monday","entryType":"dinner","queryFilterString":""}`)
	srv.Expect("PUT", "/api/households/mealplans/rules/r-1").
		JSONBody(`{"id":"r-1","day":"unset","entryType":"dinner","queryFilterString":""}`).
		Reply(200, `{"id":"r-1"}`)
	if _, errOut, code := testutil.Run(t, mealplan(), srv, "rule", "update", "r-1", "--day", "unset"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestMealplanListAllAndTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/mealplans").Query("page", "1").Query("perPage", "100").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":1,"date":"2026-01-05","entryType":"dinner","title":"","recipe":{"name":"Pasta"}}]}`)
	srv.Expect("GET", "/api/households/mealplans").Query("page", "2").Query("perPage", "100").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":2,"date":"2026-01-06","entryType":"lunch","title":"Out","recipe":null}]}`)
	out, errOut, code := testutil.Run(t, mealplan(), srv, "list", "--all")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"total":2,"items":[
		{"id":1,"date":"2026-01-05","entryType":"dinner","title":"","recipe":{"name":"Pasta"}},
		{"id":2,"date":"2026-01-06","entryType":"lunch","title":"Out","recipe":null}]}`)

	srv.Expect("GET", "/api/households/mealplans").
		Reply(200, `{"total":1,"total_pages":1,"items":[{"id":1,"date":"2026-01-05","entryType":"dinner","title":"","recipe":{"name":"Pasta"}}]}`)
	out, errOut, code = testutil.Run(t, mealplan(), srv, "list", "--output", "table")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(out, "RECIPE_NAME") || !strings.Contains(out, "Pasta") || !strings.Contains(out, "2026-01-05") {
		t.Errorf("table:\n%s", out)
	}
}

func TestMealplanListBadDate(t *testing.T) {
	srv := testutil.Server(t)
	_, errOut, code := testutil.Run(t, mealplan(), srv, "list", "--start-date", "05/01/2026")
	if kind, _ := testutil.ErrorKind(t, errOut); code != 2 || kind != "usage" {
		t.Errorf("exit %d kind %s", code, kind)
	}
}

func TestReorderNeedsArray(t *testing.T) {
	srv := testutil.Server(t)
	for _, args := range [][]string{{"reorder"}, {"reorder", "--data", `{"date":"2026-01-05"}`}} {
		if _, errOut, code := testutil.Run(t, mealplan(), srv, args...); code != 2 {
			t.Errorf("%v: exit %d %s", args, code, errOut)
		}
	}
}

func TestIcalFeed(t *testing.T) {
	ics := []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n")
	path := filepath.Join(t.TempDir(), "plan.ics")
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/mealplans/ical/tok").ExactQuery().
		Query("types", "dinner", "lunch").Query("tz", "Europe/Paris").Query("lang", "fr-FR").Query("duration", "45").
		Query("includeNotes", "true").Query("dinner", "19:30").
		Header("Authorization", "").
		ReplyRaw(200, "text/calendar; charset=utf-8", ics)
	r := testutil.RunWith(t, mealplan(), testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}},
		"ical", "feed", "tok", "--out", path, "--type", "dinner", "--type", "lunch", "--tz", "Europe/Paris",
		"--feed-lang", "fr-FR", "--duration", "45", "--include-notes", "--dinner", "19:30")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	testutil.AssertJSON(t, r.Stdout, map[string]any{"path": path, "bytes": len(ics), "content_type": "text/calendar; charset=utf-8"})
	if got, err := os.ReadFile(path); err != nil || string(got) != string(ics) {
		t.Errorf("written %q, %v", got, err)
	}
}

func TestMealplanErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/mealplans/99").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, mealplan(), srv, "get", "99")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Not found"},"operation":"get_one_api_households_mealplans__item_id__get"}}`)

	srv.Expect("POST", "/api/households/mealplans").Reply(422, `{"detail":[{"loc":["body","date"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, mealplan(), srv, "create", "--title", "x")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}
}

func TestMealplanNeedsAPIKey(t *testing.T) {
	srv := testutil.Server(t)
	r := testutil.RunWith(t, mealplan(), testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "today")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 3 || kind != "config" {
		t.Errorf("exit %d kind %s", r.Exit, kind)
	}
}
