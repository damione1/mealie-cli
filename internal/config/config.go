// Package config resolves the server URL and API key from flags, the environment, a .env file and the config file.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

const (
	EnvURL     = "MEALIE_URL"
	EnvAPIKey  = "MEALIE_API_KEY"
	EnvConfig  = "MEALIE_CONFIG"
	EnvEnvFile = "MEALIE_ENV_FILE"
)

// Source names where a resolved value came from.
type Source string

const (
	SourceNone   Source = ""
	SourceFlag   Source = "flag"
	SourceEnv    Source = "env"
	SourceDotEnv Source = "dotenv"
	SourceFile   Source = "file"
)

// File is the on-disk config format.
type File struct {
	URL    string `yaml:"url,omitempty"`
	APIKey string `yaml:"api_key,omitempty"`
}

// Options carries the inputs of a resolution. Getenv and Cwd are injected so tests never touch the real environment.
type Options struct {
	FlagURL     string
	FlagAPIKey  string
	FlagConfig  string
	FlagEnvFile string
	Getenv      func(string) string
	Cwd         string
	// Warn receives non fatal warnings such as a config file readable by others.
	Warn io.Writer
}

// Settings is the effective configuration.
type Settings struct {
	URL          string
	URLSource    Source
	APIKey       string
	APIKeySource Source
	ConfigPath   string
	// EnvFile is the .env file that was read, empty when none.
	EnvFile string
}

func (o Options) getenv(k string) string {
	if o.Getenv == nil {
		return os.Getenv(k)
	}
	return o.Getenv(k)
}

// InvalidURLError reports a URL that failed NormalizeURL, with where it came from.
type InvalidURLError struct {
	Source Source
	Err    error
}

func (e *InvalidURLError) Error() string { return fmt.Sprintf("%v (from %s)", e.Err, e.Source) }

func (e *InvalidURLError) Unwrap() error { return e.Err }

// Path returns the config file path: --config, then $MEALIE_CONFIG, then $XDG_CONFIG_HOME/mealie-cli/config.yaml,
// then ~/.config/mealie-cli/config.yaml. os.UserConfigDir is not used because it points to
// ~/Library/Application Support on macOS.
func Path(o Options) (string, error) {
	if o.FlagConfig != "" {
		return o.FlagConfig, nil
	}
	if p := o.getenv(EnvConfig); p != "" {
		return p, nil
	}
	if x := o.getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "mealie-cli", "config.yaml"), nil
	}
	home := o.getenv("HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot determine home directory: %w", err)
		}
		home = h
	}
	return filepath.Join(home, ".config", "mealie-cli", "config.yaml"), nil
}

// Resolve applies the precedence flag > environment > .env > config file.
func Resolve(o Options) (*Settings, error) {
	s := &Settings{}
	path, err := Path(o)
	if err != nil {
		return nil, err
	}
	s.ConfigPath = path

	dotenv, envFile, err := readDotEnv(o)
	if err != nil {
		return nil, err
	}
	s.EnvFile = envFile

	file, err := Load(path, o.Warn)
	if err != nil {
		return nil, err
	}

	s.URL, s.URLSource = pick(o.FlagURL, o.getenv(EnvURL), dotenv[EnvURL], file.URL)
	s.APIKey, s.APIKeySource = pick(o.FlagAPIKey, o.getenv(EnvAPIKey), dotenv[EnvAPIKey], file.APIKey)
	if s.URL != "" {
		u, err := NormalizeURL(s.URL)
		if err != nil {
			return nil, &InvalidURLError{Source: s.URLSource, Err: err}
		}
		s.URL = u
	}
	return s, nil
}

func pick(flag, env, dotenv, file string) (string, Source) {
	switch {
	case flag != "":
		return flag, SourceFlag
	case env != "":
		return env, SourceEnv
	case dotenv != "":
		return dotenv, SourceDotEnv
	case file != "":
		return file, SourceFile
	}
	return "", SourceNone
}

// readDotEnv reads MEALIE_* keys from --env-file, $MEALIE_ENV_FILE or ./.env. An explicit file must exist.
func readDotEnv(o Options) (map[string]string, string, error) {
	path := o.FlagEnvFile
	if path == "" {
		path = o.getenv(EnvEnvFile)
	}
	explicit := path != ""
	if !explicit {
		cwd := o.Cwd
		if cwd == "" {
			wd, err := os.Getwd()
			if err != nil {
				return nil, "", nil
			}
			cwd = wd
		}
		path = filepath.Join(cwd, ".env")
		if _, err := os.Stat(path); err != nil {
			return nil, "", nil
		}
	}
	vals, err := godotenv.Read(path)
	if err != nil {
		return nil, "", fmt.Errorf("reading env file %s: %w", path, err)
	}
	out := map[string]string{}
	for k, v := range vals {
		if strings.HasPrefix(k, "MEALIE_") {
			out[k] = v
		}
	}
	return out, path, nil
}

// Load reads the config file. A missing file yields an empty File.
func Load(path string, warn io.Writer) (*File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &File{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}
	if warn != nil {
		if fi, err := os.Stat(path); err == nil && fi.Mode().Perm()&0o077 != 0 {
			fmt.Fprintf(warn, "warning: config file %s is readable by other users (mode %04o), run chmod 600\n", path, fi.Mode().Perm())
		}
	}
	f := &File{}
	if len(bytes.TrimSpace(data)) == 0 {
		return f, nil
	}
	if err := yaml.Unmarshal(data, f); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	return f, nil
}

// Save writes the config file atomically with mode 0600, creating its directory with mode 0700.
func Save(path string, f File) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	data, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.yaml")
	if err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// NormalizeURL trims trailing slashes and a trailing /api, and requires an http or https URL with a host.
func NormalizeURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, "/")
	s = strings.TrimSuffix(s, "/api")
	s = strings.TrimRight(s, "/")
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("invalid URL %q: scheme must be http or https", raw)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid URL %q: missing host", raw)
	}
	return s, nil
}

// MaskKey shows the first 4 characters of a key.
func MaskKey(k string) string {
	if k == "" {
		return ""
	}
	if len(k) <= 4 {
		return "***"
	}
	return k[:4] + "***"
}
