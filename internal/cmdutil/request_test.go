package cmdutil_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
	"github.com/damione1/mealie-cli/internal/testutil"
)

type rawGetCmd struct {
	ID string `arg:""`
}

func (c *rawGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_cookbooks__item_id__get"}
}
func (c *rawGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Get("/api/households/cookbooks/" + url.PathEscape(c.ID)))
}

type filteredListCmd struct {
	cmdutil.PageFlags
	Tag []string `name:"tag" sep:"none"`
}

func (c *filteredListCmd) OperationIDs() []string { return []string{"get_all_api_recipes_get"} }
func (c *filteredListCmd) Run(env *cmdutil.Env) error {
	params := &mealie.GetAllApiRecipesGetParams{}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiRecipesGet(env.Ctx, params, cmdutil.AddQuery(url.Values{"tags": c.Tag}), edit)
	})
}

type pagedCmd struct {
	cmdutil.PageFlags
}

func (c *pagedCmd) OperationIDs() []string { return []string{"get_all_api_households_webhooks_get"} }
func (c *pagedCmd) Run(env *cmdutil.Env) error {
	return cmdutil.ListPages(env, &c.PageFlags, env.Client().GetAllApiHouseholdsWebhooksGet)
}

type arrayCmd struct {
	cmdutil.DataFlags
}

func (c *arrayCmd) OperationIDs() []string { return []string{"update_many_api_recipes_put"} }
func (c *arrayCmd) Run(env *cmdutil.Env) error {
	body, err := c.ArrayBody(env)
	if err != nil {
		return err
	}
	return env.PrintJSON(body)
}

type textCmd struct {
	Text string `arg:""`
}

func (c *textCmd) OperationIDs() []string { return []string{"fake_text"} }
func (c *textCmd) Run(env *cmdutil.Env) error {
	s, err := cmdutil.ReadText(env, c.Text)
	if err != nil {
		return err
	}
	return env.PrintJSON(map[string]string{"text": s})
}

type requestGroup struct {
	Raw   rawGetCmd       `cmd:""`
	List  filteredListCmd `cmd:""`
	Paged pagedCmd        `cmd:""`
	Array arrayCmd        `cmd:""`
	Text  textCmd         `cmd:""`
}

func TestEnvGet(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/cookbooks/a b").Header("Accept-Language", "fr-FR").Reply(200, `{"id":"a b"}`)
	out, errOut, code := testutil.Run(t, &requestGroup{}, srv, "raw", "a b", "--lang", "fr-FR")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"id":"a b"}`)

	srv.Expect("GET", "/mealie/api/households/cookbooks/c1").Reply(200, `{}`)
	r := testutil.RunWith(t, &requestGroup{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_URL": srv.URL + "/mealie"}}, "raw", "c1")
	if r.Exit != 0 {
		t.Fatalf("subpath: exit %d %s", r.Exit, r.Stderr)
	}

	srv.Expect("GET", "/api/households/cookbooks/gone").Reply(404, `{"detail":"nope"}`)
	if _, _, code := testutil.Run(t, &requestGroup{}, srv, "raw", "gone"); code != 5 {
		t.Errorf("404: exit %d", code)
	}

	r = testutil.RunWith(t, &requestGroup{}, testutil.Options{}, "raw", "x")
	if r.Exit != 3 {
		t.Errorf("unconfigured: exit %d %s", r.Exit, r.Stderr)
	}
}

func TestAddQuery(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/recipes").Query("tags", "vegan", "a,b").Query("perPage", "5").ExactQuery().Reply(200, `{"items":[]}`)
	if _, errOut, code := testutil.Run(t, &requestGroup{}, srv, "list", "--tag", "vegan", "--tag", "a,b", "--per-page", "5"); code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
}

func TestListPages(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/webhooks").Query("page", "1").Query("perPage", "1").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"w1"}]}`)
	srv.Expect("GET", "/api/households/webhooks").Query("page", "2").Query("perPage", "1").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"w2"}]}`)
	out, errOut, code := testutil.Run(t, &requestGroup{}, srv, "paged", "--all", "--per-page", "1")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"total":2,"items":[{"id":"w1"},{"id":"w2"}]}`)
}

func TestArrayBody(t *testing.T) {
	out, errOut, code := testutil.Run(t, &requestGroup{}, nil, "array", "--data", `[{"id":1}]`)
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `[{"id":1}]`)
	for _, args := range [][]string{{"array"}, {"array", "--data", `{"id":1}`}} {
		if _, errOut, code := testutil.Run(t, &requestGroup{}, nil, args...); code != 2 || !strings.Contains(errOut, "JSON array") {
			t.Errorf("%v: exit %d %s", args, code, errOut)
		}
	}
}

func TestReadText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(path, []byte("from file"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		arg, stdin, want string
	}{
		"literal": {"plain text", "", "plain text"},
		"file":    {"@" + path, "", "from file"},
		"stdin":   {"-", "from stdin", "from stdin"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := testutil.RunWith(t, &requestGroup{}, testutil.Options{Stdin: c.stdin}, "text", c.arg)
			if r.Exit != 0 {
				t.Fatalf("exit %d %s", r.Exit, r.Stderr)
			}
			testutil.AssertJSON(t, r.Stdout, map[string]string{"text": c.want})
		})
	}
	if r := testutil.RunWith(t, &requestGroup{}, testutil.Options{}, "text", "@/nonexistent/file"); r.Exit != 1 {
		t.Errorf("missing file: exit %d", r.Exit)
	}
}
