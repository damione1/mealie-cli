package admin_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/admin"
	"github.com/damione1/mealie-cli/internal/testutil"
)

const (
	groupID    = "11111111-1111-4111-8111-111111111111"
	providerID = "22222222-2222-4222-8222-222222222222"
)

func run(t *testing.T, srv *testutil.MockServer, args ...string) string {
	t.Helper()
	out, errOut, code := testutil.Run(t, &admin.Cmd{}, srv, args...)
	if code != 0 {
		t.Fatalf("%v: exit %d: %s", args, code, errOut)
	}
	return out
}

// TestRequests covers every operation without a request body or with a body built from flags.
func TestRequests(t *testing.T) {
	ai := func(args ...string) []string { return append([]string{"ai", "--group-id", groupID}, args...) }
	aiPath := "/api/admin/groups/" + groupID + "/ai-providers"
	cases := []struct {
		name   string
		args   []string
		method string
		path   string
		query  map[string]string
		body   any
	}{
		{"about info", []string{"about", "info"}, "GET", "/api/admin/about", nil, nil},
		{"about check", []string{"about", "check"}, "GET", "/api/admin/about/check", nil, nil},
		{"about stats", []string{"about", "stats"}, "GET", "/api/admin/about/statistics", nil, nil},
		{"backup list", []string{"backup", "list"}, "GET", "/api/admin/backups", nil, nil},
		{"backup get", []string{"backup", "get", "mealie_2026.zip"}, "GET", "/api/admin/backups/mealie_2026.zip", nil, nil},
		{"backup create", []string{"backup", "create"}, "POST", "/api/admin/backups", nil, nil},
		{"backup delete", []string{"backup", "delete", "old.zip", "--yes"}, "DELETE", "/api/admin/backups/old.zip", nil, nil},
		{"backup restore", []string{"backup", "restore", "old.zip", "--yes"}, "POST", "/api/admin/backups/old.zip/restore", nil, nil},
		{"email check", []string{"email", "check"}, "GET", "/api/admin/email", nil, nil},
		{"email test", []string{"email", "test", "--to", "cook@example.com"}, "POST", "/api/admin/email", nil,
			map[string]any{"email": "cook@example.com"}},
		{"maintenance summary", []string{"maintenance", "summary"}, "GET", "/api/admin/maintenance", nil, nil},
		{"maintenance storage", []string{"maintenance", "storage"}, "GET", "/api/admin/maintenance/storage", nil, nil},
		{"clean images", []string{"maintenance", "clean-images", "--yes"}, "POST", "/api/admin/maintenance/clean/images", nil, nil},
		{"clean recipe folders", []string{"maintenance", "clean-recipe-folders", "--yes"}, "POST", "/api/admin/maintenance/clean/recipe-folders", nil, nil},
		{"clean temp", []string{"maintenance", "clean-temp", "--yes"}, "POST", "/api/admin/maintenance/clean/temp", nil, nil},
		{"group list", []string{"group", "list", "--page", "2", "--per-page", "5", "--order-by", "name", "--order-direction", "asc"},
			"GET", "/api/admin/groups", map[string]string{"page": "2", "perPage": "5", "orderBy": "name", "orderDirection": "asc"}, nil},
		{"group get", []string{"group", "get", "g1"}, "GET", "/api/admin/groups/g1", nil, nil},
		{"group create", []string{"group", "create", "--name", "Family"}, "POST", "/api/admin/groups", nil,
			map[string]any{"name": "Family"}},
		{"group delete", []string{"group", "delete", "g1", "--yes"}, "DELETE", "/api/admin/groups/g1", nil, nil},
		{"household list", []string{"household", "list", "--query-filter", "name LIKE \"A%\""}, "GET", "/api/admin/households",
			map[string]string{"queryFilter": "name LIKE \"A%\""}, nil},
		{"household get", []string{"household", "get", "h1"}, "GET", "/api/admin/households/h1", nil, nil},
		{"household create", []string{"household", "create", "--name", "Cabin", "--group-id", groupID}, "POST", "/api/admin/households", nil,
			map[string]any{"name": "Cabin", "groupId": groupID}},
		{"household delete", []string{"household", "delete", "h1", "--yes"}, "DELETE", "/api/admin/households/h1", nil, nil},
		{"user list", []string{"user", "list", "--per-page", "50"}, "GET", "/api/admin/users", map[string]string{"perPage": "50"}, nil},
		{"user get", []string{"user", "get", "u1"}, "GET", "/api/admin/users/u1", nil, nil},
		{"user delete", []string{"user", "delete", "u1", "--yes"}, "DELETE", "/api/admin/users/u1", nil, nil},
		{"user reset-token", []string{"user", "reset-token", "--email", "cook@example.com"}, "POST", "/api/admin/users/password-reset-token", nil,
			map[string]any{"email": "cook@example.com"}},
		{"user unlock", []string{"user", "unlock"}, "POST", "/api/admin/users/unlock", nil, nil},
		{"user unlock force", []string{"user", "unlock", "--force"}, "POST", "/api/admin/users/unlock", map[string]string{"force": "true"}, nil},
		{"ai prompt list", ai("prompt", "list"), "GET", aiPath + "/prompts", nil, nil},
		{"ai prompt list flag after", []string{"ai", "prompt", "list", "--group-id", groupID}, "GET", aiPath + "/prompts", nil, nil},
		{"ai prompt update", ai("prompt", "update", "recipe-parse", "--mode", "append", "--content", "Use metric units."), "PUT",
			aiPath + "/prompts/recipe-parse", nil, map[string]any{"mode": "append", "content": "Use metric units."}},
		{"ai prompt delete", ai("prompt", "delete", "recipe-parse"), "DELETE", aiPath + "/prompts/recipe-parse", nil, nil},
		{"ai provider get", ai("provider", "get", providerID), "GET", aiPath + "/providers/" + providerID, nil, nil},
		{"ai provider create", ai("provider", "create", "--name", "local", "--model", "llama3", "--base-url", "http://ollama:11434/v1",
			"--request-timeout", "60"), "POST", aiPath + "/providers", nil,
			map[string]any{"name": "local", "model": "llama3", "baseUrl": "http://ollama:11434/v1", "timeout": 60}},
		{"ai provider delete", ai("provider", "delete", providerID), "DELETE", aiPath + "/providers/" + providerID, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := testutil.Server(t)
			e := srv.Expect(c.method, c.path).ExactQuery()
			for k, v := range c.query {
				e.Query(k, v)
			}
			if c.body != nil {
				e.JSONBody(c.body)
			}
			e.Reply(200, `{"ok":"yes"}`)
			out := run(t, srv, c.args...)
			testutil.AssertJSON(t, out, `{"ok":"yes"}`)
		})
	}
}

func TestDataFlag(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/admin/users").JSONBody(map[string]any{
		"username": "cook", "fullName": "A Cook", "email": "cook@example.com", "password": "from-data", "admin": true,
	}).Reply(201, `{"id":"u1"}`)
	out := run(t, srv, "user", "create", "--data", `{"username":"x","password":"from-data"}`,
		"--username", "cook", "--full-name", "A Cook", "--email", "cook@example.com", "--admin")
	testutil.AssertJSON(t, out, `{"id":"u1"}`)
}

func TestUserCreatePasswordStdin(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/admin/users").JSONBody(map[string]any{
		"username": "cook", "fullName": "A Cook", "email": "cook@example.com", "password": "s3cret", "canInvite": false,
	}).Reply(201, `{"id":"u1"}`)
	r := testutil.RunWith(t, &admin.Cmd{}, testutil.Options{Server: srv, Stdin: "s3cret\n"},
		"user", "create", "--username", "cook", "--full-name", "A Cook", "--email", "cook@example.com",
		"--can-invite=false", "--password-stdin")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}

	r = testutil.RunWith(t, &admin.Cmd{}, testutil.Options{Server: srv, Stdin: "{}"},
		"user", "create", "--data", "-", "--password-stdin")
	if r.Exit != 2 {
		t.Errorf("--data - with --password-stdin: exit %d: %s", r.Exit, r.Stderr)
	}
}

func TestProviderAPIKeyStdin(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/admin/groups/"+groupID+"/ai-providers/providers").JSONBody(map[string]any{
		"name": "openai", "model": "gpt", "apiKey": "sk-test",
	}).Reply(200, `{"id":"p1"}`)
	r := testutil.RunWith(t, &admin.Cmd{}, testutil.Options{Server: srv, Stdin: "sk-test\n"},
		"ai", "--group-id", groupID, "provider", "create", "--name", "openai", "--model", "gpt", "--provider-api-key-stdin")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
}

func TestUpdatesReadMergeWrite(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		path    string
		current string
		want    string
	}{
		{"group", []string{"group", "update", "g1", "--name", "Renamed"}, "/api/admin/groups/g1",
			`{"id":"g1","name":"Old","preferences":{"privateGroup":true}}`,
			`{"id":"g1","name":"Renamed","preferences":{"privateGroup":true}}`},
		{"household", []string{"household", "update", "h1", "--name", "Cabin"}, "/api/admin/households/h1",
			`{"id":"h1","name":"Old","groupId":"g1"}`,
			`{"id":"h1","name":"Cabin","groupId":"g1"}`},
		{"user", []string{"user", "update", "u1", "--admin=false", "--data", `{"canOrganize":true}`}, "/api/admin/users/u1",
			`{"id":"u1","username":"cook","admin":true,"canOrganize":false}`,
			`{"id":"u1","username":"cook","admin":false,"canOrganize":true}`},
		{"ai provider", []string{"ai", "--group-id", groupID, "provider", "update", providerID, "--model", "llama3.1"},
			"/api/admin/groups/" + groupID + "/ai-providers/providers/" + providerID,
			`{"id":"p1","name":"local","model":"llama3","timeout":300}`,
			`{"id":"p1","name":"local","model":"llama3.1","timeout":300}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", c.path).Reply(200, c.current)
			srv.Expect("PUT", c.path).JSONBody(c.want).Reply(200, c.want)
			out := run(t, srv, c.args...)
			testutil.AssertJSON(t, out, c.want)
		})
	}
}

func TestUpdateReplace(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/admin/groups/g1").JSONBody(`{"id":"g1","name":"Only"}`).Reply(200, `{"id":"g1"}`)
	run(t, srv, "group", "update", "g1", "--replace", "--data", `{"id":"g1","name":"Only"}`)
}

func TestBackupUpload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "backup.zip")
	if err := os.WriteFile(path, []byte("PK\x03\x04zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := testutil.Server(t)
	e := srv.Expect("POST", "/api/admin/backups/upload").Reply(200, nil)
	out := run(t, srv, "backup", "upload", path)
	testutil.AssertJSON(t, out, `{"ok":true,"status":200}`)
	f, ok := e.Request().Files["archive"]
	if !ok || f.Filename != "backup.zip" || string(f.Content) != "PK\x03\x04zip" {
		t.Errorf("archive part = %+v (found %v)", f, ok)
	}
}

func TestDebugAI(t *testing.T) {
	img := filepath.Join(t.TempDir(), "dish.jpg")
	if err := os.WriteFile(img, []byte("jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := testutil.Server(t)
	withImage := srv.Expect("POST", "/api/admin/debug/openai/"+providerID).Reply(200, `{"success":true,"response":"hi"}`)
	without := srv.Expect("POST", "/api/admin/debug/openai/"+providerID).Reply(200, `{"success":true}`)
	run(t, srv, "debug", "ai", providerID, "--image", img)
	run(t, srv, "debug", "ai", providerID)
	if f := withImage.Request().Files["image"]; f.Filename != "dish.jpg" || string(f.Content) != "jpeg" {
		t.Errorf("image part = %+v", f)
	}
	r := without.Request()
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") || len(r.Files) != 0 {
		t.Errorf("without image: content type %q, files %v", r.Header.Get("Content-Type"), r.Files)
	}
}

func TestDestructiveNeedsYes(t *testing.T) {
	for _, args := range [][]string{
		{"backup", "delete", "a.zip"},
		{"backup", "restore", "a.zip"},
		{"maintenance", "clean-images"},
		{"maintenance", "clean-recipe-folders"},
		{"maintenance", "clean-temp"},
		{"group", "delete", "g1"},
		{"household", "delete", "h1"},
		{"user", "delete", "u1"},
	} {
		srv := testutil.Server(t)
		_, errOut, code := testutil.Run(t, &admin.Cmd{}, srv, args...)
		if kind, _ := testutil.ErrorKind(t, errOut); code != 2 || kind != "usage" {
			t.Errorf("%v without --yes: exit %d kind %s", args, code, kind)
		}
	}
}

func TestGroupIDRequired(t *testing.T) {
	_, errOut, code := testutil.Run(t, &admin.Cmd{}, testutil.Server(t), "ai", "prompt", "list")
	if code != 2 || !strings.Contains(errOut, "group-id") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

func TestNoAPIKey(t *testing.T) {
	srv := testutil.Server(t)
	r := testutil.RunWith(t, &admin.Cmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "about", "info")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 3 || kind != "config" {
		t.Errorf("exit %d kind %s", r.Exit, kind)
	}
}

func TestListAllAndTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/admin/users").Query("page", "1").Query("perPage", "1").
		Reply(200, `{"page":1,"per_page":1,"total":2,"total_pages":2,"items":[{"id":"u1","username":"a"}]}`)
	srv.Expect("GET", "/api/admin/users").Query("page", "2").Query("perPage", "1").
		Reply(200, `{"page":2,"per_page":1,"total":2,"total_pages":2,"items":[{"id":"u2","username":"b"}]}`)
	out := run(t, srv, "user", "list", "--all", "--per-page", "1")
	testutil.AssertJSON(t, out, `{"total":2,"items":[{"id":"u1","username":"a"},{"id":"u2","username":"b"}]}`)

	srv.Expect("GET", "/api/admin/groups").
		Reply(200, `{"page":1,"per_page":50,"total":1,"total_pages":1,"items":[{"id":"g1","name":"Home","slug":"home"}]}`)
	out = run(t, srv, "group", "list", "--output", "table")
	for _, want := range []string{"ID", "NAME", "SLUG", "g1", "Home", "home"} {
		if !strings.Contains(strings.ToUpper(out), strings.ToUpper(want)) {
			t.Errorf("table missing %q:\n%s", want, out)
		}
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/admin/users/missing").Reply(404, `{"detail":"User not found"}`)
	_, errOut, code := testutil.Run(t, &admin.Cmd{}, srv, "user", "get", "missing")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"User not found"},"operation":"get_one_api_admin_users__item_id__get"}}`)

	srv.Expect("POST", "/api/admin/groups").Reply(422, `{"detail":[{"loc":["body","name"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, &admin.Cmd{}, srv, "group", "create")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	srv.Expect("GET", "/api/admin/about").Reply(403, `{"detail":"Not an admin"}`)
	_, errOut, code = testutil.Run(t, &admin.Cmd{}, srv, "about", "info")
	if kind, _ := testutil.ErrorKind(t, errOut); code != 4 || kind != "auth" {
		t.Errorf("403: exit %d kind %s", code, kind)
	}
}
