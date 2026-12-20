package cmdutil

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"strings"
)

// DataFlags adds --data and --file to commands with a JSON request body. Embed anonymously and call Body.
type DataFlags struct {
	Data string `name:"data" placeholder:"JSON" help:"Request body as JSON, @FILE to read a file, - to read stdin."`
	File string `name:"file" placeholder:"PATH" help:"Read the request body from a JSON file (same as --data @PATH)."`
}

// Fields maps body keys to field flag values. Values must be pointers: nil pointers (flag not given) are skipped,
// so an explicit zero still overwrites. Dotted keys ("settings.public") set nested objects. Use Null to send null.
type Fields map[string]any

// Null is a Fields value that sets the key to JSON null.
var Null = nullValue{}

type nullValue struct{}

// Body builds the request body: --data (or --file) parsed as JSON, or {} when absent, then each set field flag
// overwrites its key. A non object --data (an array for bulk endpoints) is returned as is and cannot be combined
// with field flags.
func (d *DataFlags) Body(env *Env, fields Fields) (any, error) {
	raw, err := d.read(env)
	if err != nil {
		return nil, err
	}
	var body any = map[string]any{}
	if raw != nil {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&body); err != nil {
			return nil, Internalf("invalid JSON in --data: %v", err)
		}
	}
	set := setFields(fields)
	if len(set) == 0 {
		return body, nil
	}
	obj, ok := body.(map[string]any)
	if !ok {
		return nil, Usagef("field flags cannot be combined with a --data value that is not a JSON object")
	}
	for k, v := range set {
		setPath(obj, k, v)
	}
	return obj, nil
}

// HasData reports whether --data or --file was given.
func (d *DataFlags) HasData() bool { return d.Data != "" || d.File != "" }

func (d *DataFlags) read(env *Env) ([]byte, error) {
	if d.Data != "" && d.File != "" {
		return nil, Usagef("use either --data or --file, not both")
	}
	src := d.Data
	if d.File != "" {
		src = "@" + d.File
	}
	switch {
	case src == "":
		return nil, nil
	case src == "-":
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return nil, Internalf("reading stdin: %v", err)
		}
		return b, nil
	case strings.HasPrefix(src, "@"):
		b, err := os.ReadFile(src[1:])
		if err != nil {
			return nil, Internalf("reading %s: %v", src[1:], err)
		}
		return b, nil
	}
	return []byte(src), nil
}

func setFields(fields Fields) map[string]any {
	out := map[string]any{}
	for k, v := range fields {
		if v == nil {
			continue
		}
		if _, ok := v.(nullValue); ok {
			out[k] = nil
			continue
		}
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				continue
			}
			out[k] = rv.Elem().Interface()
			continue
		}
		if (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Map) && rv.IsNil() {
			continue
		}
		out[k] = v
	}
	return out
}

func setPath(obj map[string]any, path string, v any) {
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		next, ok := obj[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			obj[p] = next
		}
		obj = next
	}
	obj[parts[len(parts)-1]] = v
}

// Reader encodes v as a JSON request body, for the generated *WithBody methods with content type JSON.
func Reader(v any) io.Reader {
	b, err := json.Marshal(v)
	if err != nil {
		return errReader{err}
	}
	return bytes.NewReader(b)
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }
