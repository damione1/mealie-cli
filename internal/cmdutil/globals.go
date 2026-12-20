package cmdutil

import "time"

// Globals are the flags accepted by every command. Environment variables are not bound here on purpose:
// precedence between flags, environment, .env and the config file is applied by internal/config.
type Globals struct {
	URL     string        `name:"url" placeholder:"URL" help:"Mealie server URL (env MEALIE_URL)."`
	APIKey  string        `name:"api-key" placeholder:"KEY" help:"API token (env MEALIE_API_KEY)."`
	Config  string        `name:"config" placeholder:"PATH" help:"Config file (env MEALIE_CONFIG, default ~/.config/mealie-cli/config.yaml)."`
	EnvFile string        `name:"env-file" placeholder:"PATH" help:"Read MEALIE_* variables from this .env file (env MEALIE_ENV_FILE, default ./.env)."`
	Output  string        `name:"output" short:"o" enum:"json,table,raw" default:"json" help:"Output format: json, table or raw."`
	Compact bool          `name:"compact" help:"Print JSON on one line."`
	Lang    string        `name:"lang" placeholder:"LOCALE" help:"Accept-Language sent to the server, for example en-US."`
	Timeout time.Duration `name:"timeout" default:"30s" help:"Time to wait for the server to start responding. Streams and downloads are not cut."`
	Verbose bool          `name:"verbose" short:"v" help:"Log requests to stderr."`
}
