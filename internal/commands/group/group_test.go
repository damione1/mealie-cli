package group_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/group"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func TestOperations(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		method string
		path   string
		body   any
	}{
		{"show", []string{"show"}, "GET", "/api/groups/self", nil},
		{"storage", []string{"storage"}, "GET", "/api/groups/storage", nil},
		{"member", []string{"member", "cook"}, "GET", "/api/groups/members/cook", nil},
		{"preferences get", []string{"preferences", "get"}, "GET", "/api/groups/preferences", nil},
		{"preferences update", []string{"preferences", "update", "--private-group", "--no-show-announcements"},
			"PUT", "/api/groups/preferences", `{"privateGroup":true,"showAnnouncements":false}`},
		{"household get", []string{"household", "get", "family"}, "GET", "/api/groups/households/family", nil},
		{"report get", []string{"report", "get", "r1"}, "GET", "/api/groups/reports/r1", nil},
		{"report delete", []string{"report", "delete", "r1"}, "DELETE", "/api/groups/reports/r1", nil},
		{"report list", []string{"report", "list"}, "GET", "/api/groups/reports", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := testutil.Server(t)
			exp := srv.Expect(tc.method, tc.path).ExactQuery().Reply(200, `{"id":"x1"}`)
			if tc.body != nil {
				exp.JSONBody(tc.body).Header("Content-Type", "application/json")
			}
			out, errOut, code := testutil.Run(t, &group.Cmd{}, srv, tc.args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			testutil.AssertJSON(t, out, `{"id":"x1"}`)
		})
	}
}

func TestMemberEscaping(t *testing.T) {
	srv := testutil.Server(t)
	req := srv.Expect("GET", "/api/groups/members/jane doe?x").ExactQuery().Reply(200, `{"id":"u1"}`)
	_, errOut, code := testutil.Run(t, &group.Cmd{}, srv, "member", "jane doe?x")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if got := req.Request().Header.Get("Authorization"); got != "Bearer "+testutil.TestAPIKey {
		t.Errorf("authorization %q", got)
	}
}

func TestReportListType(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/groups/reports").ExactQuery().Query("report_type", "migration").
		Reply(200, `[{"id":"r1","name":"Import","category":"migration","status":"success","timestamp":"2026-01-01T00:00:00"}]`)
	out, errOut, code := testutil.Run(t, &group.Cmd{}, srv, "report", "list", "--report-type", "migration", "-o", "table")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[1], "migration") {
		t.Errorf("table:\n%s", out)
	}
}

func TestLists(t *testing.T) {
	for _, tc := range []struct {
		args []string
		path string
	}{
		{[]string{"members"}, "/api/groups/members"},
		{[]string{"household", "list"}, "/api/groups/households"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", tc.path).ExactQuery().Query("page", "1").Query("perPage", "1").
				Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"a"}]}`)
			srv.Expect("GET", tc.path).ExactQuery().Query("page", "2").Query("perPage", "1").
				Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"b"}]}`)
			args := append(append([]string{}, tc.args...), "--all", "--per-page", "1")
			out, errOut, code := testutil.Run(t, &group.Cmd{}, srv, args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			testutil.AssertJSON(t, out, `{"total":2,"items":[{"id":"a"},{"id":"b"}]}`)

			srv.Expect("GET", tc.path).ExactQuery().Query("queryFilter", "name = x").Query("orderBy", "name").
				Reply(200, `{"items":[{"id":"a","slug":"s","name":"x"}]}`)
			args = append(append([]string{}, tc.args...), "--query-filter", "name = x", "--order-by", "name", "--output", "table")
			out, errOut, code = testutil.Run(t, &group.Cmd{}, srv, args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			if lines := strings.Split(strings.TrimSpace(out), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], "ID") {
				t.Errorf("table:\n%s", out)
			}
		})
	}
}

func TestMigrate(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "export.zip")
	if err := os.WriteFile(archive, []byte("PK\x03\x04zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := testutil.Server(t)
	exp := srv.Expect("POST", "/api/groups/migrations").Reply(200, `{"id":"r1","category":"migration"}`)
	out, errOut, code := testutil.Run(t, &group.Cmd{}, srv, "migrate", archive, "--type", "tandoor", "--add-migration-tag")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"id":"r1","category":"migration"}`)
	req := exp.Request()
	if got := req.Form.Get("migration_type"); got != "tandoor" {
		t.Errorf("migration_type %q", got)
	}
	if got := req.Form.Get("add_migration_tag"); got != "true" {
		t.Errorf("add_migration_tag %q", got)
	}
	if f := req.Files["archive"]; f.Filename != "export.zip" || string(f.Content) != "PK\x03\x04zip" {
		t.Errorf("archive %+v", f)
	}
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "multipart/form-data") {
		t.Errorf("content type %q", req.Header.Get("Content-Type"))
	}

	r := testutil.RunWith(t, &group.Cmd{}, testutil.Options{Server: srv}, "migrate", archive, "--type", "unknown")
	if r.Exit != 2 {
		t.Errorf("bad type: exit %d", r.Exit)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/groups/reports/missing").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, &group.Cmd{}, srv, "report", "get", "missing")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Not found"},"operation":"get_one_api_groups_reports__item_id__get"}}`)

	srv.Expect("GET", "/api/groups/members/nobody").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code = testutil.Run(t, &group.Cmd{}, srv, "member", "nobody")
	if kind, _ := testutil.ErrorKind(t, errOut); code != 5 || kind != "not_found" {
		t.Errorf("member 404: exit %d kind %s", code, kind)
	}

	srv.Expect("PUT", "/api/groups/preferences").Reply(422, `{"detail":[{"loc":["body","privateGroup"],"msg":"bad"}]}`)
	_, errOut, code = testutil.Run(t, &group.Cmd{}, srv, "preferences", "update", "--data", `{"privateGroup":"x"}`)
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	r := testutil.RunWith(t, &group.Cmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "show")
	if r.Exit != 3 {
		t.Errorf("missing key: exit %d: %s", r.Exit, r.Stderr)
	}
}
