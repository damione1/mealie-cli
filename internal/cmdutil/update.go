package cmdutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

// UpdateFlags are the body flags of read merge write update commands.
type UpdateFlags struct {
	DataFlags
	Replace bool `name:"replace" help:"Send the body as given, without reading and merging the current object."`
}

// Update implements read merge write: GET the current object, deep merge the body built from --data and fields,
// PUT the result and print the response. With --replace the body is sent as given, without the GET.
func (e *Env) Update(u *UpdateFlags, fields Fields, get func() (*http.Response, error), put func(body io.Reader) (*http.Response, error)) error {
	body, err := u.Body(e, fields)
	if err != nil {
		return err
	}
	if u.Replace {
		return e.Print(put(Reader(body)))
	}
	patch, ok := body.(map[string]any)
	if !ok {
		return Usagef("update merges a JSON object, use --replace to send another JSON value")
	}
	raw, err := ReadJSON(get())
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var current map[string]any
	if err := dec.Decode(&current); err != nil {
		return Internalf("current object is not a JSON object: %v", err)
	}
	return e.Print(put(Reader(Merge(current, patch))))
}

// Merge deep merges patch into dst and returns dst. Objects merge recursively; every other value, including
// arrays and null, replaces the destination value.
func Merge(dst, patch map[string]any) map[string]any {
	if dst == nil {
		dst = map[string]any{}
	}
	for k, pv := range patch {
		pm, pIsMap := pv.(map[string]any)
		dm, dIsMap := dst[k].(map[string]any)
		if pIsMap && dIsMap {
			dst[k] = Merge(dm, pm)
			continue
		}
		dst[k] = pv
	}
	return dst
}
