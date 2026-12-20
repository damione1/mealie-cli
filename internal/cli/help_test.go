package cli

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

func testIO(stdout, stderr *bytes.Buffer) cmdutil.IO {
	return cmdutil.IO{
		Ctx:    context.Background(),
		Stdin:  strings.NewReader(""),
		Stdout: stdout,
		Stderr: stderr,
		Getenv: func(string) string { return "" },
		Cwd:    os.TempDir(),
	}
}

// TestHelpRendersEverywhere runs --help on the root and on every command, without configuration or environment,
// so required node flags such as explore --group and admin ai --group-id must not block help.
func TestHelpRendersEverywhere(t *testing.T) {
	k, err := kong.New(&CLI{}, kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}
	paths := [][]string{nil}
	var walk func(n *kong.Node, path []string)
	walk = func(n *kong.Node, path []string) {
		for _, c := range n.Children {
			if c.Type != kong.CommandNode {
				continue
			}
			p := append(append([]string(nil), path...), c.Name)
			paths = append(paths, p)
			walk(c, p)
		}
	}
	walk(k.Model.Node, nil)
	if len(paths) < 300 {
		t.Fatalf("only %d commands found", len(paths))
	}
	for _, p := range paths {
		var stdout, stderr bytes.Buffer
		code := cmdutil.Execute(&CLI{}, append(append([]string(nil), p...), "--help"), testIO(&stdout, &stderr))
		name := strings.Join(append([]string{"mealie"}, p...), " ")
		usage, _, _ := strings.Cut(stdout.String(), "\n")
		if code != 0 || !strings.HasPrefix(usage, "Usage: mealie") || (len(p) > 0 && !strings.Contains(usage, " "+p[len(p)-1])) {
			t.Errorf("%s --help: exit %d\nstdout: %s\nstderr: %s", name, code, stdout.String(), stderr.String())
		}
	}
}

var readmeCommand = regexp.MustCompile(`(?:^|\|\s*)(mealie\s.*?)(?:\s+#\s.*)?$`)

// TestReadmeExamplesParse parses every "mealie ..." line of the README code blocks, so examples never show a command
// or flag that does not exist.
func TestReadmeExamplesParse(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	inCode := false
	n := 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "```") {
			inCode = !inCode
			continue
		}
		if !inCode {
			continue
		}
		m := readmeCommand.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		args, err := splitArgs(strings.TrimSpace(m[1]))
		if err != nil {
			t.Errorf("%s: %v", line, err)
			continue
		}
		n++
		if args[len(args)-1] == "--help" {
			continue
		}
		k, err := kong.New(&CLI{}, kong.Exit(func(int) {}))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := k.Parse(args[1:]); err != nil && !strings.Contains(err.Error(), "no such file") {
			t.Errorf("%s: %v", m[1], err)
		}
	}
	if n < 40 {
		t.Errorf("only %d README examples found", n)
	}
}

// splitArgs splits a shell command line on spaces, honouring single and double quotes.
func splitArgs(s string) ([]string, error) {
	var args []string
	var cur strings.Builder
	var quote rune
	started := false
	for _, r := range s {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			cur.WriteRune(r)
		case r == '\'' || r == '"':
			quote, started = r, true
		case r == ' ' || r == '\t':
			if started {
				args = append(args, cur.String())
				cur.Reset()
				started = false
			}
		default:
			cur.WriteRune(r)
			started = true
		}
	}
	if quote != 0 {
		return nil, os.ErrInvalid
	}
	if started {
		args = append(args, cur.String())
	}
	return args, nil
}
