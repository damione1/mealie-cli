package account_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damione1/mealie-cli/internal/commands/account"
	"github.com/damione1/mealie-cli/internal/testutil"
)

const (
	userID   = "5f2b6c1e-3d4a-4b8e-9c7f-1a2b3c4d5e6f"
	recipeID = "8e7d6c5b-4a39-4281-9f0e-1d2c3b4a5968"
)

func ok(t *testing.T, code int, errOut string) {
	t.Helper()
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}

func TestAuthLogin(t *testing.T) {
	srv := testutil.Server(t)
	e := srv.Expect("POST", "/api/auth/token").AnyAuth().
		Header("Content-Type", "application/x-www-form-urlencoded").
		Reply(200, `{"access_token":"jwt","token_type":"bearer"}`)
	r := testutil.RunWith(t, &account.AuthCmd{}, testutil.Options{Server: srv, Stdin: "s3cret pass\n"},
		"login", "--username", "chef", "--password-stdin", "--remember-me")
	ok(t, r.Exit, r.Stderr)
	testutil.AssertJSON(t, r.Stdout, `{"access_token":"jwt","token_type":"bearer"}`)
	form := e.Request().Form
	if form.Get("username") != "chef" || form.Get("password") != "s3cret pass" || form.Get("remember_me") != "true" {
		t.Errorf("form %v", form)
	}
}

func TestAuthLoginWithoutAPIKey(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/auth/token").AnyAuth().Header("Authorization", "").Reply(200, `{"access_token":"jwt"}`)
	r := testutil.RunWith(t, &account.AuthCmd{}, testutil.Options{Server: srv, Stdin: "pw", Env: map[string]string{"MEALIE_API_KEY": ""}},
		"login", "--username", "chef", "--password-stdin")
	ok(t, r.Exit, r.Stderr)
	testutil.AssertJSON(t, r.Stdout, `{"access_token":"jwt"}`)
}

func TestAuthLoginNeedsPasswordStdin(t *testing.T) {
	r := testutil.RunWith(t, &account.AuthCmd{}, testutil.Options{Server: testutil.Server(t)}, "login", "--username", "chef")
	if kind, _ := testutil.ErrorKind(t, r.Stderr); r.Exit != 2 || kind != "usage" {
		t.Errorf("exit %d: %s", r.Exit, r.Stderr)
	}
}

func TestAuthLoginPrompt(t *testing.T) {
	srv := testutil.Server(t)
	e := srv.Expect("POST", "/api/auth/token").Reply(200, `{"access_token":"jwt"}`)
	r := testutil.RunWith(t, &account.AuthCmd{}, testutil.Options{Server: srv, StdinTTY: true, Secrets: []string{"typed"}},
		"login", "--username", "chef")
	ok(t, r.Exit, r.Stderr)
	if got := e.Request().Form.Get("password"); got != "typed" {
		t.Errorf("password %q", got)
	}
}

func TestAuthLoginRejected(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/auth/token").Reply(401, `{"detail":"Unauthorized"}`)
	r := testutil.RunWith(t, &account.AuthCmd{}, testutil.Options{Server: srv, Stdin: "bad"},
		"login", "--username", "chef", "--password-stdin")
	if kind, status := testutil.ErrorKind(t, r.Stderr); r.Exit != 4 || kind != "auth" || status != 401 {
		t.Errorf("exit %d kind %s status %d", r.Exit, kind, status)
	}
}

func TestAuthRefreshLogout(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/auth/refresh").Reply(200, `{"access_token":"new"}`)
	out, errOut, code := testutil.Run(t, &account.AuthCmd{}, srv, "refresh")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"access_token":"new"}`)

	srv.Expect("POST", "/api/auth/logout").Reply(200, `{"message":"Logged out"}`)
	out, errOut, code = testutil.Run(t, &account.AuthCmd{}, srv, "logout")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"message":"Logged out"}`)
}

func TestAuthRedirectsNotFollowed(t *testing.T) {
	cases := []struct {
		path string
		args []string
	}{
		{"/api/auth/oauth", []string{"oauth", "login"}},
		{"/api/auth/oauth/callback", []string{"oauth", "callback"}},
		{"/api/auth/reverse-proxy", []string{"reverse-proxy"}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", tc.path).ReplyHeader("Location", "https://idp.example.com/authorize?x=1").Reply(302, nil)
			out, errOut, code := testutil.Run(t, &account.AuthCmd{}, srv, tc.args...)
			ok(t, code, errOut)
			testutil.AssertJSON(t, out, `{"status":302,"location":"https://idp.example.com/authorize?x=1"}`)
		})
	}
}

func TestAuthOAuthNative(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/auth/oauth/native/config").Reply(200, `{"clientId":"mealie"}`)
	out, errOut, code := testutil.Run(t, &account.AuthCmd{}, srv, "oauth", "native-config")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"clientId":"mealie"}`)

	srv.Expect("POST", "/api/auth/oauth/native/token").
		JSONBody(`{"code":"abc","code_verifier":"ver","redirect_uri":"app://cb"}`).Reply(200, `{"access_token":"jwt"}`)
	out, errOut, code = testutil.Run(t, &account.AuthCmd{}, srv, "oauth", "native-token",
		"--code", "abc", "--code-verifier", "ver", "--redirect-uri", "app://cb")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"access_token":"jwt"}`)
}

func TestAccountReads(t *testing.T) {
	cases := []struct {
		path string
		args []string
	}{
		{"/api/users/self", []string{"show"}},
		{"/api/users/self/favorites", []string{"favorites"}},
		{"/api/users/self/ratings", []string{"ratings"}},
		{"/api/users/self/ratings/" + recipeID, []string{"rating", recipeID}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			srv := testutil.Server(t)
			srv.Expect("GET", tc.path).ExactQuery().Reply(200, `{"ok":"`+tc.args[0]+`"}`)
			out, errOut, code := testutil.Run(t, &account.AccountCmd{}, srv, tc.args...)
			ok(t, code, errOut)
			testutil.AssertJSON(t, out, `{"ok":"`+tc.args[0]+`"}`)
		})
	}
}

func TestAccountShowTable(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/users/self").Reply(200, `{"id":"`+userID+`","username":"chef","fullName":"Chef","email":"chef@example.com","admin":false}`)
	out, errOut, code := testutil.Run(t, &account.AccountCmd{}, srv, "show", "--output", "table")
	ok(t, code, errOut)
	if !strings.Contains(out, "chef@example.com") || !strings.Contains(strings.ToLower(out), "username") {
		t.Errorf("table output %q", out)
	}
}

func TestAccountRegister(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/users/register").AnyAuth().
		JSONBody(`{"email":"new@example.com","username":"new","fullName":"New User","groupToken":"tok",
			"password":"pw123456","passwordConfirm":"pw123456","seedData":true}`).
		Reply(201, `{"id":"`+userID+`"}`)
	r := testutil.RunWith(t, &account.AccountCmd{}, testutil.Options{Server: srv, Stdin: "pw123456\n"},
		"register", "--email", "new@example.com", "--username", "new", "--full-name", "New User",
		"--group-token", "tok", "--seed-data", "--password-stdin")
	ok(t, r.Exit, r.Stderr)
	testutil.AssertJSON(t, r.Stdout, `{"id":"`+userID+`"}`)
}

func TestAccountRegisterInvalid(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/users/register").
		JSONBody(`{"email":"x"}`).
		Reply(422, `{"detail":[{"loc":["body","username"],"msg":"Field required"}]}`)
	_, errOut, code := testutil.Run(t, &account.AccountCmd{}, srv, "register", "--data", `{"email":"x"}`)
	if kind, status := testutil.ErrorKind(t, errOut); code != 6 || kind != "invalid" || status != 422 {
		t.Errorf("exit %d kind %s status %d", code, kind, status)
	}
}

func TestPasswordUpdate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/users/password").
		JSONBody(`{"currentPassword":"old pass","newPassword":"new pass 123"}`).Reply(200, nil)
	r := testutil.RunWith(t, &account.AccountCmd{}, testutil.Options{Server: srv, Stdin: "old pass\nnew pass 123\n"},
		"password", "update", "--password-stdin")
	ok(t, r.Exit, r.Stderr)
	testutil.AssertJSON(t, r.Stdout, `{"ok":true,"status":200}`)

	r = testutil.RunWith(t, &account.AccountCmd{}, testutil.Options{Server: srv, Stdin: "only one line\n"},
		"password", "update", "--password-stdin")
	if r.Exit != 2 {
		t.Errorf("one line: exit %d", r.Exit)
	}
	r = testutil.RunWith(t, &account.AccountCmd{}, testutil.Options{Server: srv}, "password", "update")
	if r.Exit != 2 {
		t.Errorf("no input: exit %d", r.Exit)
	}
}

func TestPasswordForgotReset(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/users/forgot-password").JSONBody(`{"email":"chef@example.com"}`).Reply(200, nil)
	out, errOut, code := testutil.Run(t, &account.AccountCmd{}, srv, "password", "forgot", "--email", "chef@example.com")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"ok":true,"status":200}`)

	srv.Expect("POST", "/api/users/reset-password").
		JSONBody(`{"token":"t0k","email":"chef@example.com","password":"brand new","passwordConfirm":"brand new"}`).
		Reply(200, nil)
	r := testutil.RunWith(t, &account.AccountCmd{}, testutil.Options{Server: srv, Stdin: "brand new"},
		"password", "reset", "--token", "t0k", "--email", "chef@example.com", "--password-stdin")
	ok(t, r.Exit, r.Stderr)
}

func TestTokenCreateDelete(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("POST", "/api/users/api-tokens").JSONBody(`{"name":"agent"}`).
		Reply(201, `{"id":7,"name":"agent","token":"long-lived","createdAt":null}`)
	out, errOut, code := testutil.Run(t, &account.AccountCmd{}, srv, "token", "create", "agent")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"id":7,"name":"agent","token":"long-lived","createdAt":null}`)
	if !strings.Contains(errOut, "mealie setup --api-key-stdin") {
		t.Errorf("missing setup hint: %q", errOut)
	}

	srv.Expect("DELETE", "/api/users/api-tokens/7").Reply(200, `{"tokenDelete":"agent"}`)
	out, errOut, code = testutil.Run(t, &account.AccountCmd{}, srv, "token", "delete", "7")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"tokenDelete":"agent"}`)
}

func TestTokenDeleteNotFound(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("DELETE", "/api/users/api-tokens/9").Reply(404, `{"detail":"Not found"}`)
	_, errOut, code := testutil.Run(t, &account.AccountCmd{}, srv, "token", "delete", "9")
	if code != 5 {
		t.Fatalf("exit %d", code)
	}
	testutil.AssertJSON(t, errOut, `{"error":{"status":404,"kind":"not_found","message":"Not Found","detail":{"detail":"Not found"},
		"operation":"delete_api_token_api_users_api_tokens__token_id__delete"}}`)
}

func TestUserUpdate(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("PUT", "/api/users/"+userID).
		JSONBody(`{"email":"chef@example.com","fullName":"Head Chef","canOrganize":true,"admin":false}`).Reply(200, nil)
	out, errOut, code := testutil.Run(t, &account.UserCmd{}, srv, "update", userID,
		"--data", `{"email":"chef@example.com","admin":true}`, "--full-name", "Head Chef", "--can-organize", "--admin=false")
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"ok":true,"status":200}`)
}

func TestUserImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "me.png")
	if err := os.WriteFile(path, []byte("png-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := testutil.Server(t)
	e := srv.Expect("POST", "/api/users/"+userID+"/image").Reply(200, nil)
	out, errOut, code := testutil.Run(t, &account.UserCmd{}, srv, "image", userID, path)
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"ok":true,"status":200}`)
	f, found := e.Request().Files["profile"]
	if !found || f.Filename != "me.png" || string(f.Content) != "png-bytes" {
		t.Errorf("profile part %+v (found %v)", f, found)
	}
}

func TestUserFavorites(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/users/"+userID+"/favorites").Reply(200, `{"ratings":[]}`)
	srv.Expect("POST", "/api/users/"+userID+"/favorites/pasta").Reply(200, nil)
	srv.Expect("DELETE", "/api/users/"+userID+"/favorites/pasta").Reply(200, nil)
	for _, args := range [][]string{
		{"favorite", "list", userID},
		{"favorite", "add", userID, "pasta"},
		{"favorite", "remove", userID, "pasta"},
	} {
		_, errOut, code := testutil.Run(t, &account.UserCmd{}, srv, args...)
		ok(t, code, errOut)
	}
}

func TestUserRatings(t *testing.T) {
	srv := testutil.Server(t)
	srv.Expect("GET", "/api/users/"+userID+"/ratings").Reply(200, `{"ratings":[{"rating":4}]}`)
	out, errOut, code := testutil.Run(t, &account.UserCmd{}, srv, "rating", "list", userID)
	ok(t, code, errOut)
	testutil.AssertJSON(t, out, `{"ratings":[{"rating":4}]}`)

	srv.Expect("POST", "/api/users/"+userID+"/ratings/pasta").JSONBody(`{"rating":4.5,"isFavorite":false}`).Reply(200, nil)
	_, errOut, code = testutil.Run(t, &account.UserCmd{}, srv, "rating", "set", userID, "pasta", "--rating", "4.5", "--no-favorite")
	ok(t, code, errOut)
}
