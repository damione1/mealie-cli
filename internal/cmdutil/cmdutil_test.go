package cmdutil_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
	"github.com/damione1/mealie-cli/internal/testutil"
)

type infoCmd struct{}

func (c *infoCmd) OperationIDs() []string { return []string{"get_app_info_api_app_about_get"} }
func (c *infoCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetAppInfoApiAppAboutGet(env.Ctx))
}

type logoCmd struct {
	cmdutil.OutFlags
}

func (c *logoCmd) OperationIDs() []string {
	return []string{"get_app_branding_logo_api_app_about_branding_logo_get"}
}
func (c *logoCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetAppBrandingLogoApiAppAboutBrandingLogoGet(env.Ctx))
}

type tagListCmd struct {
	cmdutil.PageFlags
	Search *string `name:"search"`
}

func (c *tagListCmd) OperationIDs() []string   { return []string{"get_all_api_organizers_tags_get"} }
func (c *tagListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "name", "group.slug"} }
func (c *tagListCmd) Run(env *cmdutil.Env) error {
	params := &mealie.GetAllApiOrganizersTagsGetParams{Search: c.Search}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiOrganizersTagsGet(env.Ctx, params, edit)
	})
}

type tagCreateCmd struct {
	cmdutil.DataFlags
	Name   *string `name:"name"`
	Public *bool   `name:"public"`
	Clear  bool    `name:"clear-description"`
}

func (c *tagCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_organizers_tags_post"}
}
func (c *tagCreateCmd) Run(env *cmdutil.Env) error {
	fields := cmdutil.Fields{"name": c.Name, "settings.public": c.Public}
	if c.Clear {
		fields["description"] = cmdutil.Null
	}
	body, err := c.Body(env, fields)
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiOrganizersTagsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

type tagUpdateCmd struct {
	ID string `arg:""`
	cmdutil.UpdateFlags
	Name *string `name:"name"`
}

func (c *tagUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_organizers_tags__item_id__put"}
}
func (c *tagUpdateCmd) Run(env *cmdutil.Env) error {
	return env.Update(&c.UpdateFlags, cmdutil.Fields{"name": c.Name},
		func() (*http.Response, error) {
			return env.Client().GetOneApiOrganizersTagsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return env.Client().UpdateOneApiOrganizersTagsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

type tagDeleteAllCmd struct {
	cmdutil.YesFlag
}

func (c *tagDeleteAllCmd) OperationIDs() []string { return []string{"fake_delete"} }
func (c *tagDeleteAllCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("tag delete-all"); err != nil {
		return err
	}
	return env.PrintJSON(map[string]bool{"deleted": true})
}

type imageCmd struct {
	Slug string `arg:""`
	File string `arg:""`
}

func (c *imageCmd) OperationIDs() []string {
	return []string{"update_recipe_image_api_recipes__slug__image_put"}
}
func (c *imageCmd) Run(env *cmdutil.Env) error {
	ct, body, err := cmdutil.Multipart(cmdutil.FilePart("image", c.File), cmdutil.FieldPart("extension", "png"))
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateRecipeImageApiRecipesSlugImagePutWithBody(env.Ctx, c.Slug, nil, ct, body))
}

type loginCmd struct{}

func (c *loginCmd) OperationIDs() []string { return []string{"get_token_api_auth_token_post"} }
func (c *loginCmd) Run(env *cmdutil.Env) error {
	ct, body := cmdutil.Form(url.Values{"username": {"cook"}, "password": {"secret"}})
	return env.Print(env.Client().GetTokenApiAuthTokenPostWithBody(env.Ctx, ct, body))
}

type streamCmd struct{}

func (c *streamCmd) OperationIDs() []string {
	return []string{"parse_recipe_url_stream_api_recipes_create_url_stream_post"}
}
func (c *streamCmd) Run(env *cmdutil.Env) error {
	return env.StreamSSE(env.Client().ParseRecipeUrlStreamApiRecipesCreateUrlStreamPostWithBody(env.Ctx, nil, cmdutil.JSON,
		cmdutil.Reader(map[string]string{"url": "https://recipes.example.com/pasta"})))
}

type redirectCmd struct{}

func (c *redirectCmd) OperationIDs() []string { return []string{"oauth_login_api_auth_oauth_get"} }
func (c *redirectCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.NoRedirectClient().OauthLoginApiAuthOauthGet(env.Ctx))
}

type authCmd struct{}

func (c *authCmd) OperationIDs() []string { return []string{"get_logged_in_user_api_users_self_get"} }
func (c *authCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserApiUsersSelfGet(env.Ctx, nil))
}

type group struct {
	Info      infoCmd         `cmd:""`
	Logo      logoCmd         `cmd:""`
	List      tagListCmd      `cmd:""`
	Create    tagCreateCmd    `cmd:""`
	Update    tagUpdateCmd    `cmd:""`
	DeleteAll tagDeleteAllCmd `cmd:""`
	Image     imageCmd        `cmd:""`
	Login     loginCmd        `cmd:""`
	Stream    streamCmd       `cmd:""`
	Redirect  redirectCmd     `cmd:""`
	Self      authCmd         `cmd:""`
}

func TestPrintJSONIndentAndCompact(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about").Header("Accept-Language", "fr-FR").Reply(200, `{"version":"v3.33.0","production":true}`)
	out, errOut, code := testutil.Run(t, &group{}, srv, "info", "--lang", "fr-FR")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if out != "{\n  \"version\": \"v3.33.0\",\n  \"production\": true\n}\n" {
		t.Errorf("unexpected output %q", out)
	}
	srv.Expect("GET", "/api/app/about").Reply(200, `{"version":"v3.33.0"}`)
	out, _, _ = testutil.Run(t, &group{}, srv, "info", "--compact")
	if out != "{\"version\":\"v3.33.0\"}\n" {
		t.Errorf("compact output %q", out)
	}
	srv.Expect("GET", "/api/app/about").Reply(200, `{"a": 1}`)
	out, _, _ = testutil.Run(t, &group{}, srv, "info", "-o", "raw")
	if out != `{"a": 1}` {
		t.Errorf("raw output %q", out)
	}
}

func TestPrintEmptyBody(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about").Reply(204, nil)
	out, _, code := testutil.Run(t, &group{}, srv, "info")
	if code != 0 {
		t.Fatal(code)
	}
	testutil.AssertJSON(t, out, `{"ok":true,"status":204}`)
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status int
		kind   string
		exit   int
	}{
		{401, cmdutil.KindAuth, 4},
		{403, cmdutil.KindAuth, 4},
		{404, cmdutil.KindNotFound, 5},
		{400, cmdutil.KindInvalid, 6},
		{409, cmdutil.KindInvalid, 6},
		{422, cmdutil.KindInvalid, 6},
		{500, cmdutil.KindServer, 7},
		{503, cmdutil.KindServer, 7},
	}
	for _, c := range cases {
		srv := testutil.Server(t)
		srv.Expect("GET", "/api/app/about").Reply(c.status, `{"detail":"nope"}`)
		out, errOut, code := testutil.Run(t, &group{}, srv, "info")
		if code != c.exit || out != "" {
			t.Errorf("%d: exit %d, stdout %q", c.status, code, out)
		}
		testutil.AssertJSON(t, errOut, map[string]any{"error": map[string]any{
			"status": c.status, "kind": c.kind, "message": http.StatusText(c.status),
			"detail": map[string]any{"detail": "nope"}, "operation": "get_app_info_api_app_about_get",
		}})
	}
}

func TestNetworkAndConfigErrors(t *testing.T) {
	r := testutil.RunWith(t, &group{}, testutil.Options{Env: map[string]string{"MEALIE_URL": "http://127.0.0.1:1"}}, "info")
	if r.Exit != 8 {
		t.Errorf("network: exit %d %s", r.Exit, r.Stderr)
	}
	r = testutil.RunWith(t, &group{}, testutil.Options{}, "info")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 3 || kind != cmdutil.KindConfig {
		t.Errorf("no url: exit %d %s", r.Exit, r.Stderr)
	}
	r = testutil.RunWith(t, &group{}, testutil.Options{Env: map[string]string{"MEALIE_URL": "https://mealie.example.com"}}, "self")
	if r.Exit != 3 || !strings.Contains(r.Stderr, "no API key") {
		t.Errorf("no key: exit %d %s", r.Exit, r.Stderr)
	}
}

func TestUsageErrors(t *testing.T) {
	_, errOut, code := testutil.Run(t, &group{}, nil, "nope")
	if code != 2 {
		t.Errorf("exit %d", code)
	}
	if kind, _ := testutil.ErrorKind(t, errOut); kind != cmdutil.KindUsage {
		t.Errorf("kind %s", kind)
	}
	out, _, code := testutil.Run(t, &group{}, nil, "--help")
	if code != 0 || !strings.Contains(out, "Usage: mealie") {
		t.Errorf("help: exit %d %q", code, out)
	}
}

func TestBinaryOutput(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\nfake")
	srv := testutil.Server(t)
	path := filepath.Join(t.TempDir(), "logo.png")
	srv.Expect("GET", "/api/app/about/branding-logo").ReplyRaw(200, "image/png", png)
	out, errOut, code := testutil.Run(t, &group{}, srv, "logo", "--out", path)
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": len(png), "content_type": "image/png"})
	if got, _ := os.ReadFile(path); string(got) != string(png) {
		t.Errorf("file content %q", got)
	}

	srv.Expect("GET", "/api/app/about/branding-logo").ReplyRaw(200, "image/png", png)
	out, _, code = testutil.Run(t, &group{}, srv, "logo", "--out", "-")
	if code != 0 || out != string(png) {
		t.Errorf("--out -: exit %d %q", code, out)
	}

	srv.Expect("GET", "/api/app/about/branding-logo").ReplyRaw(200, "image/png", png)
	r := testutil.RunWith(t, &group{}, testutil.Options{Server: srv, StdoutTTY: true}, "logo")
	if r.Exit != 2 || r.Stdout != "" {
		t.Errorf("terminal: exit %d %q", r.Exit, r.Stdout)
	}

	srv.Expect("GET", "/api/app/about/branding-logo").ReplyRaw(200, "image/png", png)
	out, _, code = testutil.Run(t, &group{}, srv, "logo")
	if code != 0 || out != string(png) {
		t.Errorf("pipe: exit %d %q", code, out)
	}
}

func TestPaginationAndFill(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/organizers/tags").Query("perPage", "10").Query("orderDirection", "desc").Query("search", "veg").
		ExactQuery().Reply(200, `{"page":1,"per_page":10,"total":1,"total_pages":1,"items":[{"id":"t1","name":"Vegan"}]}`)
	out, errOut, code := testutil.Run(t, &group{}, srv, "list", "--per-page", "10", "--order-direction", "desc", "--search", "veg")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"page":1,"per_page":10,"total":1,"total_pages":1,"items":[{"id":"t1","name":"Vegan"}]}`)

	srv.Expect("GET", "/api/organizers/tags").Query("page", "1").Query("perPage", "2").
		Reply(200, `{"page":1,"per_page":2,"total":3,"total_pages":2,"items":[{"id":"a"},{"id":"b"}]}`)
	srv.Expect("GET", "/api/organizers/tags").Query("page", "2").Query("perPage", "2").
		Reply(200, `{"page":2,"per_page":2,"total":3,"total_pages":2,"items":[{"id":"c"}]}`)
	out, errOut, code = testutil.Run(t, &group{}, srv, "list", "--all", "--per-page", "2")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"total":3,"items":[{"id":"a"},{"id":"b"},{"id":"c"}]}`)
}

func TestFillRejectsUnsupportedFlag(t *testing.T) {
	var params struct{ Page *int }
	s := "x"
	p := cmdutil.PageFlags{QueryFilter: &s}
	err := p.Fill(&params)
	if cmdutil.ExitCode(err) != 2 {
		t.Errorf("got %v", err)
	}
}

func TestTableOutput(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/organizers/tags").
		Reply(200, `{"items":[{"id":"t1","name":"Vegan","group":{"slug":"home"}},{"id":"t2","name":"Quick\nmeal"}]}`)
	out, _, code := testutil.Run(t, &group{}, srv, "list", "-o", "table")
	if code != 0 {
		t.Fatal(code)
	}
	want := "ID  NAME        GROUP_SLUG\nt1  Vegan       home\nt2  Quick meal  \n"
	if out != want {
		t.Errorf("table:\n%q\nwant\n%q", out, want)
	}
	srv.Expect("GET", "/api/app/about").Reply(200, `{"version":"v3.33.0"}`)
	out, errOut, _ := testutil.Run(t, &group{}, srv, "info", "-o", "table")
	if !strings.Contains(errOut, "no table columns") || !strings.Contains(out, "v3.33.0") {
		t.Errorf("fallback: %q %q", out, errOut)
	}
}

func TestBodyBuilder(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/organizers/tags").
		JSONBody(`{"name":"Override","description":"d","settings":{"public":false}}`).Reply(201, `{"id":"t1"}`)
	_, errOut, code := testutil.Run(t, &group{}, srv, "create", "--data", `{"name":"Old","description":"d"}`, "--name", "Override", "--public=false")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}

	srv.Expect("POST", "/api/organizers/tags").JSONBody(`{"name":"FromStdin","description":null}`).Reply(201, `{}`)
	r := testutil.RunWith(t, &group{}, testutil.Options{Server: srv, Stdin: `{"name":"FromStdin"}`}, "create", "--data", "-", "--clear-description")
	if r.Exit != 0 {
		t.Fatalf("stdin: exit %d %s", r.Exit, r.Stderr)
	}

	file := filepath.Join(t.TempDir(), "tag.json")
	if err := os.WriteFile(file, []byte(`{"name":"FromFile"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Expect("POST", "/api/organizers/tags").JSONBody(`{"name":"FromFile"}`).Reply(201, `{}`)
	if _, errOut, code := testutil.Run(t, &group{}, srv, "create", "--file", file); code != 0 {
		t.Fatalf("file: %d %s", code, errOut)
	}
	srv.Expect("POST", "/api/organizers/tags").JSONBody(`{"name":"At"}`).Reply(201, `{}`)
	if err := os.WriteFile(file, []byte(`{"name":"At"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := testutil.Run(t, &group{}, srv, "create", "--data", "@"+file); code != 0 {
		t.Fatalf("@file: %d %s", code, errOut)
	}

	srv.Expect("POST", "/api/organizers/tags").JSONBody(`{}`).Reply(201, `{}`)
	if _, errOut, code := testutil.Run(t, &group{}, srv, "create"); code != 0 {
		t.Fatalf("empty: %d %s", code, errOut)
	}

	if _, _, code := testutil.Run(t, &group{}, nil, "create", "--data", "{bad"); code != 1 {
		t.Errorf("bad JSON: exit %d", code)
	}
	if _, _, code := testutil.Run(t, &group{}, nil, "create", "--data", "[1]", "--name", "x"); code != 2 {
		t.Errorf("array with fields: exit %d", code)
	}
}

func TestReadMergeWrite(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/organizers/tags/t1").Reply(200, `{"id":"t1","name":"Old","settings":{"a":1,"b":2},"list":[1,2]}`)
	srv.Expect("PUT", "/api/organizers/tags/t1").
		JSONBody(`{"id":"t1","name":"New","settings":{"a":1,"b":null},"list":[3]}`).Reply(200, `{"id":"t1","name":"New"}`)
	out, errOut, code := testutil.Run(t, &group{}, srv, "update", "t1", "--name", "New", "--data", `{"settings":{"b":null},"list":[3]}`)
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"id":"t1","name":"New"}`)

	srv.Expect("PUT", "/api/organizers/tags/t1").JSONBody(`{"name":"Only"}`).Reply(200, `{}`)
	if _, errOut, code := testutil.Run(t, &group{}, srv, "update", "t1", "--replace", "--name", "Only"); code != 0 {
		t.Fatalf("replace: %d %s", code, errOut)
	}

	srv.Expect("GET", "/api/organizers/tags/t9").Reply(404, `{"detail":"not found"}`)
	if _, _, code := testutil.Run(t, &group{}, srv, "update", "t9", "--name", "x"); code != 5 {
		t.Errorf("missing: exit %d", code)
	}
}

func TestYesGuard(t *testing.T) {
	_, errOut, code := testutil.Run(t, &group{}, nil, "delete-all")
	if code != 2 || !strings.Contains(errOut, "--yes") {
		t.Errorf("exit %d %s", code, errOut)
	}
	out, _, code := testutil.Run(t, &group{}, nil, "delete-all", "--yes")
	if code != 0 || !strings.Contains(out, "deleted") {
		t.Errorf("exit %d %s", code, out)
	}
}

func TestMultipart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pasta.png")
	if err := os.WriteFile(file, []byte("img"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := testutil.Server(t)
	exp := srv.Expect("PUT", "/api/recipes/pasta/image").Reply(200, `{"image":"x"}`)
	if _, errOut, code := testutil.Run(t, &group{}, srv, "image", "pasta", file); code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	req := exp.Request()
	if req.Form.Get("extension") != "png" {
		t.Errorf("extension = %q", req.Form.Get("extension"))
	}
	if f := req.Files["image"]; f.Filename != "pasta.png" || string(f.Content) != "img" {
		t.Errorf("image part = %+v", f)
	}
}

func TestForm(t *testing.T) {
	srv := testutil.Server(t)
	exp := srv.Expect("POST", "/api/auth/token").Header("Content-Type", "application/x-www-form-urlencoded").
		Reply(200, `{"access_token":"tok"}`)
	if _, errOut, code := testutil.Run(t, &group{}, srv, "login"); code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	if f := exp.Request().Form; f.Get("username") != "cook" || f.Get("password") != "secret" {
		t.Errorf("form = %v", f)
	}
}

func TestStreamSSE(t *testing.T) {
	stream := "event: progress\ndata: {\"step\": 1}\n\n: comment\nevent: done\ndata: pasta\n\n"
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/recipes/create/url/stream").JSONBody(`{"url":"https://recipes.example.com/pasta"}`).
		ReplyRaw(200, "text/event-stream", []byte(stream))
	out, errOut, code := testutil.Run(t, &group{}, srv, "stream")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	want := "{\"event\":\"progress\",\"data\":{\"step\":1}}\n{\"event\":\"done\",\"data\":\"pasta\"}\n"
	if out != want {
		t.Errorf("got %q want %q", out, want)
	}

	srv.Expect("POST", "/api/recipes/create/url/stream").
		ReplyRaw(200, "text/event-stream", []byte("event: error\ndata: {\"message\":\"boom\"}\n\n"))
	out, errOut, code = testutil.Run(t, &group{}, srv, "stream")
	if code != 7 || !strings.Contains(out, "boom") || !strings.Contains(errOut, "error event") {
		t.Errorf("error event: exit %d %q %q", code, out, errOut)
	}
}

func TestNoRedirect(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/auth/oauth").ReplyHeader("Location", "https://idp.example.com/authorize").Reply(302, nil)
	out, errOut, code := testutil.Run(t, &group{}, srv, "redirect")
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"status":302,"location":"https://idp.example.com/authorize"}`)
}

func TestVerboseLogsWithoutSecrets(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/app/about").Reply(200, `{}`)
	_, errOut, code := testutil.Run(t, &group{}, srv, "info", "--verbose")
	if code != 0 {
		t.Fatal(code)
	}
	if !strings.Contains(errOut, "GET "+srv.URL+"/api/app/about -> 200") || strings.Contains(errOut, testutil.TestAPIKey) {
		t.Errorf("verbose log %q", errOut)
	}
}

func TestOutWritesJSONToo(t *testing.T) {
	srv := testutil.Server(t)
	path := filepath.Join(t.TempDir(), "token.json")
	srv.Expect("GET", "/api/app/about/branding-logo").Reply(200, `{"fileToken":"abc"}`)
	out, errOut, code := testutil.Run(t, &group{}, srv, "logo", "--out", path)
	if code != 0 {
		t.Fatalf("exit %d %s", code, errOut)
	}
	testutil.AssertJSON(t, out, map[string]any{"path": path, "bytes": 19, "content_type": "application/json"})
	if got, _ := os.ReadFile(path); string(got) != `{"fileToken":"abc"}` {
		t.Errorf("file %q", got)
	}
}

func TestTimeoutOnlyBoundsHeaders(t *testing.T) {
	slowBody := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		time.Sleep(300 * time.Millisecond)
		_, _ = io.WriteString(w, "event: done\ndata: 1\n\n")
	}))
	defer slowBody.Close()
	env := map[string]string{"MEALIE_URL": slowBody.URL, "MEALIE_API_KEY": "k"}
	r := testutil.RunWith(t, &group{}, testutil.Options{Env: env}, "stream", "--timeout", "100ms")
	if r.Exit != 0 || !strings.Contains(r.Stdout, "done") {
		t.Errorf("slow body: exit %d %q %s", r.Exit, r.Stdout, r.Stderr)
	}

	slowHeaders := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer slowHeaders.Close()
	env["MEALIE_URL"] = slowHeaders.URL
	r = testutil.RunWith(t, &group{}, testutil.Options{Env: env}, "info", "--timeout", "100ms")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 8 || kind != cmdutil.KindNetwork {
		t.Errorf("slow headers: exit %d %s", r.Exit, r.Stderr)
	}
}

func TestMerge(t *testing.T) {
	got := cmdutil.Merge(map[string]any{"a": map[string]any{"x": 1, "y": 2}, "b": 1},
		map[string]any{"a": map[string]any{"y": nil}, "c": []any{1}})
	if len(got) != 3 || got["a"].(map[string]any)["x"] != 1 || got["a"].(map[string]any)["y"] != nil {
		t.Errorf("merge = %v", got)
	}
}
