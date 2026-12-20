// Package setup implements "mealie setup" and "mealie config": the local configuration commands.
package setup

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/config"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// SetupCmd is "mealie setup". The URL and key come from the global --url and --api-key flags, --api-key-stdin,
// the environment or a .env file; missing values are prompted for only when stdin is a terminal.
type SetupCmd struct {
	APIKeyStdin bool `name:"api-key-stdin" help:"Read the API key from stdin."`
	NoVerify    bool `name:"no-verify" help:"Save without contacting the server."`
}

func (c *SetupCmd) Local() {}

type userSummary struct {
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
}

type result struct {
	ConfigPath    string       `json:"config_path"`
	URL           string       `json:"url"`
	User          *userSummary `json:"user,omitempty"`
	ServerVersion string       `json:"server_version,omitempty"`
}

func (c *SetupCmd) Run(env *cmdutil.Env) error {
	s, err := env.Settings()
	if err != nil {
		return err
	}
	current, err := config.Load(s.ConfigPath, nil)
	if err != nil {
		return cmdutil.Configf("%v", err)
	}

	url := ""
	if s.URLSource != config.SourceFile {
		url = s.URL
	}
	key := ""
	if c.APIKeyStdin {
		if env.Globals.APIKey != "" {
			return cmdutil.Usagef("use either --api-key or --api-key-stdin, not both")
		}
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return cmdutil.Internalf("reading stdin: %v", err)
		}
		key = strings.TrimSpace(string(b))
		if key == "" {
			return cmdutil.Usagef("--api-key-stdin: stdin is empty")
		}
	} else if s.APIKeySource != config.SourceFile {
		key = s.APIKey
	}

	interactive := env.StdinIsTerminal && !c.APIKeyStdin
	if url == "" {
		if !interactive {
			return cmdutil.Usagef("missing --url (or MEALIE_URL)")
		}
		if url, err = promptLine(env, "Mealie URL", current.URL); err != nil {
			return err
		}
		if url == "" {
			return cmdutil.Usagef("missing --url (or MEALIE_URL)")
		}
	}
	if url, err = config.NormalizeURL(url); err != nil {
		return cmdutil.Usagef("%v", err)
	}
	if key == "" {
		if !interactive {
			return cmdutil.Usagef("missing --api-key or --api-key-stdin (or MEALIE_API_KEY)")
		}
		prompt := "API key: "
		if current.APIKey != "" {
			prompt = "API key (empty keeps the current one): "
		}
		if key, err = env.ReadSecret(prompt); err != nil {
			return cmdutil.Internalf("reading API key: %v", err)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			key = current.APIKey
		}
		if key == "" {
			return cmdutil.Usagef("missing --api-key or --api-key-stdin (or MEALIE_API_KEY)")
		}
	}

	out := result{ConfigPath: s.ConfigPath, URL: url}
	if !c.NoVerify {
		if err := verify(env, url, key, &out); err != nil {
			return err
		}
	}
	if err := config.Save(s.ConfigPath, config.File{URL: url, APIKey: key}); err != nil {
		return cmdutil.Configf("%v", err)
	}
	return env.PrintJSON(out)
}

func verify(env *cmdutil.Env, url, key string, out *result) error {
	client := env.NewClient(url, key, false)
	env.SetOperation("get_app_info_api_app_about_get")
	body, err := cmdutil.ReadJSON(client.GetAppInfoApiAppAboutGet(env.Ctx))
	if err != nil {
		return err
	}
	var about struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(body, &about); err != nil {
		return cmdutil.Internalf("%s does not look like a Mealie server: %v", url, err)
	}
	out.ServerVersion = about.Version
	if about.Version != mealie.SpecVersion {
		fmt.Fprintf(env.Stderr, "warning: server version %s differs from the API version this CLI was built for (%s)\n",
			about.Version, mealie.SpecVersion)
	}

	env.SetOperation("get_logged_in_user_api_users_self_get")
	body, err = cmdutil.ReadJSON(client.GetLoggedInUserApiUsersSelfGet(env.Ctx, nil))
	if err != nil {
		return err
	}
	var user userSummary
	if err := json.Unmarshal(body, &user); err != nil {
		return cmdutil.Internalf("decoding user: %v", err)
	}
	out.User = &user
	env.SetOperation("")
	return nil
}

func promptLine(env *cmdutil.Env, label, def string) (string, error) {
	if def != "" {
		fmt.Fprintf(env.Stderr, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(env.Stderr, "%s: ", label)
	}
	line, err := bufio.NewReader(env.Stdin).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", cmdutil.Internalf("reading %s: %v", label, err)
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def, nil
	}
	return line, nil
}
