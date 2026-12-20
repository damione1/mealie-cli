package groupai_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/groupai"
	"github.com/damione1/mealie-cli/internal/testutil"
)

const providerID = "0b9a1f0e-5a8c-4c39-9b0e-2d3f6c7e8a91"

func run(t *testing.T, srv *testutil.MockServer, args ...string) string {
	t.Helper()
	out, errOut, code := testutil.Run(t, &groupai.Cmd{}, srv, args...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	return out
}

func TestSettingsGet(t *testing.T) {
	srv := testutil.Server(t)
	reply := `{"defaultProviderId":null,"providers":[],"aiEnabled":false}`
	srv.Expect("GET", "/api/groups/ai-providers/settings").ExactQuery().Reply(200, reply)
	testutil.AssertJSON(t, run(t, srv, "settings", "get"), reply)
}

func TestSettingsUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/groups/ai-providers/settings").
		Reply(200, `{"defaultProviderId":"a","audioProviderId":"b","imageProviderId":null,"enrichNonAiImports":false}`)
	srv.Expect("PUT", "/api/groups/ai-providers/settings").
		JSONBody(`{"defaultProviderId":"`+providerID+`","audioProviderId":null,"imageProviderId":null,"enrichNonAiImports":true}`).
		Reply(200, `{"ok":1}`)
	out := run(t, srv, "settings", "update", "--default-provider-id", providerID, "--audio-provider-id", "", "--enrich-non-ai-imports")
	testutil.AssertJSON(t, out, `{"ok":1}`)
}

func TestSettingsUpdateReplace(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/groups/ai-providers/settings").
		JSONBody(`{"defaultProviderId":null,"audioProviderId":null,"imageProviderId":null}`).Reply(200, `{}`)
	run(t, srv, "settings", "update", "--replace", "--data", `{"defaultProviderId":null,"audioProviderId":null,"imageProviderId":null}`)
}

func TestProviderGet(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/groups/ai-providers/providers/"+providerID).Reply(200, `{"id":"`+providerID+`","name":"local"}`)
	testutil.AssertJSON(t, run(t, srv, "provider", "get", providerID), `{"id":"`+providerID+`","name":"local"}`)
}

func TestProviderCreate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/groups/ai-providers/providers").
		JSONBody(map[string]any{
			"name": "local", "model": "llama3", "baseUrl": "https://llm.example.com/v1", "timeout": 60,
			"apiKey": "sk-test", "requestHeaders": map[string]any{"X-Org": "a=b"}, "requestParams": map[string]any{"seed": "1"},
		}).
		Reply(200, `{"id":"`+providerID+`"}`)
	r := testutil.RunWith(t, &groupai.Cmd{}, testutil.Options{Server: srv, Stdin: "sk-test\n"},
		"provider", "create", "--name", "local", "--model", "llama3", "--base-url", "https://llm.example.com/v1",
		"--request-timeout", "60", "--header", "X-Org=a=b", "--param", "seed=1", "--key-stdin")
	if r.Exit != 0 {
		t.Fatalf("exit %d: %s", r.Exit, r.Stderr)
	}
	testutil.AssertJSON(t, r.Stdout, `{"id":"`+providerID+`"}`)
}

func TestProviderCreateStdinConflict(t *testing.T) {
	r := testutil.RunWith(t, &groupai.Cmd{}, testutil.Options{Server: testutil.Server(t)},
		"provider", "create", "--data", "-", "--key-stdin")
	if r.Exit != 2 {
		t.Errorf("exit %d: %s", r.Exit, r.Stderr)
	}
}

func TestProviderUpdateMerges(t *testing.T) {
	srv := testutil.Server(t)
	path := "/api/groups/ai-providers/providers/" + providerID
	srv.Expect("GET", path).Reply(200, `{"id":"`+providerID+`","name":"local","baseUrl":null,"model":"a","timeout":300,"requestHeaders":{"X-A":"1"},"requestParams":{}}`)
	srv.Expect("PUT", path).
		JSONBody(`{"id":"`+providerID+`","name":"local","baseUrl":null,"model":"b","timeout":300,"requestHeaders":{"X-A":"1","X-B":"2"},"requestParams":{}}`).
		Reply(200, `{"model":"b"}`)
	testutil.AssertJSON(t, run(t, srv, "provider", "update", providerID, "--model", "b", "--header", "X-B=2"), `{"model":"b"}`)
}

func TestProviderDelete(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("DELETE", "/api/groups/ai-providers/providers/"+providerID).Reply(200, `{"id":"`+providerID+`"}`)
	testutil.AssertJSON(t, run(t, srv, "provider", "delete", providerID), `{"id":"`+providerID+`"}`)
}

func TestProviderTestUnsaved(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/groups/ai-providers/providers/test").
		JSONBody(`{"name":"tmp","model":"m"}`).Reply(200, `{"success":true}`)
	testutil.AssertJSON(t, run(t, srv, "provider", "test", "--name", "tmp", "--model", "m"), `{"success":true}`)
}

func TestProviderTestSaved(t *testing.T) {
	srv := testutil.Server(t)
	path := "/api/groups/ai-providers/providers/" + providerID + "/test"
	e := srv.Expect("POST", path).Reply(200, `{"success":true}`)
	testutil.AssertJSON(t, run(t, srv, "provider", "test", providerID), `{"success":true}`)
	if body := e.Request().Body; len(body) != 0 {
		t.Errorf("saved test without overrides sent a body: %q", body)
	}

	srv.Expect("POST", path).JSONBody(`{"model":"other"}`).Reply(200, `{"success":false}`)
	testutil.AssertJSON(t, run(t, srv, "provider", "test", providerID, "--model", "other"), `{"success":false}`)
}

func TestProviderTestErrorOperation(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/groups/ai-providers/providers/"+providerID+"/test").Reply(404, `{"detail":"not found"}`)
	_, errOut, code := testutil.Run(t, &groupai.Cmd{}, srv, "provider", "test", providerID)
	if code != 5 {
		t.Fatalf("exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found","detail":{"detail":"not found"},
		"operation":"test_saved_ai_provider_api_groups_ai_providers_providers__provider_id__test_post"}}`)
}

func TestPromptList(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/groups/ai-providers/prompts").Reply(200, `{"globalInstructions":null,"prompts":[]}`)
	testutil.AssertJSON(t, run(t, srv, "prompt", "list"), `{"globalInstructions":null,"prompts":[]}`)
}

func TestPromptUpdate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/groups/ai-providers/prompts/recipe-parse").
		JSONBody(`{"mode":"append","content":"Use metric units."}`).Reply(200, `{"prompts":[]}`)
	run(t, srv, "prompt", "update", "recipe-parse", "--mode", "append", "--content", "Use metric units.")

	file := filepath.Join(t.TempDir(), "prompt.txt")
	if err := os.WriteFile(file, []byte("Line one\nLine two\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv.Expect("PUT", "/api/groups/ai-providers/prompts/recipe-parse").
		JSONBody(`{"mode":"override","content":"Line one\nLine two\n"}`).Reply(200, `{"prompts":[]}`)
	run(t, srv, "prompt", "update", "recipe-parse", "--mode", "override", "--content-file", file)
}

func TestPromptUpdateInvalid(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/groups/ai-providers/prompts/recipe-parse").
		JSONBody(`{"mode":"bogus","content":"x"}`).
		Reply(422, `{"detail":[{"loc":["body","mode"],"msg":"Input should be 'append' or 'override'"}]}`)
	_, errOut, code := testutil.Run(t, &groupai.Cmd{}, srv, "prompt", "update", "recipe-parse", "--mode", "bogus", "--content", "x")
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("exit %d kind %s status %d", code, kind, status)
	}
}

func TestPromptDelete(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("DELETE", "/api/groups/ai-providers/prompts/recipe-parse").Reply(200, `{"prompts":[]}`)
	run(t, srv, "prompt", "delete", "recipe-parse")
}

func TestRequiresAPIKey(t *testing.T) {
	r := testutil.RunWith(t, &groupai.Cmd{}, testutil.Options{Server: testutil.Server(t), Env: map[string]string{"MEALIE_API_KEY": ""}},
		"prompt", "list")
	if r.Exit != 3 {
		t.Errorf("exit %d: %s", r.Exit, r.Stderr)
	}
}
