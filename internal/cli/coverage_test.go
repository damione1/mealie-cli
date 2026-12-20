package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/alecthomas/kong"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

const modulePrefix = "github.com/damione1/mealie-cli/"

type mapEntry struct {
	Command     string `json:"command"`
	OperationID string `json:"operationId"`
	WorkPackage string `json:"workPackage"`
	Package     string `json:"package"`
}

// leaf is a leaf command found in the kong model.
type leaf struct {
	Path    string
	Package string
	IDs     []string
	API     bool
	Local   bool
}

func loadMap(t *testing.T) []mapEntry {
	t.Helper()
	raw, err := os.ReadFile("../../api/command-map.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Operations []mapEntry `json:"operations"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m.Operations
}

func collectLeaves(t *testing.T) []leaf {
	t.Helper()
	k, err := kong.New(&CLI{}, kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}
	var out []leaf
	var walk func(n *kong.Node, path []string)
	walk = func(n *kong.Node, path []string) {
		var children []*kong.Node
		for _, c := range n.Children {
			if c.Type == kong.CommandNode {
				children = append(children, c)
			}
		}
		if len(children) == 0 && n.Parent != nil {
			l := leaf{Path: strings.Join(path, " "), Package: strings.TrimPrefix(n.Target.Type().PkgPath(), modulePrefix)}
			target := n.Target.Addr().Interface()
			if op, ok := target.(cmdutil.Operation); ok {
				l.API = true
				l.IDs = op.OperationIDs()
			}
			if _, ok := target.(cmdutil.Local); ok {
				l.Local = true
			}
			out = append(out, l)
			return
		}
		for _, c := range children {
			walk(c, append(append([]string(nil), path...), c.Name))
		}
	}
	walk(k.Model.Node, nil)
	return out
}

// checkCoverage compares the leaves of one work package with the command map. skip is true when the work package's
// packages implement no operation yet (still stubs); WP0 never skips.
func checkCoverage(wp string, entries []mapEntry, leaves []leaf) (skip bool, errs []string) {
	pkgs := map[string]bool{}
	for _, e := range entries {
		if e.WorkPackage == wp {
			pkgs[e.Package] = true
		}
	}
	implemented := 0
	for _, l := range leaves {
		if pkgs[l.Package] {
			implemented += len(l.IDs)
		}
	}
	if implemented == 0 && wp != "WP0" {
		return true, nil
	}

	byID := map[string]mapEntry{}
	for _, e := range entries {
		byID[e.OperationID] = e
	}
	impl := map[string][]leaf{}
	for _, l := range leaves {
		for _, id := range l.IDs {
			impl[id] = append(impl[id], l)
		}
	}
	for _, e := range entries {
		if e.WorkPackage != wp {
			continue
		}
		ls := impl[e.OperationID]
		switch {
		case len(ls) == 0:
			errs = append(errs, fmt.Sprintf("%s (mealie %s): not implemented", e.OperationID, e.Command))
			continue
		case len(ls) > 1:
			errs = append(errs, fmt.Sprintf("%s: implemented %d times", e.OperationID, len(ls)))
		}
		l := ls[0]
		if l.Path != e.Command {
			errs = append(errs, fmt.Sprintf("%s: implemented at 'mealie %s', mapped to 'mealie %s'", e.OperationID, l.Path, e.Command))
		}
		if l.Package != e.Package {
			errs = append(errs, fmt.Sprintf("%s: implemented in %s, mapped to %s", e.OperationID, l.Package, e.Package))
		}
	}
	for _, l := range leaves {
		if !pkgs[l.Package] {
			continue
		}
		if !l.API && !l.Local {
			errs = append(errs, fmt.Sprintf("mealie %s: leaf implements neither cmdutil.Operation nor cmdutil.Local", l.Path))
		}
		for _, id := range l.IDs {
			e, ok := byID[id]
			switch {
			case !ok:
				errs = append(errs, fmt.Sprintf("mealie %s: operation %s is not in the command map", l.Path, id))
			case e.WorkPackage != wp:
				errs = append(errs, fmt.Sprintf("mealie %s: operation %s belongs to %s", l.Path, id, e.WorkPackage))
			}
		}
	}
	sort.Strings(errs)
	return false, errs
}

// TestCoverage checks every operation of the command map is implemented exactly once, at the mapped command, by
// a type in the mapped package. Run one work package with go test ./internal/cli -run 'TestCoverage/WP3'.
// A work package whose packages implement no operation yet is skipped; WP8 removes that escape.
func TestCoverage(t *testing.T) {
	entries := loadMap(t)
	leaves := collectLeaves(t)
	wps := map[string]bool{}
	for _, e := range entries {
		wps[e.WorkPackage] = true
	}
	var names []string
	for wp := range wps {
		names = append(names, wp)
	}
	sort.Strings(names)
	for _, wp := range names {
		t.Run(wp, func(t *testing.T) {
			skip, errs := checkCoverage(wp, entries, leaves)
			if skip {
				t.Skipf("%s implements no operation yet (stub)", wp)
			}
			for _, e := range errs {
				t.Error(e)
			}
		})
	}
	t.Run("Local", func(t *testing.T) {
		for _, l := range leaves {
			if l.Local && l.API {
				t.Errorf("mealie %s: both Local and Operation", l.Path)
			}
			if strings.HasPrefix(l.Package, "internal/commands/setup") && !l.Local {
				t.Errorf("mealie %s: setup commands must implement cmdutil.Local", l.Path)
			}
		}
	})
}

func TestCheckCoverageDetectsMistakes(t *testing.T) {
	entries := []mapEntry{
		{Command: "tag list", OperationID: "list_tags", WorkPackage: "WP3", Package: "internal/commands/catalog"},
		{Command: "tag get", OperationID: "get_tag", WorkPackage: "WP3", Package: "internal/commands/catalog"},
		{Command: "app info", OperationID: "info", WorkPackage: "WP0", Package: "internal/commands/app"},
	}
	good := []leaf{
		{Path: "tag list", Package: "internal/commands/catalog", IDs: []string{"list_tags"}, API: true},
		{Path: "tag get", Package: "internal/commands/catalog", IDs: []string{"get_tag"}, API: true},
	}
	cases := []struct {
		name     string
		wp       string
		leaves   []leaf
		wantSkip bool
		wantErr  string
	}{
		{"complete", "WP3", good, false, ""},
		{"stub skipped", "WP3", []leaf{{Path: "tag", Package: "internal/commands/catalog"}}, true, ""},
		{"WP0 never skips", "WP0", nil, false, "info (mealie app info): not implemented"},
		{"partial", "WP3", good[:1], false, "get_tag (mealie tag get): not implemented"},
		{"wrong path", "WP3", []leaf{good[0], {Path: "tag show", Package: "internal/commands/catalog", IDs: []string{"get_tag"}, API: true}},
			false, "implemented at 'mealie tag show'"},
		{"wrong package", "WP3", []leaf{good[0], {Path: "tag get", Package: "internal/commands/other", IDs: []string{"get_tag"}, API: true}},
			false, "implemented in internal/commands/other"},
		{"duplicate", "WP3", append([]leaf{{Path: "tag list", Package: "internal/commands/catalog", IDs: []string{"get_tag"}, API: true}}, good...),
			false, "get_tag: implemented 2 times"},
		{"unknown operation", "WP3", append([]leaf{{Path: "tag x", Package: "internal/commands/catalog", IDs: []string{"nope"}, API: true}}, good...),
			false, "operation nope is not in the command map"},
		{"foreign operation", "WP3", append([]leaf{{Path: "tag x", Package: "internal/commands/catalog", IDs: []string{"info"}, API: true}}, good...),
			false, "operation info belongs to WP0"},
		{"leaf without interface", "WP3", append([]leaf{{Path: "tag x", Package: "internal/commands/catalog"}}, good...),
			false, "neither cmdutil.Operation nor cmdutil.Local"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			skip, errs := checkCoverage(c.wp, entries, c.leaves)
			if skip != c.wantSkip {
				t.Fatalf("skip = %v", skip)
			}
			joined := strings.Join(errs, "\n")
			if c.wantErr == "" && len(errs) > 0 {
				t.Errorf("unexpected errors:\n%s", joined)
			}
			if c.wantErr != "" && !strings.Contains(joined, c.wantErr) {
				t.Errorf("want %q in:\n%s", c.wantErr, joined)
			}
		})
	}
}

func TestTreeParses(t *testing.T) {
	k, err := kong.New(&CLI{}, kong.Exit(func(int) {}))
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"app", "info"}, {"config", "show"}, {"setup", "--no-verify"}} {
		if _, err := k.Parse(args); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	if reflect.TypeOf(CLI{}).NumField() == 0 {
		t.Fatal("empty CLI")
	}
}
