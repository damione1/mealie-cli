package catalog_test

import (
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/catalog"
	"github.com/damione1/mealie-cli/internal/testutil"
)

type resourceCase struct {
	name        string
	group       func() any
	base        string
	empty       bool
	slug        bool
	seed        string
	mergeMethod string
	mergeBody   string
	createArgs  []string
	createBody  string
}

var resources = []resourceCase{
	{
		name: "food", group: func() any { return &catalog.FoodCmd{} }, base: "/api/foods",
		empty: true, seed: "/api/groups/seeders/foods",
		mergeMethod: "PUT", mergeBody: `{"fromFood":"a","toFood":"b"}`,
		createArgs: []string{"--name", "tomato", "--plural-name", "tomatoes", "--description", "red", "--label-id", "l1"},
		createBody: `{"name":"tomato","pluralName":"tomatoes","description":"red","labelId":"l1"}`,
	},
	{
		name: "unit", group: func() any { return &catalog.UnitCmd{} }, base: "/api/units",
		seed:        "/api/groups/seeders/units",
		mergeMethod: "PUT", mergeBody: `{"fromUnit":"a","toUnit":"b"}`,
		createArgs: []string{"--name", "gram", "--abbreviation", "g", "--plural-abbreviation", "g",
			"--use-abbreviation", "--no-fraction"},
		createBody: `{"name":"gram","abbreviation":"g","pluralAbbreviation":"g","useAbbreviation":true,"fraction":false}`,
	},
	{
		name: "label", group: func() any { return &catalog.LabelCmd{} }, base: "/api/groups/labels",
		empty: true, mergeMethod: "POST", mergeBody: `{"fromId":"a","toId":"b"}`,
		createArgs: []string{"--name", "Produce", "--color", "#00FF00"},
		createBody: `{"name":"Produce","color":"#00FF00"}`,
	},
	{
		name: "tag", group: func() any { return &catalog.TagCmd{} }, base: "/api/organizers/tags",
		empty: true, slug: true, mergeMethod: "POST", mergeBody: `{"fromId":"a","toId":"b"}`,
		createArgs: []string{"--name", "Vegan"}, createBody: `{"name":"Vegan"}`,
	},
	{
		name: "category", group: func() any { return &catalog.CategoryCmd{} }, base: "/api/organizers/categories",
		empty: true, slug: true, mergeMethod: "POST", mergeBody: `{"fromId":"a","toId":"b"}`,
		createArgs: []string{"--name", "Dinner"}, createBody: `{"name":"Dinner"}`,
	},
	{
		name: "tool", group: func() any { return &catalog.ToolCmd{} }, base: "/api/organizers/tools",
		empty: true, slug: true, mergeMethod: "POST", mergeBody: `{"fromId":"a","toId":"b"}`,
		createArgs: []string{"--name", "Wok"}, createBody: `{"name":"Wok"}`,
	},
}

const item = `{"id":"1","slug":"one","name":"One","extras":{"a":"1"}}`

func run(t *testing.T, rc resourceCase, srv *testutil.MockServer, args ...string) string {
	t.Helper()
	out, errOut, code := testutil.Run(t, rc.group(), srv, args...)
	if code != 0 {
		t.Fatalf("%s %s: exit %d: %s", rc.name, strings.Join(args, " "), code, errOut)
	}
	return out
}

func TestOperations(t *testing.T) {
	page := `{"page":2,"per_page":5,"total":6,"total_pages":2,"items":[` + item + `]}`
	for _, rc := range resources {
		t.Run(rc.name+"/list", func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", rc.base).ExactQuery().Query("search", "on").Query("page", "2").Query("perPage", "5").
				Query("orderBy", "name").Query("orderDirection", "desc").Reply(200, page)
			out := run(t, rc, srv, "list", "--search", "on", "--page", "2", "--per-page", "5",
				"--order-by", "name", "--order-direction", "desc")
			testutil.AssertJSON(t, out, page)
		})
		t.Run(rc.name+"/get", func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", rc.base+"/1").ExactQuery().Reply(200, item)
			testutil.AssertJSON(t, run(t, rc, srv, "get", "1"), item)
		})
		t.Run(rc.name+"/create", func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("POST", rc.base).ExactQuery().Header("Content-Type", "application/json").
				JSONBody(rc.createBody).Reply(201, item)
			testutil.AssertJSON(t, run(t, rc, srv, append([]string{"create"}, rc.createArgs...)...), item)
		})
		t.Run(rc.name+"/update", func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", rc.base+"/1").Reply(200, item)
			want := `{"id":"1","slug":"one","name":"Two","extras":{"a":"1","b":"2"}}`
			srv.Expect("PUT", rc.base+"/1").ExactQuery().JSONBody(want).Reply(200, want)
			out := run(t, rc, srv, "update", "1", "--name", "Two", "--data", `{"extras":{"b":"2"}}`)
			testutil.AssertJSON(t, out, want)
		})
		t.Run(rc.name+"/delete", func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("DELETE", rc.base+"/1").ExactQuery().Reply(200, item)
			testutil.AssertJSON(t, run(t, rc, srv, "delete", "1"), item)
		})
		t.Run(rc.name+"/merge", func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect(rc.mergeMethod, rc.base+"/merge").ExactQuery().JSONBody(rc.mergeBody).
				Reply(200, `{"message":"merged"}`)
			testutil.AssertJSON(t, run(t, rc, srv, "merge", "--from", "a", "--to", "b"), `{"message":"merged"}`)
		})
		if rc.empty {
			t.Run(rc.name+"/empty", func(t *testing.T) {
				srv := testutil.Server(t)
				srv.Expect("GET", rc.base+"/empty").ExactQuery().Reply(200, "["+item+"]")
				testutil.AssertJSON(t, run(t, rc, srv, "empty"), "["+item+"]")
			})
		}
		if rc.slug {
			t.Run(rc.name+"/get-by-slug", func(t *testing.T) {
				srv := testutil.Server(t)
				srv.Expect("GET", rc.base+"/slug/one").ExactQuery().Reply(200, item)
				testutil.AssertJSON(t, run(t, rc, srv, "get-by-slug", "one"), item)
			})
		}
		if rc.seed != "" {
			t.Run(rc.name+"/seed", func(t *testing.T) {
				srv := testutil.Server(t)
				srv.Expect("POST", rc.seed).ExactQuery().JSONBody(`{"locale":"en-US"}`).Reply(200, nil)
				testutil.AssertJSON(t, run(t, rc, srv, "seed", "--locale", "en-US"), `{"ok":true,"status":200}`)
			})
		}
	}
}

func TestUpdateReplace(t *testing.T) {
	srv := testutil.Server(t)
	body := `{"id":"1","groupId":"g","name":"Dairy","color":"#FFFFFF"}`
	srv.Expect("PUT", "/api/groups/labels/1").JSONBody(body).Reply(200, body)
	out, errOut, code := testutil.Run(t, &catalog.LabelCmd{}, srv, "update", "1", "--replace", "--data", body)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, body)
}

func TestCreateDataAndFlags(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/foods").JSONBody(`{"name":"basil","aliases":[{"name":"sweet basil"}]}`).Reply(201, item)
	_, errOut, code := testutil.Run(t, &catalog.FoodCmd{}, srv, "create",
		"--data", `{"name":"x","aliases":[{"name":"sweet basil"}]}`, "--name", "basil")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestListAll(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/organizers/tags").Query("page", "1").Query("perPage", "2").
		Reply(200, `{"page":1,"per_page":2,"total":3,"total_pages":2,"items":[{"id":"1"},{"id":"2"}]}`)
	srv.Expect("GET", "/api/organizers/tags").Query("page", "2").Query("perPage", "2").
		Reply(200, `{"page":2,"per_page":2,"total":3,"total_pages":2,"items":[{"id":"3"}]}`)
	out, errOut, code := testutil.Run(t, &catalog.TagCmd{}, srv, "list", "--all", "--per-page", "2")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"total":3,"items":[{"id":"1"},{"id":"2"},{"id":"3"}]}`)
}

func TestTableOutput(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/foods").Reply(200,
		`{"page":1,"per_page":50,"total":1,"total_pages":1,"items":[{"id":"f1","name":"tomato","pluralName":"tomatoes","label":{"name":"Produce"}}]}`)
	out, errOut, code := testutil.Run(t, &catalog.FoodCmd{}, srv, "list", "-o", "table")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := "ID  NAME    PLURALNAME  LABEL_NAME\nf1  tomato  tomatoes    Produce\n"
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}

	srv.Expect("GET", "/api/organizers/tools/empty").Reply(200, `[{"id":"t1","slug":"wok","name":"Wok"}]`)
	out, errOut, code = testutil.Run(t, &catalog.ToolCmd{}, srv, "empty", "-o", "table")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "ID  SLUG  NAME\nt1  wok   Wok\n"; out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/foods/missing").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, &catalog.FoodCmd{}, srv, "get", "missing")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Not found"},"operation":"get_one_api_foods__item_id__get"}}`)

	srv.Expect("POST", "/api/units").JSONBody(`{}`).
		Reply(422, `{"detail":[{"loc":["body","name"],"msg":"Field required","type":"missing"}]}`)
	_, errOut, code = testutil.Run(t, &catalog.UnitCmd{}, srv, "create")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	r := testutil.RunWith(t, &catalog.TagCmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "list")
	if r.Exit != 3 {
		t.Errorf("missing API key: exit %d: %s", r.Exit, r.Stderr)
	}

	_, _, code = testutil.Run(t, &catalog.TagCmd{}, srv, "list", "--pagination-seed", "x", "--search")
	if code != 2 {
		t.Errorf("missing flag value: exit %d", code)
	}
}
