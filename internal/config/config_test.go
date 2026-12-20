package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config.yaml")
	writeFile(t, cfg, "url: https://file.example.com\napi_key: filekey\n", 0o600)
	cwd := filepath.Join(dir, "work")
	writeFile(t, filepath.Join(cwd, ".env"), "MEALIE_URL=https://dotenv.example.com\nMEALIE_API_KEY=dotenvkey\nOTHER=x\n", 0o600)

	cases := []struct {
		name       string
		opts       Options
		wantURL    string
		wantURLSrc Source
		wantKey    string
		wantKeySrc Source
	}{
		{"file only", Options{FlagConfig: cfg, Cwd: dir}, "https://file.example.com", SourceFile, "filekey", SourceFile},
		{"dotenv over file", Options{FlagConfig: cfg, Cwd: cwd}, "https://dotenv.example.com", SourceDotEnv, "dotenvkey", SourceDotEnv},
		{"env over dotenv", Options{FlagConfig: cfg, Cwd: cwd, Getenv: env(map[string]string{EnvURL: "https://env.example.com"})},
			"https://env.example.com", SourceEnv, "dotenvkey", SourceDotEnv},
		{"flag over env", Options{FlagConfig: cfg, Cwd: cwd, FlagAPIKey: "flagkey", FlagURL: "https://flag.example.com/",
			Getenv: env(map[string]string{EnvURL: "https://env.example.com", EnvAPIKey: "envkey"})},
			"https://flag.example.com", SourceFlag, "flagkey", SourceFlag},
		{"nothing", Options{FlagConfig: filepath.Join(dir, "missing.yaml"), Cwd: dir}, "", SourceNone, "", SourceNone},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.opts.Getenv == nil {
				c.opts.Getenv = env(nil)
			}
			s, err := Resolve(c.opts)
			if err != nil {
				t.Fatal(err)
			}
			if s.URL != c.wantURL || s.URLSource != c.wantURLSrc {
				t.Errorf("url = %q (%s), want %q (%s)", s.URL, s.URLSource, c.wantURL, c.wantURLSrc)
			}
			if s.APIKey != c.wantKey || s.APIKeySource != c.wantKeySrc {
				t.Errorf("key = %q (%s), want %q (%s)", s.APIKey, s.APIKeySource, c.wantKey, c.wantKeySrc)
			}
		})
	}
}

func TestExplicitEnvFile(t *testing.T) {
	dir := t.TempDir()
	ef := filepath.Join(dir, "custom.env")
	writeFile(t, ef, "MEALIE_API_KEY=custom\n", 0o600)
	s, err := Resolve(Options{FlagConfig: filepath.Join(dir, "c.yaml"), Cwd: dir, Getenv: env(map[string]string{EnvEnvFile: ef})})
	if err != nil {
		t.Fatal(err)
	}
	if s.APIKey != "custom" || s.EnvFile != ef {
		t.Errorf("got %q from %q", s.APIKey, s.EnvFile)
	}
	if _, err := Resolve(Options{FlagConfig: filepath.Join(dir, "c.yaml"), FlagEnvFile: filepath.Join(dir, "nope.env"), Getenv: env(nil)}); err == nil {
		t.Error("expected error for missing explicit env file")
	}
}

func TestPath(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		want string
	}{
		{"flag", Options{FlagConfig: "/a/c.yaml", Getenv: env(map[string]string{EnvConfig: "/b/c.yaml"})}, "/a/c.yaml"},
		{"env", Options{Getenv: env(map[string]string{EnvConfig: "/b/c.yaml", "XDG_CONFIG_HOME": "/x"})}, "/b/c.yaml"},
		{"xdg", Options{Getenv: env(map[string]string{"XDG_CONFIG_HOME": "/x", "HOME": "/h"})}, "/x/mealie-cli/config.yaml"},
		{"home", Options{Getenv: env(map[string]string{"HOME": "/h"})}, "/h/.config/mealie-cli/config.yaml"},
	}
	for _, c := range cases {
		got, err := Path(c.opts)
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestSaveModesAndAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "mealie-cli", "config.yaml")
	if err := Save(path, File{URL: "https://mealie.example.com", APIKey: "k1"}); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, File{URL: "https://mealie.example.com", APIKey: "k2"}); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("file mode %o", fi.Mode().Perm())
	}
	di, _ := os.Stat(filepath.Dir(path))
	if di.Mode().Perm() != 0o700 {
		t.Errorf("dir mode %o", di.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}
	f, err := Load(path, nil)
	if err != nil || f.APIKey != "k2" || f.URL != "https://mealie.example.com" {
		t.Errorf("load: %+v %v", f, err)
	}
}

func TestLoadWarnsOnLooseMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	writeFile(t, path, "url: https://mealie.example.com\n", 0o644)
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	var warn strings.Builder
	if _, err := Load(path, &warn); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), "readable by other users") {
		t.Errorf("no warning: %q", warn.String())
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	writeFile(t, path, "url: [unclosed\n", 0o600)
	if _, err := Load(path, nil); err == nil {
		t.Error("expected parse error")
	}
}

func TestNormalizeURL(t *testing.T) {
	ok := map[string]string{
		"https://mealie.example.com":       "https://mealie.example.com",
		"https://mealie.example.com/":      "https://mealie.example.com",
		"https://mealie.example.com/api":   "https://mealie.example.com",
		"https://mealie.example.com/api/":  "https://mealie.example.com",
		" http://localhost:9000/sub/api/ ": "http://localhost:9000/sub",
	}
	for in, want := range ok {
		got, err := NormalizeURL(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"mealie.example.com", "ftp://mealie.example.com", "https://", ""} {
		if _, err := NormalizeURL(in); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}

func TestInvalidURLSource(t *testing.T) {
	_, err := Resolve(Options{FlagConfig: filepath.Join(t.TempDir(), "c.yaml"), FlagURL: "nope", Getenv: env(nil)})
	ue, ok := err.(*InvalidURLError)
	if !ok || ue.Source != SourceFlag {
		t.Errorf("got %v", err)
	}
}

func TestMaskKey(t *testing.T) {
	if got := MaskKey("abcdefgh"); got != "abcd***" {
		t.Error(got)
	}
	if got := MaskKey(""); got != "" {
		t.Error(got)
	}
	if got := MaskKey("abc"); got != "***" {
		t.Error(got)
	}
}
