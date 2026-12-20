package setup

import (
	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/config"
)

// ConfigCmd is the "mealie config" group.
type ConfigCmd struct {
	Show ShowCmd `cmd:"" help:"Print the effective configuration and the source of each value."`
	Path PathCmd `cmd:"" help:"Print the config file path."`
}

// ShowCmd is "mealie config show".
type ShowCmd struct{}

func (c *ShowCmd) Local() {}

type value struct {
	Value  string        `json:"value"`
	Source config.Source `json:"source"`
}

func (c *ShowCmd) Run(env *cmdutil.Env) error {
	s, err := env.Settings()
	if err != nil {
		return err
	}
	return env.PrintJSON(struct {
		ConfigPath string `json:"config_path"`
		EnvFile    string `json:"env_file,omitempty"`
		URL        value  `json:"url"`
		APIKey     value  `json:"api_key"`
	}{
		ConfigPath: s.ConfigPath,
		EnvFile:    s.EnvFile,
		URL:        value{s.URL, s.URLSource},
		APIKey:     value{config.MaskKey(s.APIKey), s.APIKeySource},
	})
}

// PathCmd is "mealie config path".
type PathCmd struct{}

func (c *PathCmd) Local() {}

func (c *PathCmd) Run(env *cmdutil.Env) error {
	p, err := config.Path(env.ConfigOptions())
	if err != nil {
		return cmdutil.Configf("%v", err)
	}
	return env.PrintJSON(map[string]string{"config_path": p})
}
