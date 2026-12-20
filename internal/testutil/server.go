// Package testutil provides an httptest based fake Mealie server with expectations, and a runner that executes
// a command group exactly like the real binary does, without touching the real environment or config file.
package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// TestAPIKey is the API key configured by Run. Every request must carry "Bearer TestAPIKey" unless the
// expectation says otherwise.
const TestAPIKey = "test-api-key"

// MockServer is an httptest.Server that only accepts expected requests.
type MockServer struct {
	*httptest.Server
	t    testing.TB
	mu   sync.Mutex
	exps []*Expectation
}

// Server starts a MockServer. Unexpected requests fail the test; unmet expectations fail it at cleanup.
func Server(t testing.TB) *MockServer {
	t.Helper()
	s := &MockServer{t: t}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(func() {
		s.Close()
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, e := range s.exps {
			if !e.matched {
				t.Errorf("expected request not received: %s %s", e.method, e.path)
			}
		}
	})
	return s
}

// Expect registers an expected request. Expectations with the same method and path are consumed in order.
// path is the URL path without query, for example /api/recipes/pasta.
func (s *MockServer) Expect(method, path string) *Expectation {
	e := &Expectation{method: method, path: path, query: url.Values{}, headers: map[string]string{}, status: http.StatusOK}
	s.mu.Lock()
	s.exps = append(s.exps, e)
	s.mu.Unlock()
	return e
}

// Expectation describes one expected request and its reply.
type Expectation struct {
	method, path string
	query        url.Values
	exactQuery   bool
	headers      map[string]string
	anyAuth      bool
	jsonBody     any
	hasJSONBody  bool

	status       int
	contentType  string
	body         []byte
	replyHeaders http.Header

	matched bool
	req     *Request
}

// Query asserts that the query parameter key has exactly these values.
func (e *Expectation) Query(key string, values ...string) *Expectation {
	e.query[key] = values
	return e
}

// ExactQuery asserts that no query parameter other than the ones given to Query is sent.
func (e *Expectation) ExactQuery() *Expectation {
	e.exactQuery = true
	return e
}

// Header asserts a request header value. An empty value asserts the header is absent.
func (e *Expectation) Header(key, value string) *Expectation {
	e.headers[http.CanonicalHeaderKey(key)] = value
	return e
}

// AnyAuth disables the default Authorization: Bearer TestAPIKey check.
func (e *Expectation) AnyAuth() *Expectation {
	e.anyAuth = true
	return e
}

// JSONBody asserts the request body is JSON equal to v (a JSON string, []byte, or any value marshaled to JSON).
func (e *Expectation) JSONBody(v any) *Expectation {
	e.jsonBody = normalize(v)
	e.hasJSONBody = true
	return e
}

// Reply sets a JSON reply. body may be nil (empty body), a JSON string or []byte, or any value to marshal.
func (e *Expectation) Reply(status int, body any) *Expectation {
	e.status = status
	e.contentType = "application/json"
	switch b := body.(type) {
	case nil:
		e.body = nil
	case string:
		e.body = []byte(b)
	case []byte:
		e.body = b
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			panic(err)
		}
		e.body = raw
	}
	return e
}

// ReplyRaw sets a reply with an explicit content type (binary files, event streams).
func (e *Expectation) ReplyRaw(status int, contentType string, body []byte) *Expectation {
	e.status, e.contentType, e.body = status, contentType, body
	return e
}

// ReplyHeader adds a reply header, for example Location on a redirect.
func (e *Expectation) ReplyHeader(key, value string) *Expectation {
	if e.replyHeaders == nil {
		e.replyHeaders = http.Header{}
	}
	e.replyHeaders.Add(key, value)
	return e
}

// Request returns the captured request, nil if it was not received.
func (e *Expectation) Request() *Request { return e.req }

// Request is a captured request.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
	// Form holds url encoded form fields and multipart plain fields.
	Form url.Values
	// Files holds multipart file parts by field name.
	Files map[string]File
}

// File is a captured multipart file part.
type File struct {
	Filename string
	Content  []byte
}

func (s *MockServer) handle(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	req := &Request{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}
	parseForm(req)

	s.mu.Lock()
	var e *Expectation
	for _, c := range s.exps {
		if !c.matched && c.method == r.Method && c.path == r.URL.Path {
			e = c
			break
		}
	}
	if e != nil {
		e.matched = true
		e.req = req
	}
	s.mu.Unlock()

	if e == nil {
		s.t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
		http.Error(w, `{"detail":"unexpected request"}`, http.StatusTeapot)
		return
	}
	for _, msg := range e.check(req) {
		s.t.Errorf("%s %s: %s", e.method, e.path, msg)
	}
	for k, vs := range e.replyHeaders {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	if e.contentType != "" {
		w.Header().Set("Content-Type", e.contentType)
	}
	w.WriteHeader(e.status)
	_, _ = w.Write(e.body)
}

func (e *Expectation) check(r *Request) []string {
	var errs []string
	for k, want := range e.query {
		if got := r.Query[k]; !reflect.DeepEqual(got, want) {
			errs = append(errs, fmt.Sprintf("query %s = %q, want %q", k, got, want))
		}
	}
	if e.exactQuery {
		for k := range r.Query {
			if _, ok := e.query[k]; !ok {
				errs = append(errs, fmt.Sprintf("unexpected query parameter %s=%q", k, r.Query[k]))
			}
		}
	}
	if _, explicit := e.headers["Authorization"]; !explicit && !e.anyAuth {
		if got := r.Header.Get("Authorization"); got != "Bearer "+TestAPIKey {
			errs = append(errs, fmt.Sprintf("Authorization = %q, want %q", got, "Bearer "+TestAPIKey))
		}
	}
	for k, want := range e.headers {
		got := r.Header.Get(k)
		if want == "" && got != "" {
			errs = append(errs, fmt.Sprintf("header %s = %q, want absent", k, got))
		} else if want != "" && got != want {
			errs = append(errs, fmt.Sprintf("header %s = %q, want %q", k, got, want))
		}
	}
	if e.hasJSONBody {
		var got any
		if err := json.Unmarshal(r.Body, &got); err != nil {
			errs = append(errs, fmt.Sprintf("body is not JSON: %v: %s", err, r.Body))
		} else if !reflect.DeepEqual(got, e.jsonBody) {
			errs = append(errs, fmt.Sprintf("body = %s, want %s", compact(got), compact(e.jsonBody)))
		}
	}
	return errs
}

func parseForm(req *Request) {
	mt, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil {
		return
	}
	switch {
	case mt == "application/x-www-form-urlencoded":
		req.Form, _ = url.ParseQuery(string(req.Body))
	case strings.HasPrefix(mt, "multipart/"):
		req.Form = url.Values{}
		req.Files = map[string]File{}
		mr := multipart.NewReader(bytes.NewReader(req.Body), params["boundary"])
		for {
			p, err := mr.NextPart()
			if err != nil {
				return
			}
			content, _ := io.ReadAll(p)
			if p.FileName() != "" {
				req.Files[p.FormName()] = File{Filename: p.FileName(), Content: content}
			} else {
				req.Form.Add(p.FormName(), string(content))
			}
		}
	}
}

func normalize(v any) any {
	var raw []byte
	switch b := v.(type) {
	case string:
		raw = []byte(b)
	case []byte:
		raw = b
	default:
		var err error
		if raw, err = json.Marshal(v); err != nil {
			panic(err)
		}
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(fmt.Sprintf("testutil: invalid JSON %q: %v", raw, err))
	}
	return out
}

func compact(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
