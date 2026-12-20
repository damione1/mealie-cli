package cmdutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"
)

// JSON is the content type for request bodies built with Reader.
const JSON = "application/json"

// Print writes a response to stdout following the global output flags, or returns the mapped error.
// Non 2xx statuses become errors (3xx is printed as {"status", "location"} for no-redirect clients).
// When the command embeds OutFlags and --out is given, the body is written there whatever its type. Otherwise a
// 2xx body that is not JSON is a file and goes to stdout only when stdout is not a terminal.
func (e *Env) Print(resp *http.Response, err error) error {
	if err != nil {
		return AsError(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return e.PrintJSON(map[string]any{"status": resp.StatusCode, "location": resp.Header.Get("Location")})
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return HTTPError(resp.StatusCode, body)
	}

	ct := resp.Header.Get("Content-Type")
	if e.outPath != "" {
		if ct == "" {
			ct = "application/octet-stream"
		}
		return e.writeFile(resp.Body, ct)
	}
	if !isJSONType(ct) && ct != "" {
		return e.writeFile(resp.Body, ct)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Error{Kind: KindNetwork, Message: "reading response: " + err.Error()}
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return e.PrintJSON(map[string]any{"ok": true, "status": resp.StatusCode})
	}
	if ct == "" && !json.Valid(body) {
		return e.writeFile(bytes.NewReader(body), "application/octet-stream")
	}
	return e.PrintBody(body)
}

// ReadJSON checks the response like Print does and returns the JSON body instead of printing it.
func ReadJSON(resp *http.Response, err error) ([]byte, error) {
	if err != nil {
		return nil, AsError(err)
	}
	defer resp.Body.Close()
	body, rerr := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, HTTPError(resp.StatusCode, body)
	}
	if rerr != nil {
		return nil, &Error{Kind: KindNetwork, Message: "reading response: " + rerr.Error()}
	}
	return body, nil
}

func isJSONType(ct string) bool {
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return strings.Contains(ct, "json")
	}
	return mt == "application/json" || strings.HasSuffix(mt, "+json")
}

// PrintBody prints raw JSON bytes according to --output and --compact.
func (e *Env) PrintBody(body []byte) error {
	switch e.Globals.Output {
	case "raw":
		_, err := e.Stdout.Write(body)
		return err
	case "table":
		if len(e.columns) == 0 {
			fmt.Fprintln(e.Stderr, "notice: this command has no table columns, printing JSON")
			break
		}
		return e.printTable(body)
	}
	var buf bytes.Buffer
	var err error
	if e.Globals.Compact {
		err = json.Compact(&buf, body)
	} else {
		err = json.Indent(&buf, body, "", "  ")
	}
	if err != nil {
		_, werr := e.Stdout.Write(body)
		return werr
	}
	buf.WriteByte('\n')
	_, err = e.Stdout.Write(buf.Bytes())
	return err
}

// PrintJSON marshals v and prints it like a response body.
func (e *Env) PrintJSON(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return Internalf("encoding output: %v", err)
	}
	if e.Globals.Output == "raw" {
		b = append(b, '\n')
	}
	return e.PrintBody(b)
}

func (e *Env) writeFile(r io.Reader, contentType string) error {
	switch e.outPath {
	case "-":
		_, err := io.Copy(e.Stdout, r)
		return err
	case "":
		if e.StdoutIsTerminal {
			return Usagef("the response is a file (%s): use --out FILE or redirect stdout", contentType)
		}
		_, err := io.Copy(e.Stdout, r)
		return err
	}
	f, err := os.Create(e.outPath)
	if err != nil {
		return Internalf("creating %s: %v", e.outPath, err)
	}
	n, err := io.Copy(f, r)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return Internalf("writing %s: %v", e.outPath, err)
	}
	return e.PrintJSON(map[string]any{"path": e.outPath, "bytes": n, "content_type": contentType})
}
