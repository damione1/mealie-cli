package planning_test

import (
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/planning"
	"github.com/damione1/mealie-cli/internal/testutil"
)

func shopping() any { return &planning.ListCmd{} }

func TestListCalls(t *testing.T) {
	runCalls(t, shopping, []call{
		{name: "list", args: []string{"list", "--order-by", "name", "--order-direction", "asc"},
			method: "GET", path: "/api/households/shopping/lists",
			query: map[string][]string{"orderBy": {"name"}, "orderDirection": {"asc"}}, reply: `{"items":[{"id":"l1","name":"Groceries"}]}`},
		{name: "get", args: []string{"get", "l1"}, method: "GET", path: "/api/households/shopping/lists/l1", reply: `{"id":"l1"}`},
		{name: "create", args: []string{"create", "--name", "Groceries"}, method: "POST", path: "/api/households/shopping/lists",
			body: map[string]any{"name": "Groceries"}, reply: `{"id":"l1","name":"Groceries"}`},
		{name: "update replace", args: []string{"update", "l1", "--replace", "--data", `{"id":"l1","groupId":"g","userId":"u"}`, "--name", "Weekly"},
			method: "PUT", path: "/api/households/shopping/lists/l1",
			body: map[string]any{"id": "l1", "groupId": "g", "userId": "u", "name": "Weekly"}, reply: `{"id":"l1","name":"Weekly"}`},
		{name: "delete", args: []string{"delete", "l1"}, method: "DELETE", path: "/api/households/shopping/lists/l1", reply: `{"id":"l1"}`},
		{name: "label-settings", args: []string{"label-settings", "l1", "--data", `[{"shoppingListId":"l1","labelId":"lb","position":0,"id":"s1"}]`},
			method: "PUT", path: "/api/households/shopping/lists/l1/label-settings",
			body:  []any{map[string]any{"shoppingListId": "l1", "labelId": "lb", "position": 0, "id": "s1"}},
			reply: `{"id":"l1"}`},
		{name: "add-recipes flags", args: []string{"add-recipes", "l1", "--recipe-id", "r1", "--recipe-id", "r2"},
			method: "POST", path: "/api/households/shopping/lists/l1/recipe",
			body: []any{map[string]any{"recipeId": "r1"}, map[string]any{"recipeId": "r2"}}, reply: `{"id":"l1"}`},
		{name: "add-recipes data", args: []string{"add-recipes", "l1", "--data", `[{"recipeId":"r1","recipeIncrementQuantity":2}]`},
			method: "POST", path: "/api/households/shopping/lists/l1/recipe",
			body: []any{map[string]any{"recipeId": "r1", "recipeIncrementQuantity": 2}}, reply: `{"id":"l1"}`},
		{name: "add-recipe", args: []string{"add-recipe", "l1", "r1", "--scale", "2"},
			method: "POST", path: "/api/households/shopping/lists/l1/recipe/r1",
			body: map[string]any{"recipeIncrementQuantity": 2}, reply: `{"id":"l1"}`},
		{name: "add-recipe default", args: []string{"add-recipe", "l1", "r1"},
			method: "POST", path: "/api/households/shopping/lists/l1/recipe/r1", body: map[string]any{}, reply: `{"id":"l1"}`},
		{name: "remove-recipe", args: []string{"remove-recipe", "l1", "r1", "--scale", "1.5"},
			method: "POST", path: "/api/households/shopping/lists/l1/recipe/r1/delete",
			body: map[string]any{"recipeDecrementQuantity": 1.5}, reply: `{"id":"l1"}`},
		{name: "item list", args: []string{"item", "list", "--query-filter", "shoppingListId=l1"},
			method: "GET", path: "/api/households/shopping/items",
			query: map[string][]string{"queryFilter": {"shoppingListId=l1"}}, reply: `{"items":[]}`},
		{name: "item get", args: []string{"item", "get", "i1"}, method: "GET", path: "/api/households/shopping/items/i1", reply: `{"id":"i1"}`},
		{name: "item create", args: []string{"item", "create", "--list-id", "l1", "--note", "Milk", "--quantity", "2",
			"--food-id", "f1", "--unit-id", "u1", "--label-id", "lb1", "--checked"},
			method: "POST", path: "/api/households/shopping/items",
			body: map[string]any{"shoppingListId": "l1", "note": "Milk", "quantity": 2, "foodId": "f1", "unitId": "u1",
				"labelId": "lb1", "checked": true},
			reply: `{"createdItems":[{"id":"i1"}]}`},
		{name: "item create-many", args: []string{"item", "create-many", "--data", `[{"shoppingListId":"l1","note":"Eggs"}]`},
			method: "POST", path: "/api/households/shopping/items/create-bulk",
			body: []any{map[string]any{"shoppingListId": "l1", "note": "Eggs"}}, reply: `{"createdItems":[]}`},
		{name: "item update-many", args: []string{"item", "update-many", "--data", `[{"id":"i1","shoppingListId":"l1","checked":true}]`},
			method: "PUT", path: "/api/households/shopping/items",
			body: []any{map[string]any{"id": "i1", "shoppingListId": "l1", "checked": true}}, reply: `{"updatedItems":[]}`},
		{name: "item delete", args: []string{"item", "delete", "i1"}, method: "DELETE", path: "/api/households/shopping/items/i1",
			reply: `{"message":"ok","error":false}`},
		{name: "item delete-many", args: []string{"item", "delete-many", "--id", "i1", "--id", "i2", "--yes"},
			method: "DELETE", path: "/api/households/shopping/items",
			query: map[string][]string{"ids": {"i1", "i2"}}, reply: `{"message":"ok","error":false}`},
	})
}

func TestItemUpdateChecked(t *testing.T) {
	current := `{"id":"i1","shoppingListId":"l1","note":"Milk","quantity":1,"checked":false,"food":{"name":"milk"}}`
	cases := []struct {
		flag    string
		checked any
	}{{"--checked", true}, {"--no-checked", false}}
	for _, c := range cases {
		t.Run(c.flag, func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", "/api/households/shopping/items/i1").Reply(200, current)
			srv.Expect("PUT", "/api/households/shopping/items/i1").
				JSONBody(map[string]any{"id": "i1", "shoppingListId": "l1", "note": "Milk", "quantity": 1, "checked": c.checked,
					"food": map[string]any{"name": "milk"}}).
				Reply(200, `{"updatedItems":[{"id":"i1"}]}`)
			if _, errOut, code := testutil.Run(t, shopping(), srv, "item", "update", "i1", c.flag); code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
		})
	}

	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/shopping/items/i1").Reply(200, current)
	srv.Expect("PUT", "/api/households/shopping/items/i1").
		JSONBody(map[string]any{"id": "i1", "shoppingListId": "l1", "note": "Oat milk", "quantity": 1, "checked": false,
			"food": map[string]any{"name": "milk"}}).
		Reply(200, `{"updatedItems":[]}`)
	if _, errOut, code := testutil.Run(t, shopping(), srv, "item", "update", "i1", "--note", "Oat milk"); code != 0 {
		t.Fatalf("checked untouched: exit %d: %s", code, errOut)
	}
}

func TestListUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/shopping/lists/l1").Reply(200, `{"id":"l1","name":"Old","groupId":"g","userId":"u","listItems":[]}`)
	srv.Expect("PUT", "/api/households/shopping/lists/l1").
		JSONBody(`{"id":"l1","name":"New","groupId":"g","userId":"u","listItems":[]}`).Reply(200, `{"id":"l1","name":"New"}`)
	if _, errOut, code := testutil.Run(t, shopping(), srv, "update", "l1", "--name", "New"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestItemDeleteManyNeedsYes(t *testing.T) {
	srv := testutil.Server(t)
	_, errOut, code := testutil.Run(t, shopping(), srv, "item", "delete-many", "--id", "i1")
	if kind, _ := testutil.ErrorKind(t, errOut); code != 2 || kind != "usage" {
		t.Errorf("exit %d kind %s", code, kind)
	}
}

func TestBulkNeedArray(t *testing.T) {
	srv := testutil.Server(t)
	for _, args := range [][]string{
		{"item", "create-many"},
		{"item", "update-many", "--data", `{"id":"i1"}`},
		{"label-settings", "l1"},
		{"add-recipes", "l1"},
		{"add-recipes", "l1", "--recipe-id", "r1", "--data", "[]"},
	} {
		if _, errOut, code := testutil.Run(t, shopping(), srv, args...); code != 2 {
			t.Errorf("%v: exit %d %s", args, code, errOut)
		}
	}
}

func TestListTables(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/shopping/lists").
		Reply(200, `{"total":1,"total_pages":1,"items":[{"id":"l1","name":"Groceries","createdAt":"2026-01-01","updatedAt":"2026-01-02"}]}`)
	out, errOut, code := testutil.Run(t, shopping(), srv, "list", "--output", "table")
	if code != 0 || !strings.Contains(out, "Groceries") || !strings.Contains(out, "NAME") {
		t.Errorf("exit %d: %s\n%s", code, errOut, out)
	}

	srv.Expect("GET", "/api/households/shopping/items").
		Reply(200, `{"items":[{"id":"i1","checked":true,"quantity":2,"unit":{"name":"liter"},"food":{"name":"milk"},"note":"","shoppingListId":"l1"}]}`)
	out, errOut, code = testutil.Run(t, shopping(), srv, "item", "list", "-o", "table")
	if code != 0 || !strings.Contains(out, "liter") || !strings.Contains(out, "milk") || !strings.Contains(out, "FOOD_NAME") {
		t.Errorf("exit %d: %s\n%s", code, errOut, out)
	}
}

func TestItemListAll(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/shopping/items").Query("page", "1").Query("perPage", "50").
		Reply(200, `{"total":1,"total_pages":1,"items":[{"id":"i1"}]}`)
	out, errOut, code := testutil.Run(t, shopping(), srv, "item", "list", "--all", "--per-page", "50")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	testutil.AssertJSON(t, out, `{"total":1,"items":[{"id":"i1"}]}`)
}

func TestListErrors(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/households/shopping/lists/nope").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, shopping(), srv, "get", "nope")
	if kind, status := testutil.ErrorKind(t, errOut); code != 5 || kind != "not_found" || status != 404 {
		t.Errorf("404: exit %d kind %s status %d", code, kind, status)
	}

	srv.Expect("POST", "/api/households/shopping/items").Reply(422, `{"detail":[{"loc":["body","shoppingListId"],"msg":"Field required"}]}`)
	_, errOut, code = testutil.Run(t, shopping(), srv, "item", "create", "--note", "Milk")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("422: exit %d kind %s status %d", code, kind, status)
	}
}
