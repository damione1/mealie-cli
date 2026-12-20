package household_test

import (
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/household"
	"github.com/damione1/mealie-cli/internal/testutil"
)

type opCase struct {
	name   string
	args   []string
	method string
	path   string
	body   any
}

func TestOperations(t *testing.T) {
	cases := []opCase{
		{"show", []string{"show"}, "GET", "/api/households/self", nil},
		{"stats", []string{"stats"}, "GET", "/api/households/statistics", nil},
		{"recipe", []string{"recipe", "pasta"}, "GET", "/api/households/self/recipes/pasta", nil},
		{"preferences get", []string{"preferences", "get"}, "GET", "/api/households/preferences", nil},
		{"preferences update", []string{"preferences", "update", "--data", `{"privateHousehold":true}`,
			"--no-recipe-public", "--first-day-of-week", "1", "--lock-recipe-edits"},
			"PUT", "/api/households/preferences",
			`{"privateHousehold":true,"recipePublic":false,"firstDayOfWeek":1,"lockRecipeEditsFromOtherHouseholds":true}`},
		{"permissions set", []string{"permissions", "set", "--user-id", "u1", "--can-invite", "--no-can-manage"},
			"PUT", "/api/households/permissions", `{"userId":"u1","canInvite":true,"canManage":false}`},
		{"invite list", []string{"invite", "list"}, "GET", "/api/households/invitations", nil},
		{"invite create", []string{"invite", "create", "--uses", "2", "--household-id", "h1"},
			"POST", "/api/households/invitations", `{"uses":2,"householdId":"h1"}`},
		{"invite email", []string{"invite", "email", "--email", "someone@example.com", "--token", "tok"},
			"POST", "/api/households/invitations/email", `{"email":"someone@example.com","token":"tok"}`},
		{"webhook get", []string{"webhook", "get", "w1"}, "GET", "/api/households/webhooks/w1", nil},
		{"webhook create", []string{"webhook", "create", "--name", "Plan", "--target-url", "https://hooks.example.com/x",
			"--webhook-type", "mealplan", "--scheduled-time", "08:00", "--enabled"},
			"POST", "/api/households/webhooks",
			`{"name":"Plan","url":"https://hooks.example.com/x","webhookType":"mealplan","scheduledTime":"08:00","enabled":true}`},
		{"webhook delete", []string{"webhook", "delete", "w1"}, "DELETE", "/api/households/webhooks/w1", nil},
		{"webhook test", []string{"webhook", "test", "w1"}, "POST", "/api/households/webhooks/w1/test", nil},
		{"webhook rerun", []string{"webhook", "rerun"}, "POST", "/api/households/webhooks/rerun", nil},
		{"notifier get", []string{"notifier", "get", "n1"}, "GET", "/api/households/events/notifications/n1", nil},
		{"notifier create", []string{"notifier", "create", "--name", "Chat", "--apprise-url", "json://notify.example.com"},
			"POST", "/api/households/events/notifications", `{"name":"Chat","appriseUrl":"json://notify.example.com"}`},
		{"notifier delete", []string{"notifier", "delete", "n1"}, "DELETE", "/api/households/events/notifications/n1", nil},
		{"notifier test", []string{"notifier", "test", "n1"}, "POST", "/api/households/events/notifications/n1/test", nil},
		{"action get", []string{"action", "get", "a1"}, "GET", "/api/households/recipe-actions/a1", nil},
		{"action create", []string{"action", "create", "--title", "Print", "--target-url", "https://print.example.com", "--action-type", "link"},
			"POST", "/api/households/recipe-actions", `{"title":"Print","url":"https://print.example.com","actionType":"link"}`},
		{"action delete", []string{"action", "delete", "a1"}, "DELETE", "/api/households/recipe-actions/a1", nil},
		{"action trigger", []string{"action", "trigger", "a1", "pasta", "--scale", "2.5"},
			"POST", "/api/households/recipe-actions/a1/trigger/pasta", `{"recipe_scale":2.5}`},
		{"action trigger without scale", []string{"action", "trigger", "a1", "pasta"},
			"POST", "/api/households/recipe-actions/a1/trigger/pasta", `{}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := testutil.Server(t)
			exp := srv.Expect(tc.method, tc.path).ExactQuery().Reply(200, `{"id":"x1","ok":true}`)
			if tc.body != nil {
				exp.JSONBody(tc.body).Header("Content-Type", "application/json")
			}
			out, errOut, code := testutil.Run(t, &household.Cmd{}, srv, tc.args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			testutil.AssertJSON(t, out, `{"id":"x1","ok":true}`)
		})
	}
}

func TestLists(t *testing.T) {
	for _, tc := range []struct {
		args []string
		path string
	}{
		{[]string{"members"}, "/api/households/members"},
		{[]string{"webhook", "list"}, "/api/households/webhooks"},
		{[]string{"notifier", "list"}, "/api/households/events/notifications"},
		{[]string{"action", "list"}, "/api/households/recipe-actions"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			srv := testutil.Server(t)
			page := `{"page":2,"per_page":5,"total":6,"total_pages":2,"items":[{"id":"i6"}]}`
			srv.Expect("GET", tc.path).ExactQuery().Query("page", "2").Query("perPage", "5").
				Query("orderBy", "name").Query("orderDirection", "desc").Reply(200, page)
			args := append(append([]string{}, tc.args...), "--page", "2", "--per-page", "5", "--order-by", "name", "--order-direction", "desc")
			out, errOut, code := testutil.Run(t, &household.Cmd{}, srv, args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			testutil.AssertJSON(t, out, page)
		})
	}
}

func TestListAll(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/webhooks").Query("page", "1").Query("perPage", "1").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"w1"}]}`)
	srv.Expect("GET", "/api/households/webhooks").Query("page", "2").Query("perPage", "1").
		Reply(200, `{"total":2,"total_pages":2,"items":[{"id":"w2"}]}`)
	out, errOut, code := testutil.Run(t, &household.Cmd{}, srv, "webhook", "list", "--all", "--per-page", "1")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"total":2,"items":[{"id":"w1"},{"id":"w2"}]}`)
}

func TestTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/members").Reply(200,
		`{"total":1,"total_pages":1,"items":[{"id":"u1","username":"cook","fullName":"Test Cook","email":"cook@example.com","admin":false}]}`)
	out, errOut, code := testutil.Run(t, &household.Cmd{}, srv, "members", "--output", "table")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[0], "FULLNAME") ||
		!strings.Contains(lines[1], "cook@example.com") {
		t.Errorf("table:\n%s", out)
	}
}

func TestWebhookUpdate(t *testing.T) {
	srv := testutil.Server(t)
	current := `{"id":"w1","name":"Plan","url":"https://hooks.example.com/x","enabled":true,"webhookType":"mealplan","scheduledTime":"08:00:00","groupId":"g1","householdId":"h1"}`
	srv.Expect("GET", "/api/households/webhooks/w1").Reply(200, current)
	srv.Expect("PUT", "/api/households/webhooks/w1").
		JSONBody(`{"id":"w1","name":"Plan","url":"https://hooks.example.com/y","enabled":false,"webhookType":"mealplan","scheduledTime":"08:00:00","groupId":"g1","householdId":"h1"}`).
		Reply(200, `{"id":"w1"}`)
	out, errOut, code := testutil.Run(t, &household.Cmd{}, srv, "webhook", "update", "w1", "--target-url", "https://hooks.example.com/y", "--no-enabled")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"id":"w1"}`)

	srv.Expect("PUT", "/api/households/webhooks/w1").JSONBody(`{"name":"Only","scheduledTime":"09:00"}`).Reply(200, `{"id":"w1"}`)
	_, errOut, code = testutil.Run(t, &household.Cmd{}, srv, "webhook", "update", "w1", "--replace",
		"--data", `{"name":"Only"}`, "--scheduled-time", "09:00")
	if code != 0 {
		t.Fatalf("replace: exit %d: %s", code, errOut)
	}
}

func TestNotifierUpdate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/events/notifications/n1").
		Reply(200, `{"id":"n1","name":"Chat","enabled":true,"groupId":"g1","householdId":"h1","options":{"recipeCreated":false,"mealplanEntryCreated":true}}`)
	srv.Expect("PUT", "/api/households/events/notifications/n1").
		JSONBody(`{"id":"n1","name":"Chat","enabled":false,"groupId":"g1","householdId":"h1","options":{"recipeCreated":true,"mealplanEntryCreated":true}}`).
		Reply(200, `{"id":"n1"}`)
	_, errOut, code := testutil.Run(t, &household.Cmd{}, srv, "notifier", "update", "n1", "--no-enabled",
		"--data", `{"options":{"recipeCreated":true}}`)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestActionUpdate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/recipe-actions/a1").
		Reply(200, `{"id":"a1","title":"Print","url":"https://print.example.com","actionType":"link","groupId":"g1","householdId":"h1"}`)
	srv.Expect("PUT", "/api/households/recipe-actions/a1").
		JSONBody(`{"id":"a1","title":"Send","url":"https://print.example.com","actionType":"post","groupId":"g1","householdId":"h1"}`).
		Reply(200, `{"id":"a1"}`)
	_, errOut, code := testutil.Run(t, &household.Cmd{}, srv, "action", "update", "a1", "--title", "Send", "--action-type", "post")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/webhooks/missing").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, &household.Cmd{}, srv, "webhook", "get", "missing")
	if code != 5 {
		t.Errorf("404: exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found",
		"detail":{"detail":"Not found"},"operation":"get_one_api_households_webhooks__item_id__get"}}`)

	srv.Expect("POST", "/api/households/invitations").Reply(422, `{"detail":[{"loc":["body","uses"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, &household.Cmd{}, srv, "invite", "create")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}

	r := testutil.RunWith(t, &household.Cmd{}, testutil.Options{Server: srv, Env: map[string]string{"MEALIE_API_KEY": ""}}, "show")
	if r.Exit != 3 {
		t.Errorf("missing key: exit %d: %s", r.Exit, r.Stderr)
	}
}
