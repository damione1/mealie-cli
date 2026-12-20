// Package account implements "mealie auth", "mealie account" and "mealie user": authentication, the
// authenticated user and other users by id.
package account

import (
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// AuthCmd is the "mealie auth" command group.
type AuthCmd struct {
	Login        LoginCmd        `cmd:"" help:"Exchange a username and password for a token (printed, never saved)."`
	Refresh      RefreshCmd      `cmd:"" help:"Refresh the current token."`
	Logout       LogoutCmd       `cmd:"" help:"Log out (clears the session cookie)."`
	ReverseProxy ReverseProxyCmd `cmd:"" name:"reverse-proxy" help:"Reverse proxy login (browser flow, redirects are not followed)."`
	OAuth        OAuthCmd        `cmd:"" name:"oauth" help:"OpenID Connect endpoints."`
}

// LoginCmd is "mealie auth login --username USER --password-stdin".
type LoginCmd struct {
	Username      string `name:"username" required:"" help:"Username or email."`
	PasswordStdin bool   `name:"password-stdin" help:"Read the password from stdin."`
	RememberMe    bool   `name:"remember-me" help:"Ask for a long lived token."`
}

func (c *LoginCmd) OperationIDs() []string { return []string{"get_token_api_auth_token_post"} }

func (c *LoginCmd) Run(env *cmdutil.Env) error {
	password, err := secret(env, c.PasswordStdin, "--password-stdin", "Password: ")
	if err != nil {
		return err
	}
	ct, body := cmdutil.Form(url.Values{
		"username":    {c.Username},
		"password":    {password},
		"remember_me": {strconv.FormatBool(c.RememberMe)},
	})
	return env.Print(env.Client().GetTokenApiAuthTokenPostWithBody(env.Ctx, ct, body))
}

// RefreshCmd is "mealie auth refresh".
type RefreshCmd struct{}

func (c *RefreshCmd) OperationIDs() []string { return []string{"refresh_token_api_auth_refresh_post"} }

func (c *RefreshCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().RefreshTokenApiAuthRefreshPost(env.Ctx))
}

// LogoutCmd is "mealie auth logout".
type LogoutCmd struct{}

func (c *LogoutCmd) OperationIDs() []string { return []string{"logout_api_auth_logout_post"} }

func (c *LogoutCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().LogoutApiAuthLogoutPost(env.Ctx, nil))
}

// ReverseProxyCmd is "mealie auth reverse-proxy".
type ReverseProxyCmd struct{}

func (c *ReverseProxyCmd) OperationIDs() []string {
	return []string{"reverse_proxy_login_api_auth_reverse_proxy_get"}
}

func (c *ReverseProxyCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.NoRedirectClient().ReverseProxyLoginApiAuthReverseProxyGet(env.Ctx))
}

// OAuthCmd is "mealie auth oauth".
type OAuthCmd struct {
	Login        OAuthLoginCmd        `cmd:"" help:"Start the OIDC login (prints the redirect)."`
	Callback     OAuthCallbackCmd     `cmd:"" help:"OIDC callback (prints the redirect)."`
	NativeConfig OAuthNativeConfigCmd `cmd:"" name:"native-config" help:"OIDC configuration for native clients."`
	NativeToken  OAuthNativeTokenCmd  `cmd:"" name:"native-token" help:"Exchange a native client authorization code for a token."`
}

// OAuthLoginCmd is "mealie auth oauth login".
type OAuthLoginCmd struct{}

func (c *OAuthLoginCmd) OperationIDs() []string { return []string{"oauth_login_api_auth_oauth_get"} }

func (c *OAuthLoginCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.NoRedirectClient().OauthLoginApiAuthOauthGet(env.Ctx))
}

// OAuthCallbackCmd is "mealie auth oauth callback".
type OAuthCallbackCmd struct{}

func (c *OAuthCallbackCmd) OperationIDs() []string {
	return []string{"oauth_callback_api_auth_oauth_callback_get"}
}

func (c *OAuthCallbackCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.NoRedirectClient().OauthCallbackApiAuthOauthCallbackGet(env.Ctx))
}

// OAuthNativeConfigCmd is "mealie auth oauth native-config".
type OAuthNativeConfigCmd struct{}

func (c *OAuthNativeConfigCmd) OperationIDs() []string {
	return []string{"oauth_native_config_api_auth_oauth_native_config_get"}
}

func (c *OAuthNativeConfigCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().OauthNativeConfigApiAuthOauthNativeConfigGet(env.Ctx))
}

// OAuthNativeTokenCmd is "mealie auth oauth native-token".
type OAuthNativeTokenCmd struct {
	cmdutil.DataFlags
	Code         *string `name:"code" help:"Authorization code."`
	CodeVerifier *string `name:"code-verifier" help:"PKCE code verifier."`
	RedirectURI  *string `name:"redirect-uri" help:"Redirect URI used for the authorization request."`
	Nonce        *string `name:"nonce" help:"Nonce used for the authorization request."`
}

func (c *OAuthNativeTokenCmd) OperationIDs() []string {
	return []string{"oauth_native_token_api_auth_oauth_native_token_post"}
}

func (c *OAuthNativeTokenCmd) Run(env *cmdutil.Env) error {
	body, err := c.Body(env, cmdutil.Fields{
		"code": c.Code, "code_verifier": c.CodeVerifier, "redirect_uri": c.RedirectURI, "nonce": c.Nonce,
	})
	if err != nil {
		return err
	}
	return env.Print(env.Client().OauthNativeTokenApiAuthOauthNativeTokenPostWithBody(env.Ctx, cmdutil.JSON, cmdutil.Reader(body)))
}

// secret reads a password from stdin when fromStdin is set, or prompts without echo when stdin is a terminal.
func secret(env *cmdutil.Env, fromStdin bool, flag, prompt string) (string, error) {
	if fromStdin {
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return "", cmdutil.Internalf("reading stdin: %v", err)
		}
		return strings.TrimRight(string(b), "\r\n"), nil
	}
	if env.StdinIsTerminal && env.ReadSecret != nil {
		s, err := env.ReadSecret(prompt)
		if err != nil {
			return "", cmdutil.Internalf("reading password: %v", err)
		}
		return s, nil
	}
	return "", cmdutil.Usagef("missing password: pass %s and write it to stdin", flag)
}

// secretLines reads n lines from stdin when fromStdin is set (the last line may lack a newline), or prompts for
// each one when stdin is a terminal.
func secretLines(env *cmdutil.Env, fromStdin bool, flag string, prompts ...string) ([]string, error) {
	if fromStdin {
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return nil, cmdutil.Internalf("reading stdin: %v", err)
		}
		lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n")
		if len(lines) != len(prompts) {
			return nil, cmdutil.Usagef("%s expects %d lines on stdin, got %d", flag, len(prompts), len(lines))
		}
		return lines, nil
	}
	if env.StdinIsTerminal && env.ReadSecret != nil {
		out := make([]string, len(prompts))
		for i, p := range prompts {
			s, err := env.ReadSecret(p)
			if err != nil {
				return nil, cmdutil.Internalf("reading password: %v", err)
			}
			out[i] = s
		}
		return out, nil
	}
	return nil, cmdutil.Usagef("missing passwords: pass %s and write them to stdin, one per line", flag)
}
