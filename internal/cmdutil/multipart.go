package cmdutil

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Part is one field of a multipart/form-data body.
type Part struct {
	Name string
	// Value is used for plain fields.
	Value string
	// Path is read for file fields. Filename defaults to its base name.
	Path     string
	Filename string
}

// FilePart is a file field read from path.
func FilePart(name, path string) Part { return Part{Name: name, Path: path} }

// FieldPart is a plain string field.
func FieldPart(name, value string) Part { return Part{Name: name, Value: value} }

// Multipart builds a multipart/form-data body. Pass the returned content type to the generated *WithBody method.
func Multipart(parts ...Part) (contentType string, body io.Reader, err error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, p := range parts {
		if p.Path == "" {
			if err := w.WriteField(p.Name, p.Value); err != nil {
				return "", nil, Internalf("building form: %v", err)
			}
			continue
		}
		f, err := os.Open(p.Path)
		if err != nil {
			return "", nil, Internalf("opening %s: %v", p.Path, err)
		}
		name := p.Filename
		if name == "" {
			name = filepath.Base(p.Path)
		}
		fw, err := w.CreateFormFile(p.Name, name)
		if err == nil {
			_, err = io.Copy(fw, f)
		}
		f.Close()
		if err != nil {
			return "", nil, Internalf("reading %s: %v", p.Path, err)
		}
	}
	if err := w.Close(); err != nil {
		return "", nil, Internalf("building form: %v", err)
	}
	return w.FormDataContentType(), &buf, nil
}

// Form builds an application/x-www-form-urlencoded body.
func Form(values url.Values) (contentType string, body io.Reader) {
	return "application/x-www-form-urlencoded", strings.NewReader(values.Encode())
}
